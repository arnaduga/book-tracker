package server

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/arnaud/book-tracker/internal/lookup"
	"github.com/arnaud/book-tracker/internal/store"
)

// seededPNG is a noisy (so, big enough) PNG; two seeds give two different images.
func seededPNG(t *testing.T, seed int64) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	rng := rand.New(rand.NewSource(seed))
	for x := 0; x < 64; x++ {
		for y := 0; y < 64; y++ {
			img.Set(x, y, color.RGBA{uint8(rng.Intn(256)), uint8(rng.Intn(256)), uint8(rng.Intn(256)), 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// hostClient answers per host: a body (200), or a status code with no body.
type hostClient struct {
	bodies map[string][]byte
	status map[string]int
}

func (c hostClient) Do(req *http.Request) (*http.Response, error) {
	h := req.URL.Hostname()
	if code, ok := c.status[h]; ok {
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader("")), Request: req}, nil
	}
	if b, ok := c.bodies[h]; ok {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b)), Request: req}, nil
	}
	return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader("")), Request: req}, nil
}

func newCoverStore(t *testing.T, c hostClient) *CoverStore {
	t.Helper()
	return &CoverStore{Dir: t.TempDir(), Client: c, Allow: coverHostAllowed}
}

var isbnCandidates = lookup.CoverCandidates(lookup.Metadata{
	ISBN13: "9782070612758", CoverURLs: []string{"https://catalogue.bnf.fr/couverture?x"},
})

func countFiles(dir string) int { e, _ := os.ReadDir(dir); return len(e) }

func TestFindKeepsTheBestSourceInListOrder(t *testing.T) {
	a, b := seededPNG(t, 1), seededPNG(t, 2)
	cs := newCoverStore(t, hostClient{
		status: map[string]int{"catalogue.bnf.fr": 500}, // the BnF has no image for this record
		bodies: map[string][]byte{"images.epagine.fr": a, "archive.org": b, "covers.openlibrary.org": b},
	})
	name, from, err := cs.Find(context.Background(), isbnCandidates)
	if err != nil || !strings.Contains(from, "epagine") {
		t.Fatalf("Find = %q from %q, %v; want the Epagine image (second in the list)", name, from, err)
	}
	want, _ := cs.Save(a)
	if name != want {
		t.Errorf("stored %s, want the image of the first working source (%s)", name, want)
	}
	// The slower, lower-priority downloads must not leave their files behind.
	deadline := time.Now().Add(2 * time.Second)
	for countFiles(cs.Dir) != 1 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if n := countFiles(cs.Dir); n != 1 {
		t.Errorf("%d files left, want 1", n)
	}
}

func TestFindSkipsPlaceholdersAndReportsNoCover(t *testing.T) {
	real := seededPNG(t, 3)
	placeholder := bytes.Repeat([]byte{0x89, 'P', 'N', 'G'}, 600) // 2.4 KB: a stock "no image" picture
	cs := newCoverStore(t, hostClient{bodies: map[string][]byte{"images.epagine.fr": placeholder, "images-na.ssl-images-amazon.com": real}})
	name, from, err := cs.Find(context.Background(), isbnCandidates)
	if err != nil || !strings.Contains(from, "amazon") || name == "" {
		t.Fatalf("Find = %q from %q, %v; want the Amazon image, the placeholder being skipped", name, from, err)
	}

	none := newCoverStore(t, hostClient{bodies: map[string][]byte{"images.epagine.fr": placeholder}})
	if _, _, err := none.Find(context.Background(), isbnCandidates); err != ErrNoCover {
		t.Errorf("only placeholders: %v, want ErrNoCover", err)
	}
}

func newCoverServer(t *testing.T, m *lookup.Metadata, c hostClient) (http.Handler, *CoverStore) {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	cs := newCoverStore(t, c)
	return New(st, Config{DevLogin: true, Providers: []lookup.Provider{stubProvider{m}}, Covers: cs},
		fstest.MapFS{"index.html": {Data: []byte("hi")}}), cs
}

