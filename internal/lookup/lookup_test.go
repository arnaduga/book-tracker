package lookup

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeDoer answers requests from a map of URL-substring -> fixture file (or inline body).
type fakeDoer struct {
	routes map[string]string // substring of URL -> file under testdata/ or "inline:..."
	calls  []string
}

func (f *fakeDoer) Do(req *http.Request) (*http.Response, error) {
	u := req.URL.String()
	f.calls = append(f.calls, u)
	for sub, src := range f.routes {
		if !strings.Contains(u, sub) {
			continue
		}
		var body []byte
		if strings.HasPrefix(src, "inline:") {
			body = []byte(strings.TrimPrefix(src, "inline:"))
		} else {
			var err error
			if body, err = os.ReadFile("testdata/" + src); err != nil {
				return nil, err
			}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(body))), Request: req}, nil
	}
	return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader("")), Request: req}, nil
}

const emptySRU = `<?xml version="1.0"?><srw:searchRetrieveResponse xmlns:srw="http://www.loc.gov/zing/srw/"><srw:numberOfRecords>0</srw:numberOfRecords><srw:records/></srw:searchRetrieveResponse>`

func TestBnFParsesUnimarc(t *testing.T) {
	d := &fakeDoer{routes: map[string]string{"catalogue.bnf.fr": "bnf_petit_prince.xml"}}
	m, err := BnF{Client: d}.Lookup(context.Background(), "9782070612758")
	if err != nil || m == nil {
		t.Fatalf("lookup: %v %v", m, err)
	}
	if m.Title != "Le petit prince" || m.Publisher != "Gallimard" || m.PublishedDate != "2007" || m.Pages != 113 || m.Language != "fr" {
		t.Fatalf("unexpected metadata: %+v", m)
	}
	if len(m.Authors) != 1 || m.Authors[0] != "Antoine de Saint-Exupéry" {
		t.Fatalf("authors: %v", m.Authors)
	}
	if !strings.HasPrefix(m.Description, "Le récit des aventures") {
		t.Fatalf("description: %q", m.Description)
	}
	if m.Series != "" {
		t.Fatalf("a publisher collection (Folio junior) must not be taken as a series, got %q", m.Series)
	}
}

func TestBnFNotFoundTriesBothISBNForms(t *testing.T) {
	d := &fakeDoer{routes: map[string]string{"catalogue.bnf.fr": "inline:" + emptySRU}}
	m, err := BnF{Client: d}.Lookup(context.Background(), "9782070368228")
	if m != nil || err != nil {
		t.Fatalf("want (nil, nil), got %v %v", m, err)
	}
	if len(d.calls) != 2 || !strings.Contains(d.calls[1], "978-2-07-036822-8") && !strings.Contains(d.calls[1], "978-2-07-036822-8") {
		t.Fatalf("expected a bare then a hyphenated query, got %v", d.calls)
	}
}

func TestBnFSeriesVolume(t *testing.T) {
	xml := `<srw:searchRetrieveResponse xmlns:srw="x" xmlns:mxc="y"><srw:records><srw:record><srw:recordData><mxc:record>
	<mxc:datafield tag="200"><mxc:subfield code="a">Harry Potter</mxc:subfield><mxc:subfield code="h">3</mxc:subfield><mxc:subfield code="i">Harry Potter et le prisonnier d'Azkaban</mxc:subfield></mxc:datafield>
	</mxc:record></srw:recordData></srw:record></srw:records></srw:searchRetrieveResponse>`
	m, err := parseBnF([]byte(xml))
	if err != nil || m == nil {
		t.Fatal(err)
	}
	if m.Series != "Harry Potter" || m.SeriesNumber == nil || *m.SeriesNumber != 3 || m.Title != "Harry Potter et le prisonnier d'Azkaban" {
		t.Fatalf("%+v", m)
	}
}

