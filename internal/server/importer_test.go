package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/arnaud/book-tracker/internal/lookup"
)

// importProvider knows a few editions: searchable by title, and found again by ISBN.
type importProvider struct{ editions []lookup.Metadata }

func (importProvider) Name() string { return "stub" }
func (p importProvider) Lookup(_ context.Context, isbn string) (*lookup.Metadata, error) {
	for _, e := range p.editions {
		if e.ISBN13 == isbn {
			e.Sources = []string{"stub"}
			return &e, nil
		}
	}
	return nil, nil
}
func (p importProvider) Search(_ context.Context, q string) ([]lookup.Metadata, error) {
	var out []lookup.Metadata
	for _, e := range p.editions {
		hit := true
		for _, w := range tokens(q) {
			if !strings.Contains(normText(e.Series+" "+e.Title+" "+e.Subtitle), w) {
				hit = false
			}
		}
		if hit {
			out = append(out, e)
		}
	}
	return out, nil
}

func num(f float64) *float64 { return &f }

var editions = []lookup.Metadata{
	{ISBN13: "9782749120331", Title: "La guerre", Series: "Blackwater", SeriesNumber: num(4), Authors: []string{"Michael McDowell"}, Publisher: "Monsieur Toussaint Louverture", PublishedDate: "2022", Pages: 300, Language: "fr"},
	{ISBN13: "9782749120348", Title: "La maison", Series: "Blackwater", SeriesNumber: num(3), Authors: []string{"Michael McDowell"}, Publisher: "Monsieur Toussaint Louverture", PublishedDate: "2022"},
	// Two editions of the same book: a row can tell them apart by publisher and year only.
	// The poor records that Google Books or Open Library give: no publisher, "T<n>" in the title.
	{ISBN13: "9791028110598", Title: "Wyld, T1", Authors: []string{"Nicholas Eames"}, PublishedDate: "2017"},
	{ISBN13: "9781780305578", Title: "La mort ou la gloire", Authors: []string{"Sandy Mitchell"}, PublishedDate: "2019"},
	{ISBN13: "9781717772701", Title: "Mulholland Masquarade", Authors: []string{"Frank O'Brien"}, PublishedDate: "2018"},
	{ISBN13: "9782266320481", Title: "Dune", Authors: []string{"Frank Herbert"}, Publisher: "Pocket", PublishedDate: "2021"},
	{ISBN13: "9782744131929", Title: "Dune", Authors: []string{"Frank Herbert"}, Publisher: "France loisirs", PublishedDate: "1999"},
}

func newImportServer(t *testing.T) (instance, *CoverStore) {
	t.Helper()
	in := newInstance(t)
	cs := &CoverStore{Dir: in.cover.Dir, Client: hostClient{bodies: map[string][]byte{"images.epagine.fr": seededPNG(t, 9)}}, Allow: coverHostAllowed}
	in.h = New(in.st, Config{DevLogin: true, Providers: []lookup.Provider{importProvider{editions}}, Covers: cs}, fstest.MapFS{"index.html": {Data: []byte("hi")}})
	return in, cs
}

func resolve(t *testing.T, in instance, c *http.Cookie, row string) (int, importResult) {
	t.Helper()
	rec := in.do(c, "POST", "/api/import/resolve", []byte(row))
	var res importResult
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	return rec.Code, res
}

func TestImportRowFoundOnlineWithItsCover(t *testing.T) {
	in, cs := newImportServer(t)
	c := login(t, in.h, "alice")
	code, res := resolve(t, in, c, `{"title":"La guerre","series":"Blackwater","series_number":4,"authors":["Michael McDowell"],"publisher":"Monsieur Toussaint Louverture","published_date":"2022-04"}`)
	if code != 200 || res.Status != "found" || res.Draft == nil {
		t.Fatalf("got %d %+v", code, res)
	}
	d := res.Draft
	if d.ISBN13 != "9782749120331" || d.Series != "Blackwater" || d.Pages == nil || *d.Pages != 300 || d.Source != "import" {
		t.Errorf("draft: %+v", d)
	}
	if d.CoverFile == "" || !cs.Has(d.CoverFile) {
		t.Errorf("the cover must be fetched and stored: %q", d.CoverFile)
	}
	// The draft can be posted as is to create the book, cover included.
	body, _ := json.Marshal(d)
	if rec := in.do(c, "POST", "/api/books", body); rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), d.CoverFile) {
		t.Fatalf("create from the draft: %d %s", rec.Code, rec.Body.String())
	}
	// Once created, the same row designates the catalog book.
	if _, again := resolve(t, in, c, `{"title":"La guerre","series":"Blackwater","series_number":4,"authors":["Michael McDowell"]}`); again.Status != "existing" || again.Existing == nil {
		t.Errorf("second pass: %+v", again)
	}
}

func TestImportRowPicksTheEditionByPublisherAndYear(t *testing.T) {
	in, _ := newImportServer(t)
	c := login(t, in.h, "alice")
	_, res := resolve(t, in, c, `{"title":"Dune","authors":["Frank Herbert"],"publisher":"Pocket","published_date":"2021-03"}`)
	if res.Status != "found" || res.Draft.ISBN13 != "9782266320481" {
		t.Fatalf("got %s %+v", res.Status, res.Draft)
	}
	if len(res.Candidates) != 2 {
		t.Errorf("the other edition must stay available: %d candidates", len(res.Candidates))
	}
}