func TestLookupShowsTheCoverBeforeTheBookIsSaved(t *testing.T) {
	img := seededPNG(t, 4)
	h, cs := newCoverServer(t, &lookup.Metadata{ISBN13: "9782070612758", Title: "Le petit prince", Sources: []string{"stub"}},
		hostClient{bodies: map[string][]byte{"images.epagine.fr": img}})
	c := login(t, h, "alice")

	rec := call(h, c, "GET", "/api/lookup?isbn=9782070612758", "")
	var res struct {
		CoverFile string `json:"cover_file"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || res.CoverFile == "" {
		t.Fatalf("lookup gave no cover: %d %s", rec.Code, rec.Body.String())
	}
	if !cs.Has(res.CoverFile) {
		t.Fatal("the cover must already be stored")
	}
	// It is served right away, so the form can show it.
	out := httptestGet(h, "/covers/"+res.CoverFile)
	if out.Code != http.StatusOK || !bytes.Equal(out.Body.Bytes(), img) {
		t.Fatalf("serve: %d", out.Code)
	}

	// Saving with that file name attaches it without downloading anything again.
	rec = call(h, c, "POST", "/api/books", `{"title":"Le petit prince","isbn13":"9782070612758","cover_file":"`+res.CoverFile+`"}`)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"cover_file":"`+res.CoverFile+`"`) {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
}

func TestBookCoverFileMustBeAStoredCover(t *testing.T) {
	h, _ := newCoverServer(t, nil, hostClient{})
	c := login(t, h, "alice")
	for _, bad := range []string{"0123456789abcdef.png", "../../etc/passwd", "../x.png", "not-a-cover"} {
		rec := call(h, c, "POST", "/api/books", `{"title":"Book `+bad+`","cover_file":"`+bad+`"}`)
		if rec.Code != http.StatusCreated || strings.Contains(rec.Body.String(), "cover_file") {
			t.Errorf("cover_file %q was accepted: %d %s", bad, rec.Code, rec.Body.String())
		}
	}
}

func TestLookupWithoutAnyCover(t *testing.T) {
	h, _ := newCoverServer(t, &lookup.Metadata{ISBN13: "9782070612758", Title: "X", Sources: []string{"stub"}}, hostClient{})
	rec := call(h, login(t, h, "alice"), "GET", "/api/lookup?isbn=9782070612758", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"cover_file":""`) {
		t.Errorf("metadata must still come back, with an empty cover_file: %d %s", rec.Code, rec.Body.String())
	}
}

func TestCoverSearchByISBN(t *testing.T) {
	img := seededPNG(t, 5)
	h, _ := newCoverServer(t, nil, hostClient{bodies: map[string][]byte{"covers.openlibrary.org": img}})
	c := login(t, h, "alice")
	// The metadata sources know nothing about this ISBN, the ISBN-only sources still do.
	rec := call(h, c, "GET", "/api/covers/search?isbn=9782070612758", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"cover_file"`) {
		t.Fatalf("search: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(h, c, "GET", "/api/covers/search?isbn=12", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("invalid ISBN: %d", rec.Code)
	}
	empty, _ := newCoverServer(t, nil, hostClient{})
	rec = call(empty, login(t, empty, "bob"), "GET", "/api/covers/search?isbn=9782070612758", "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "cover_not_found") {
		t.Errorf("no cover anywhere: %d %s", rec.Code, rec.Body.String())
	}
}

func TestPurgeOrphanCovers(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	dir := t.TempDir()
	old := time.Now().Add(-48 * time.Hour)
	write := func(name string, mtime time.Time) {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("x"), 0o640); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}
	write("aaaaaaaaaaaaaaaa.jpg", old)        // unused and old: removed
	write("bbbbbbbbbbbbbbbb.jpg", old)        // used by a book: kept
	write("cccccccccccccccc.jpg", time.Now()) // unused but recent (a lookup in progress): kept
	write("cover-123.tmp", old)               // interrupted download: removed
	write("notacover.txt", old)               // not ours: left alone
	u, err := st.UpsertUser("sub", "u", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateBook(store.Book{Title: "Used", CoverFile: "bbbbbbbbbbbbbbbb.jpg"}, u.ID); err != nil {
		t.Fatal(err)
	}
	n, err := PurgeOrphanCovers(st, dir, 24*time.Hour)
	if err != nil || n != 2 {
		t.Fatalf("purged %d, %v; want 2", n, err)
	}
	for name, want := range map[string]bool{"aaaaaaaaaaaaaaaa.jpg": false, "bbbbbbbbbbbbbbbb.jpg": true, "cccccccccccccccc.jpg": true, "cover-123.tmp": false, "notacover.txt": true} {
		if _, err := os.Stat(filepath.Join(dir, name)); (err == nil) != want {
			t.Errorf("%s exists=%v, want %v", name, err == nil, want)
		}
	}
}

func httptestGet(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func TestCatalogSearchFindsABookByAnyFormOfItsISBN(t *testing.T) {
	h := newTestServer(t, true)
	c := login(t, h, "alice")
	if rec := call(h, c, "POST", "/api/books", `{"title":"1984","authors":["George Orwell"],"isbn13":"9782070368228"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	for _, q := range []string{"9782070368228", "978-2-07-036822-8", "207036822X", "2-07-036822-X", "1984", "orwell"} {
		rec := call(h, c, "GET", "/api/books?q="+url.QueryEscape(q), "")
		if !strings.Contains(rec.Body.String(), `"title":"1984"`) {
			t.Errorf("search %q: %s", q, rec.Body.String())
		}
	}
	if rec := call(h, c, "GET", "/api/books?q=9782070612758", ""); strings.Contains(rec.Body.String(), "1984") {
		t.Errorf("another ISBN must not match: %s", rec.Body.String())
	}
}

type searchProvider struct{ stubProvider }

func (searchProvider) Search(context.Context, string) ([]lookup.Metadata, error) {
	return []lookup.Metadata{
		{ISBN13: "9782266320481", Title: "Dune", Authors: []string{"Frank Herbert"}, Sources: []string{"stub"}},
		{ISBN13: "9782266320481", Title: "Dune (duplicate)", Sources: []string{"stub"}},
		{Title: "No ISBN"},
	}, nil
}

func TestSearchOnlineByTitle(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	h := New(st, Config{DevLogin: true, Providers: []lookup.Provider{searchProvider{}}}, fstest.MapFS{"index.html": {Data: []byte("hi")}})
	c := login(t, h, "alice")
	rec := call(h, c, "GET", "/api/lookup/search?q=dune", "")
	var res struct {
		Results []lookup.Metadata `json:"results"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || len(res.Results) != 1 || res.Results[0].Title != "Dune" {
		t.Fatalf("want the one distinct edition with an ISBN: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(h, c, "GET", "/api/lookup/search?q=", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("empty query: %d", rec.Code)
	}
}

func init() { lookup.SetBnFInterval(0) } // the tests must not wait