func TestGoogleNeedsKeyAndParses(t *testing.T) {
	if m, err := (GoogleBooks{}).Lookup(context.Background(), "9782266320481"); m != nil || err != nil {
		t.Fatal("without a key the provider must be skipped silently")
	}
	d := &fakeDoer{routes: map[string]string{"googleapis.com": "google_hand_written.json"}}
	m, err := GoogleBooks{Client: d, APIKey: "k"}.Lookup(context.Background(), "9782266320481")
	if err != nil || m == nil {
		t.Fatal(err)
	}
	if m.Title != "Dune" || m.Pages != 928 || m.Language != "fr" || m.PublishedDate != "2012-03-01" {
		t.Fatalf("%+v", m)
	}
	if !strings.HasPrefix(m.CoverURL, "https://") || strings.Contains(m.CoverURL, "edge=curl") {
		t.Fatalf("cover URL not cleaned: %s", m.CoverURL)
	}
}

func TestOpenLibrary(t *testing.T) {
	d := &fakeDoer{routes: map[string]string{
		"/api/books": "openlibrary_1984.json",
		"/isbn/":     `inline:{"series":["Orwell collection ; 4"],"languages":[{"key":"/languages/fre"}]}`,
	}}
	m, err := OpenLibrary{Client: d}.Lookup(context.Background(), "9782070368228")
	if err != nil || m == nil {
		t.Fatal(err)
	}
	if m.Title != "1984" || m.Authors[0] != "George Orwell" || m.Publisher != "Gallimard" || m.Pages != 438 || m.PublishedDate != "1993" {
		t.Fatalf("%+v", m)
	}
	if m.Series != "Orwell collection" || m.SeriesNumber == nil || *m.SeriesNumber != 4 || m.Language != "fr" {
		t.Fatalf("series/language: %+v", m)
	}
	if !strings.Contains(m.CoverURL, "covers.openlibrary.org") {
		t.Fatalf("cover: %q", m.CoverURL)
	}
}

type stub struct {
	name string
	m    *Metadata
	err  error
}

func (s stub) Name() string                                      { return s.name }
func (s stub) Lookup(context.Context, string) (*Metadata, error) { return s.m, s.err }

