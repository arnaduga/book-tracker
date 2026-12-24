package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/arnaud/book-tracker/internal/store"
)

func newTestServer(t *testing.T, dev bool) http.Handler {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	web := fstest.MapFS{"index.html": {Data: []byte("hi")}}
	return New(st, Config{DevLogin: dev}, web)
}

func TestMeRequiresSession(t *testing.T) {
	h := newTestServer(t, true)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}

func TestDevLoginThenMeThenLogout(t *testing.T) {
	h := newTestServer(t, true)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/auth/dev?name=alice", nil))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("login: got %d", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly {
		t.Fatalf("expected one HttpOnly session cookie, got %v", cookies)
	}

	req := httptest.NewRequest("GET", "/api/me", nil)
	req.AddCookie(cookies[0])
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"alice"`) {
		t.Fatalf("me: %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest("POST", "/auth/logout", nil)
	req.AddCookie(cookies[0])
	h.ServeHTTP(httptest.NewRecorder(), req)

	req = httptest.NewRequest("GET", "/api/me", nil)
	req.AddCookie(cookies[0])
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("after logout: got %d, want 401", rec.Code)
	}
}

func TestDevLoginDisabledByDefault(t *testing.T) {
	h := newTestServer(t, false)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/auth/dev", nil))
	if rec.Code == http.StatusSeeOther {
		t.Fatal("dev login must be off unless enabled")
	}
}

func TestPWAFilesAreServedPublicly(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	web := fstest.MapFS{"index.html": {Data: []byte("hi")}, "manifest.webmanifest": {Data: []byte("{}")}, "sw.js": {Data: []byte("//")}}
	h := New(st, Config{}, web)
	for path, wantType := range map[string]string{"/manifest.webmanifest": "application/manifest+json", "/sw.js": "text/javascript"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), wantType) || rec.Header().Get("Cache-Control") != "no-cache" {
			t.Errorf("%s: %d %q %q", path, rec.Code, rec.Header().Get("Content-Type"), rec.Header().Get("Cache-Control"))
		}
	}
}

func TestConfigExposesVersion(t *testing.T) {
	h := newTestServer(t, false)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/config", nil))
	if !strings.Contains(rec.Body.String(), `"version":`) {
		t.Fatalf("config should expose the version: %s", rec.Body.String())
	}
}
