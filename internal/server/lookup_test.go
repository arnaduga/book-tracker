package server

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"github.com/arnaud/book-tracker/internal/lookup"
	"github.com/arnaud/book-tracker/internal/store"
)

type stubProvider struct{ m *lookup.Metadata }

func (stubProvider) Name() string { return "stub" }
func (s stubProvider) Lookup(context.Context, string) (*lookup.Metadata, error) {
	return s.m, nil
}

// noisyPNG returns a PNG big enough not to look like a placeholder.
func noisyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	rng := rand.New(rand.NewSource(1))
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

type fakeCoverClient struct {
	body  []byte
	calls atomic.Int32 // covers are now downloaded in parallel
}

func (f *fakeCoverClient) Do(req *http.Request) (*http.Response, error) {
	f.calls.Add(1)
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(f.body)), Request: req}, nil
}

func newLookupServer(t *testing.T, m *lookup.Metadata, cover *fakeCoverClient) http.Handler {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	cs := &CoverStore{Dir: t.TempDir(), Client: cover, Allow: coverHostAllowed}
	return New(st, Config{DevLogin: true, Providers: []lookup.Provider{stubProvider{m}}, Covers: cs},
		fstest.MapFS{"index.html": {Data: []byte("hi")}})
}

func TestLookupEndpoint(t *testing.T) {
	cover := &fakeCoverClient{body: noisyPNG(t)}
	h := newLookupServer(t, &lookup.Metadata{ISBN13: "9782070368228", Title: "1984", Authors: []string{"George Orwell"}, Sources: []string{"stub"}}, cover)
	c := login(t, h, "alice")

	if rec := call(h, c, "GET", "/api/lookup?isbn=123", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid ISBN: %d", rec.Code)
	}
	rec := call(h, c, "GET", "/api/lookup?isbn=978-2-07-036822-8", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"metadata"`) || !strings.Contains(rec.Body.String(), "George Orwell") {
		t.Fatalf("lookup: %d %s", rec.Code, rec.Body.String())
	}

	// Once the book is in the catalog, lookup returns it instead of querying the sources again.
	if rec = call(h, c, "POST", "/api/books", `{"title":"1984","isbn13":"9782070368228"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	if rec = call(h, c, "GET", "/api/lookup?isbn=9782070368228", ""); !strings.Contains(rec.Body.String(), `"existing"`) {
		t.Fatalf("expected existing book: %s", rec.Body.String())
	}
}

func TestLookupNotFound(t *testing.T) {
	h := newLookupServer(t, nil, &fakeCoverClient{})
	c := login(t, h, "alice")
	rec := call(h, c, "GET", "/api/lookup?isbn=9782070368228", "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "isbn_not_found") {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestCoverIsDownloadedStoredAndServed(t *testing.T) {
	cover := &fakeCoverClient{body: noisyPNG(t)}
	h := newLookupServer(t, nil, cover)
	c := login(t, h, "alice")

	rec := call(h, c, "POST", "/api/books", `{"title":"1984","cover_url":"https://covers.openlibrary.org/b/id/1-L.jpg"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	i := strings.Index(body, `"cover_file":"`)
	if i < 0 {
		t.Fatalf("no cover stored: %s", body)
	}
	name := strings.SplitN(body[i+len(`"cover_file":"`):], `"`, 2)[0]

	// Covers are public static files named by content hash.
	req := httptest.NewRequest("GET", "/covers/"+name, nil)
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	if out.Code != http.StatusOK || !strings.Contains(out.Header().Get("Cache-Control"), "immutable") || out.Body.Len() == 0 {
		t.Fatalf("serve cover: %d %v", out.Code, out.Header())
	}
	out = httptest.NewRecorder()
	h.ServeHTTP(out, httptest.NewRequest("GET", "/covers/..%2F..%2Fetc%2Fpasswd", nil))
	if out.Code == http.StatusOK {
		t.Fatal("path traversal must not work")
	}
}

func TestCoverFromDisallowedHostIsIgnored(t *testing.T) {
	cover := &fakeCoverClient{body: noisyPNG(t)}
	h := newLookupServer(t, nil, cover)
	c := login(t, h, "alice")
	for _, u := range []string{"http://covers.openlibrary.org/x.jpg", "https://evil.example.com/x.jpg", "https://127.0.0.1/x.jpg", "https://openlibrary.org.evil.com/x.jpg"} {
		rec := call(h, c, "POST", "/api/books", `{"title":"Book `+u+`","cover_url":"`+u+`"}`)
		if rec.Code != http.StatusCreated || strings.Contains(rec.Body.String(), "cover_file") {
			t.Fatalf("%s: %d %s", u, rec.Code, rec.Body.String())
		}
	}
	if cover.calls.Load() != 0 {
		t.Fatalf("no download should have been attempted, got %d", cover.calls.Load())
	}
}

func TestCoverRejectsNonImages(t *testing.T) {
	cover := &fakeCoverClient{body: bytes.Repeat([]byte("<html>not an image</html>"), 200)}
	h := newLookupServer(t, nil, cover)
	c := login(t, h, "alice")
	rec := call(h, c, "POST", "/api/books", `{"title":"X","cover_url":"https://covers.openlibrary.org/x.jpg"}`)
	if rec.Code != http.StatusCreated || strings.Contains(rec.Body.String(), "cover_file") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestManualCoverUploadAndRemoval(t *testing.T) {
	h := newLookupServer(t, nil, &fakeCoverClient{})
	c := login(t, h, "alice")
	call(h, c, "POST", "/api/books", `{"title":"Sans ISBN"}`)

	put := func(body []byte) *httptest.ResponseRecorder {
		req := httptest.NewRequest("PUT", "/api/books/1/cover", bytes.NewReader(body))
		req.Header.Set("Content-Type", "image/png")
		req.AddCookie(c)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	rec := put(noisyPNG(t))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"cover_file"`) {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body.String())
	}
	if rec = put([]byte("not an image at all")); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "cover_invalid") {
		t.Fatalf("non-image: %d %s", rec.Code, rec.Body.String())
	}
	if rec = put(bytes.Repeat([]byte{0x89}, 6<<20)); rec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(rec.Body.String(), "cover_too_large") {
		t.Fatalf("too large: %d %s", rec.Code, rec.Body.String())
	}
	if rec = call(h, c, "DELETE", "/api/books/1/cover", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d", rec.Code)
	}
	if rec = call(h, c, "GET", "/api/books/1", ""); strings.Contains(rec.Body.String(), "cover_file") {
		t.Fatalf("cover should be gone: %s", rec.Body.String())
	}
	if rec = call(h, c, "DELETE", "/api/books/99/cover", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown book: %d", rec.Code)
	}
}