func TestFindMergesByPriorityAndSurvivesFailures(t *testing.T) {
	ps := []Provider{
		stub{name: "a", m: &Metadata{Title: "Titre", Authors: []string{"A"}}},
		stub{name: "b", err: context.DeadlineExceeded},
		stub{name: "c", m: &Metadata{Title: "Other", Pages: 300, CoverURL: "https://covers.openlibrary.org/x.jpg", Authors: []string{"B"}}},
	}
	m, err := Find(context.Background(), ps, "9782070368228")
	if err != nil {
		t.Fatal(err)
	}
	if m.Title != "Titre" || m.Pages != 300 || m.CoverURL == "" || m.Authors[0] != "A" {
		t.Fatalf("merge: %+v", m)
	}
	if strings.Join(m.Sources, ",") != "a,c" {
		t.Fatalf("sources: %v", m.Sources)
	}
	if _, err := Find(context.Background(), []Provider{stub{name: "x"}}, "9782070368228"); err != ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestNormalizers(t *testing.T) {
	for in, want := range map[string]string{"DL 2007": "2007", "Mar 1, 2007": "2007", "2007-05": "2007-05", "n.d.": "", "c1993": "1993"} {
		if got := normalizeDate(in); got != want {
			t.Errorf("normalizeDate(%q)=%q want %q", in, got, want)
		}
	}
	if normalizeLang("fre") != "fr" || normalizeLang("/languages/eng") != "en" || normalizeLang("xx") != "" {
		t.Error("normalizeLang")
	}
	if s, n := splitSeries("Discworld, #4"); s != "Discworld" || n == nil || *n != 4 {
		t.Errorf("splitSeries: %q %v", s, n)
	}
	if s, n := splitSeries("Folio"); s != "Folio" || n != nil {
		t.Errorf("splitSeries plain: %q %v", s, n)
	}
}

func TestBnFExposesItsCoverThroughTheArk(t *testing.T) {
	d := &fakeDoer{routes: map[string]string{"catalogue.bnf.fr": "bnf_petit_prince.xml"}}
	m, err := BnF{Client: d}.Lookup(context.Background(), "9782070612758")
	if err != nil || m == nil {
		t.Fatalf("lookup: %v %v", m, err)
	}
	want := "https://catalogue.bnf.fr/couverture?&appName=NE&idArk=ark%3A%2F12148%2Fcb41023439w&couverture=1"
	if len(m.CoverURLs) != 1 || m.CoverURLs[0] != want {
		t.Errorf("cover candidates: %v, want [%s]", m.CoverURLs, want)
	}
}

func TestCoverCandidatesOrderAndDedup(t *testing.T) {
	m := Metadata{
		ISBN13:    "9782070612758",
		CoverURL:  "https://covers.openlibrary.org/b/isbn/9782070612758-L.jpg?default=false", // same as the generic Open Library one
		CoverURLs: []string{"https://catalogue.bnf.fr/couverture?x"},
	}
	got := CoverCandidates(m)
	wantPrefixes := []string{
		"https://catalogue.bnf.fr/", "https://images.epagine.fr/758/9782070612758_1_75.jpg",
		"https://covers.openlibrary.org/", "https://books.google.com/books/content?", "https://images-na.ssl-images-amazon.com/images/P/2070612759.",
	}
	if len(got) != len(wantPrefixes) {
		t.Fatalf("got %d candidates: %v", len(got), got)
	}
	for i, p := range wantPrefixes {
		if !strings.HasPrefix(got[i], p) {
			t.Errorf("candidate %d = %s, want prefix %s", i, got[i], p)
		}
	}
	// Without an ISBN only what the sources announced is left.
	if got := CoverCandidates(Metadata{CoverURL: "https://books.google.com/x"}); len(got) != 1 {
		t.Errorf("no ISBN: %v", got)
	}
}

func TestToISBN10(t *testing.T) {
	for in, want := range map[string]string{
		"9782070612758": "2070612759", "9780306406157": "0306406152", "9780140449136": "0140449132",
		"9791032000000": "", "123": "",
	} {
		if got := toISBN10(in); got != want {
			t.Errorf("toISBN10(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestToISBN13(t *testing.T) {
	for in, want := range map[string]string{
		"9782070368228": "9782070368228", "978-2-07-036822-8": "9782070368228", "207036822X": "9782070368228",
		"2-07-036822-X": "9782070368228", "9782070368229": "", "12": "", "2-07-036822-X (br.)": "",
	} {
		if got := toISBN13(in); got != want {
			t.Errorf("toISBN13(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBnFSearchParsesEveryRecordWithItsISBN(t *testing.T) {
	rec := func(title, isbn string) string {
		return `<srw:record><srw:recordIdentifier>ark:/12148/cb1</srw:recordIdentifier><srw:recordData><mxc:record xmlns:mxc="info:lc/xmlns/marcxchange-v2">` +
			`<mxc:datafield tag="010"><mxc:subfield code="a">` + isbn + `</mxc:subfield></mxc:datafield>` +
			`<mxc:datafield tag="200"><mxc:subfield code="a">` + title + `</mxc:subfield></mxc:datafield></mxc:record></srw:recordData></srw:record>`
	}
	xml := `<srw:searchRetrieveResponse xmlns:srw="http://www.loc.gov/zing/srw/"><srw:records>` +
		rec("Dune", "978-2-266-32048-1") + rec("Dune messie", "2-266-00856-X") + `</srw:records></srw:searchRetrieveResponse>`
	all, err := parseBnFAll([]byte(xml))
	if err != nil || len(all) != 2 || all[0].ISBN13 != "9782266320481" || all[1].ISBN13 == "" {
		t.Fatalf("got %+v, %v", all, err)
	}
}

func init() { SetBnFInterval(0) } // the tests must not wait

func TestBnFRequestsAreSpaced(t *testing.T) {
	SetBnFInterval(60 * time.Millisecond)
	defer SetBnFInterval(0)
	start := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _ = WaitBnF(context.Background()) }()
	}
	wg.Wait()
	// Four callers at once: the last one waits for three intervals.
	if d := time.Since(start); d < 150*time.Millisecond {
		t.Errorf("4 requests went through in %v", d)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := WaitBnF(ctx); err == nil {
		t.Error("a cancelled context must not wait")
	}
}
