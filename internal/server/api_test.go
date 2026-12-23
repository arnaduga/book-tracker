package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeISBN(t *testing.T) {
	cases := map[string]string{
		"978-2-07-036822-8": "9782070368228",
		"207036822X":        "9782070368228",
		"9782070368229":     "", // bad checksum
		"abc":               "",
		"080442957X":        "9780804429573",
	}
	for in, want := range cases {
		if got := normalizeISBN(in); got != want {
			t.Errorf("normalizeISBN(%q) = %q, want %q", in, got, want)
		}
	}
}

func login(t *testing.T, h http.Handler, name string) *http.Cookie {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/auth/dev?name="+name, nil))
	return rec.Result().Cookies()[0]
}

func call(h http.Handler, c *http.Cookie, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.AddCookie(c)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestBooksAndReadsFlow(t *testing.T) {
	h := newTestServer(t, true)
	alice, bob := login(t, h, "alice"), login(t, h, "bob")

	rec := call(h, alice, "POST", "/api/books", `{"title":"Dune","authors":["Frank Herbert"],"isbn13":"207036822X","series":"Dune","series_number":1,"pages":600}`)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"isbn13":"9782070368228"`) {
		t.Fatalf("create book: %d %s", rec.Code, rec.Body.String())
	}
	if rec = call(h, bob, "POST", "/api/books", `{"title":"Dune again","isbn13":"9782070368228"}`); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate ISBN: got %d", rec.Code)
	}
	if rec = call(h, bob, "GET", "/api/books?q=herbert", ""); !strings.Contains(rec.Body.String(), "Dune") {
		t.Fatalf("search by author: %s", rec.Body.String())
	}

	if rec = call(h, alice, "POST", "/api/reads", `{"book_id":1,"started_on":"2026-01-10","finished_on":"2026-01-05"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("end before start: got %d", rec.Code)
	}
	if rec = call(h, alice, "POST", "/api/reads", `{"book_id":1,"started_on":"2026-01-10","finished_on":"2026-01-20"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create read: %d %s", rec.Code, rec.Body.String())
	}

	// Reads are public, but only the owner can change them.
	if rec = call(h, bob, "GET", "/api/reads?user=1", ""); !strings.Contains(rec.Body.String(), "Dune") {
		t.Fatalf("bob should see alice's reads: %s", rec.Body.String())
	}
	if rec = call(h, bob, "PUT", "/api/reads/1", `{"book_id":1,"started_on":"2026-01-11"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("bob editing alice's read: got %d", rec.Code)
	}
	if rec = call(h, bob, "DELETE", "/api/reads/1", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("bob deleting alice's read: got %d", rec.Code)
	}
	if rec = call(h, alice, "PUT", "/api/reads/1", `{"book_id":1,"started_on":"2026-01-11","finished_on":"2026-01-21"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("alice editing: got %d", rec.Code)
	}
	if rec = call(h, alice, "DELETE", "/api/reads/1", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("alice deleting: got %d", rec.Code)
	}
}

func TestLanguageSetting(t *testing.T) {
	h := newTestServer(t, true)
	c := login(t, h, "alice")
	if rec := call(h, c, "GET", "/api/me", ""); !strings.Contains(rec.Body.String(), `"language":""`) {
		t.Fatalf("default language should be empty: %s", rec.Body.String())
	}
	if rec := call(h, c, "PUT", "/api/me", `{"language":"en"}`); rec.Code != http.StatusOK {
		t.Fatalf("set language: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(h, c, "GET", "/api/me", ""); !strings.Contains(rec.Body.String(), `"language":"en"`) {
		t.Fatalf("language not persisted: %s", rec.Body.String())
	}
	if rec := call(h, c, "PUT", "/api/me", `{"language":"de"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("unsupported language: got %d", rec.Code)
	}
	if rec := call(h, c, "PUT", "/api/me", `{"language":""}`); rec.Code != http.StatusOK {
		t.Fatalf("reset language: %d", rec.Code)
	}
	if rec := call(h, c, "GET", "/api/me", ""); !strings.Contains(rec.Body.String(), `"language":""`) {
		t.Fatalf("language not reset: %s", rec.Body.String())
	}
}

func TestThemeSettingIsPartial(t *testing.T) {
	h := newTestServer(t, true)
	c := login(t, h, "alice")
	call(h, c, "PUT", "/api/me", `{"language":"en"}`)
	if rec := call(h, c, "PUT", "/api/me", `{"theme":"dark"}`); rec.Code != http.StatusOK {
		t.Fatalf("set theme: %d %s", rec.Code, rec.Body.String())
	}
	body := call(h, c, "GET", "/api/me", "").Body.String()
	if !strings.Contains(body, `"theme":"dark"`) || !strings.Contains(body, `"language":"en"`) {
		t.Fatalf("theme update must keep the language: %s", body)
	}
	if rec := call(h, c, "PUT", "/api/me", `{"theme":"purple"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid theme: got %d", rec.Code)
	}
}