func TestImportAmbiguousRowAsksTheUser(t *testing.T) {
	in, _ := newImportServer(t)
	c := login(t, in.h, "alice")
	_, res := resolve(t, in, c, `{"title":"Dune","authors":["Frank Herbert"]}`) // nothing says which edition
	if res.Status != "candidates" || len(res.Candidates) != 2 || res.Draft == nil || res.Draft.Title != "Dune" || res.Draft.ISBN13 != "" {
		t.Fatalf("got %s with %d candidates, draft %+v", res.Status, len(res.Candidates), res.Draft)
	}
	// Choosing one: the same row with its ISBN.
	_, chosen := resolve(t, in, c, `{"title":"Dune","authors":["Frank Herbert"],"isbn13":"9782744131929"}`)
	if chosen.Status != "found" || chosen.Draft.Publisher != "France loisirs" {
		t.Errorf("chosen: %s %+v", chosen.Status, chosen.Draft)
	}
}

func TestImportRowUnknownEverywhereIsCreatedFromTheCSV(t *testing.T) {
	in, _ := newImportServer(t)
	c := login(t, in.h, "alice")
	_, res := resolve(t, in, c, `{"title":"Un livre introuvable","authors":["Anne Onyme"],"publisher":"Petit éditeur","published_date":"1987","language":"fr"}`)
	if res.Status != "manual" || res.Draft.Title != "Un livre introuvable" || res.Draft.Publisher != "Petit éditeur" || res.Draft.CoverFile != "" {
		t.Fatalf("got %s %+v", res.Status, res.Draft)
	}
	// An ISBN that no source knows is kept (and its cover is still looked for).
	_, kept := resolve(t, in, c, `{"title":"Autre","isbn13":"978-2-07-036822-8"}`)
	if kept.Status != "manual" || kept.Draft.ISBN13 != "9782070368228" || kept.Draft.CoverFile == "" {
		t.Errorf("kept ISBN: %s %+v", kept.Status, kept.Draft)
	}
}

func TestImportReadsPoorRecordsAndRejectsJunk(t *testing.T) {
	in, _ := newImportServer(t)
	c := login(t, in.h, "alice")
	// "Wyld, T1" is volume 1 of Wyld, and the other hit has the wrong author.
	_, res := resolve(t, in, c, `{"title":"La mort ou la gloire","series":"Wyld","series_number":1,"authors":["Nicholas Eames"],"publisher":"Bragelonne","published_date":"2020-09"}`)
	if res.Status != "found" || res.Draft.ISBN13 != "9791028110598" {
		t.Fatalf("got %s %+v", res.Status, res.Draft)
	}
	// Only unrelated hits: the book is created from the CSV, the hits stay available.
	_, junk := resolve(t, in, c, `{"title":"Masquarade","series":"Les annales du Disque-monde","series_number":18,"authors":["Terry Pratchett"]}`)
	if junk.Status != "manual" || junk.Draft.ISBN13 != "" || junk.Draft.Title != "Masquarade" {
		t.Errorf("junk: %s %+v", junk.Status, junk.Draft)
	}
	if rest, n := splitVolumeNumber("Wyld, T1"); rest != "Wyld" || n == nil || *n != 1 {
		t.Errorf("splitVolumeNumber: %q %v", rest, n)
	}
	if _, n := splitVolumeNumber("Le tome des secrets"); n != nil {
		t.Error("a title that merely contains the word tome has no volume number")
	}
}

func TestImportRowAlreadyInTheCatalog(t *testing.T) {
	in, _ := newImportServer(t)
	c := login(t, in.h, "alice")
	in.do(c, "POST", "/api/books", []byte(`{"title":"La maison","series":"Blackwater","series_number":3,"authors":["Michael McDowell"],"isbn13":"9782749120348"}`))
	for name, row := range map[string]string{
		"by ISBN":         `{"title":"x","isbn13":"9782749120348"}`,
		"by title+author": `{"title":"La Maison","authors":["M. McDowell"]}`,
		"by volume":       `{"title":"Blackwater 3","series":"blackwater","series_number":3,"authors":["Michael McDowell"]}`,
	} {
		if _, res := resolve(t, in, c, row); res.Status != "existing" || res.Existing == nil {
			t.Errorf("%s: %s", name, res.Status)
		}
	}
	// Same title, other author: another book.
	if _, res := resolve(t, in, c, `{"title":"La maison","authors":["Quelqu'un d'autre"]}`); res.Status == "existing" {
		t.Error("an unrelated book with the same title was taken for the catalog one")
	}
}

func TestImportResolveRejectsBadRows(t *testing.T) {
	in, _ := newImportServer(t)
	c := login(t, in.h, "alice")
	for _, row := range []string{`{}`, `{"title":"x","isbn13":"123"}`, `{"title":"` + strings.Repeat("a", 301) + `"}`} {
		if code, _ := resolve(t, in, c, row); code != http.StatusBadRequest {
			t.Errorf("%.40s: %d", row, code)
		}
	}
	if rec := in.do(nil, "POST", "/api/import/resolve", []byte(`{"title":"x"}`)); rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous: %d", rec.Code)
	}
}

func TestScoreSeparatesVolumesAndEditions(t *testing.T) {
	row := importRow{Title: "La guerre", Series: "Blackwater", SeriesNumber: num(4), Authors: []string{"Michael McDowell"}}
	v4, v3 := editions[0], editions[1]
	if score(row, v4) < 0.75 || score(row, v3) > 0.6 {
		t.Errorf("volume 4 = %.2f, volume 3 = %.2f", score(row, v4), score(row, v3))
	}
	if dice(tokens("La légende de Drizzt"), tokens("Légende de Drizzt")) < 0.8 {
		t.Error("dice too strict")
	}
	if normText("L'Épique  saga — Vol. 4") != "l epique saga vol 4" {
		t.Errorf("normText = %q", normText("L'Épique  saga — Vol. 4"))
	}
}
