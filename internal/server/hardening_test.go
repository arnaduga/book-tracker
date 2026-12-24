package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/arnaud/book-tracker/internal/lookup"
	"github.com/arnaud/book-tracker/internal/store"
)

func TestSecurityHeaders(t *testing.T) {
	h := newTestServer(t, true)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	csp := rec.Header().Get("Content-Security-Policy")
	for _, want := range []string{"script-src 'self'", "object-src 'none'", "frame-ancestors 'none'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP lacks %q: %s", want, csp)
		}
	}
	if strings.Contains(csp, "script-src 'self' 'unsafe") {
		t.Error("CSP must not allow unsafe scripts")
	}
	if rec.Header().Get("Permissions-Policy") == "" {
		t.Error("missing Permissions-Policy")
	}
	if rec.Header().Get("Strict-Transport-Security") != "" {
		t.Error("HSTS must not be sent over plain http")
	}
}

func TestSecureDeployment(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	h := New(st, Config{DevLogin: true, SecureCookies: true}, fstest.MapFS{"index.html": {Data: []byte("hi")}})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/auth/dev?name=bob", nil))
	c := rec.Result().Cookies()[0]
	if c.Name != "__Host-session" || !c.Secure || c.Path != "/" || c.Domain != "" {
		t.Errorf("session cookie not __Host- compliant: %+v", c)
	}
	if rec.Header().Get("Strict-Transport-Security") == "" {
		t.Error("HSTS missing over https")
	}
	if rec := call(h, c, "GET", "/api/me", ""); rec.Code != http.StatusOK {
		t.Errorf("session not accepted: %d", rec.Code)
	}
}

func TestCrossOriginWritesAreRefused(t *testing.T) {
	h := newTestServer(t, true)
	bob := login(t, h, "bob")
	send := func(headers map[string]string) int {
		req := httptest.NewRequest("POST", "/api/books", strings.NewReader(`{"title":"X"}`))
		req.Host = "books.example.org"
		req.AddCookie(bob)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if got := send(map[string]string{"Sec-Fetch-Site": "cross-site"}); got != http.StatusForbidden {
		t.Errorf("cross-site POST: %d, want 403", got)
	}
	if got := send(map[string]string{"Sec-Fetch-Site": "same-site"}); got != http.StatusForbidden {
		t.Errorf("same-site (sibling subdomain) POST: %d, want 403", got)
	}
	if got := send(map[string]string{"Origin": "https://evil.example"}); got != http.StatusForbidden {
		t.Errorf("foreign Origin POST: %d, want 403", got)
	}
	if got := send(map[string]string{"Sec-Fetch-Site": "same-origin"}); got != http.StatusCreated {
		t.Errorf("same-origin POST: %d, want 201", got)
	}
	if got := send(nil); got != http.StatusCreated {
		t.Errorf("non-browser POST: %d, want 201", got)
	}
}

func TestStaleAdminSession(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	h := New(st, Config{}, fstest.MapFS{"index.html": {Data: []byte("hi")}})
	u, err := st.UpsertUser("sub-admin", "Ada", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetUserAdmin(u.ID, true); err != nil {
		t.Fatal(err)
	}
	session := func(age time.Duration) *http.Cookie {
		token, _, err := st.CreateSession(u.ID, sessionTTL-age)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Cookie{Name: cookieName, Value: token}
	}
	if rec := call(h, session(time.Hour), "GET", "/api/admin/users", ""); rec.Code != http.StatusOK {
		t.Errorf("fresh admin session: %d", rec.Code)
	}
	rec := call(h, session(adminSessionMax+time.Hour), "GET", "/api/admin/users", "")
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "admin_reauth") {
		t.Errorf("old admin session: %d %s", rec.Code, rec.Body.String())
	}
	// Ordinary use of the app is not affected by the session age.
	if rec := call(h, session(adminSessionMax+time.Hour), "GET", "/api/me", ""); rec.Code != http.StatusOK {
		t.Errorf("old session on /api/me: %d", rec.Code)
	}
}

func TestBookFieldLengths(t *testing.T) {
	h := newTestServer(t, true)
	bob := login(t, h, "bob")
	long := strings.Repeat("a", 301)
	for _, body := range []string{
		`{"title":"T","publisher":"` + long + `"}`,
		`{"title":"T","series":"` + long + `"}`,
		`{"title":"T","subtitle":"` + long + `"}`,
		`{"title":"T","authors":["` + long + `"]}`,
	} {
		if rec := call(h, bob, "POST", "/api/books", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%.40s...: %d, want 400", body, rec.Code)
		}
	}
}

func TestUnknownReaderLooksPrivate(t *testing.T) {
	h := newTestServer(t, true)
	bob := login(t, h, "bob")
	if rec := call(h, bob, "GET", "/api/reads?user=9999", ""); rec.Code != http.StatusForbidden {
		t.Errorf("unknown user: %d, want 403 (same as a private reader)", rec.Code)
	}
}

func TestLimiter(t *testing.T) {
	now := time.Unix(1000, 0)
	l := newLimiter(time.Second, 2)
	l.now = func() time.Time { return now }
	for i := 0; i < 2; i++ {
		if ok, _ := l.allow(1); !ok {
			t.Fatalf("burst request %d refused", i)
		}
	}
	if ok, wait := l.allow(1); ok || wait <= 0 {
		t.Fatalf("third request: ok=%v wait=%v", ok, wait)
	}
	if ok, _ := l.allow(2); !ok {
		t.Error("another user must have their own bucket")
	}
	now = now.Add(1100 * time.Millisecond)
	if ok, _ := l.allow(1); !ok {
		t.Error("a token should have been earned back")
	}
}

func TestLookupIsRateLimited(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	// No providers: the lookups answer "not found" without any network access.
	h := New(st, Config{DevLogin: true, Providers: []lookup.Provider{}}, fstest.MapFS{"index.html": {Data: []byte("hi")}})
	bob := login(t, h, "bob")
	var last *httptest.ResponseRecorder
	for i := 0; i < 25; i++ {
		last = call(h, bob, "GET", "/api/lookup?isbn=9782070368228", "")
	}
	if last.Code != http.StatusTooManyRequests || last.Header().Get("Retry-After") == "" || !strings.Contains(last.Body.String(), "rate_limited") {
		t.Errorf("25th lookup: %d %s", last.Code, last.Body.String())
	}
	if rec := call(h, login(t, h, "alice"), "GET", "/api/me", ""); rec.Code != http.StatusOK {
		t.Errorf("other endpoints/users must be unaffected: %d", rec.Code)
	}
}

func TestReplacedCoverFileIsDeleted(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	dir := t.TempDir()
	h := New(st, Config{DevLogin: true, CoversDir: dir, Providers: []lookup.Provider{}}, fstest.MapFS{"index.html": {Data: []byte("hi")}})
	bob := login(t, h, "bob")
	rec := call(h, bob, "POST", "/api/books", `{"title":"Dune"}`)
	var b store.Book
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	png := func(extra string) string { return "\x89PNG\r\n\x1a\n" + extra }
	cover := func(body string) store.Book {
		rec := call(h, bob, "PUT", "/api/books/"+itoa(int(b.ID))+"/cover", body)
		var got store.Book
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
			t.Fatalf("upload: %d %s", rec.Code, rec.Body.String())
		}
		return got
	}
	files := func() int { e, _ := os.ReadDir(dir); return len(e) }
	first := cover(png("one"))
	second := cover(png("two"))
	if first.CoverFile == second.CoverFile || files() != 1 {
		t.Errorf("after replacing: %d files (want 1)", files())
	}
	if rec := call(h, bob, "DELETE", "/api/books/"+itoa(int(b.ID))+"/cover", ""); rec.Code != http.StatusNoContent || files() != 0 {
		t.Errorf("after delete: %d, %d files (want 0)", rec.Code, files())
	}
}
