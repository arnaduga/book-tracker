package server

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"github.com/arnaud/book-tracker/internal/store"
)

// fakeIdP is a minimal OpenID Connect provider: discovery, JWKS, authorization (done by the test),
// and a token endpoint that checks PKCE and issues a signed ID token.
type fakeIdP struct {
	srv      *httptest.Server
	key      *rsa.PrivateKey
	clientID string
	// state of the last authorization request
	challenge string
	nonce     string
	// knobs
	subject    string
	claims     map[string]any
	wrongNonce bool
}

func newFakeIdP(t *testing.T, clientID string) *fakeIdP {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeIdP{key: key, clientID: clientID, subject: "user-123", claims: map[string]any{"name": "Alice Martin", "email": "alice@example.org"}}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"issuer": f.srv.URL, "authorization_endpoint": f.srv.URL + "/authorize", "token_endpoint": f.srv.URL + "/token",
			"jwks_uri": f.srv.URL + "/jwks", "id_token_signing_alg_values_supported": []string{"RS256"},
			"response_types_supported": []string{"code"}, "subject_types_supported": []string{"public"},
			"code_challenge_methods_supported": []string{"S256"},
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		if base64.RawURLEncoding.EncodeToString(sum[:]) != f.challenge {
			http.Error(w, `{"error":"invalid_grant","error_description":"PKCE mismatch"}`, http.StatusBadRequest)
			return
		}
		nonce := f.nonce
		if f.wrongNonce {
			nonce = "something-else"
		}
		signer, _ := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, (&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", "k1"))
		claims := jwt.Claims{Issuer: f.srv.URL, Subject: f.subject, Audience: jwt.Audience{f.clientID}, IssuedAt: jwt.NewNumericDate(time.Now()), Expiry: jwt.NewNumericDate(time.Now().Add(time.Hour))}
		raw, err := jwt.Signed(signer).Claims(claims).Claims(f.claims).Claims(map[string]any{"nonce": nonce}).Serialize()
		if err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"access_token": "at", "token_type": "Bearer", "id_token": raw, "expires_in": 3600})
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func newOIDCServer(t *testing.T, idp *fakeIdP) http.Handler {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return New(st, Config{OIDC: &OIDCConfig{Issuer: idp.srv.URL, ClientID: idp.clientID, PublicURL: "https://books.example.org", AdminGroup: "books-tracker-admin"}},
		fstest.MapFS{"index.html": {Data: []byte("hi")}})
}

// startLogin hits /auth/login, records what the provider would see, and returns the state cookie and state.
func startLogin(t *testing.T, h http.Handler, idp *fakeIdP) (*http.Cookie, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/auth/login", nil))
	if rec.Code != http.StatusFound {
		t.Fatalf("login: %d %s", rec.Code, rec.Body.String())
	}
	loc, err := url.Parse(rec.Header().Get("Location"))
	if err != nil || !strings.HasPrefix(loc.String(), idp.srv.URL+"/authorize") {
		t.Fatalf("bad redirect: %v", rec.Header().Get("Location"))
	}
	q := loc.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" || q.Get("nonce") == "" || q.Get("state") == "" {
		t.Fatalf("missing PKCE/nonce/state: %v", q)
	}
	if q.Get("redirect_uri") != "https://books.example.org/auth/callback" || q.Get("client_id") != idp.clientID {
		t.Fatalf("redirect/client: %v", q)
	}
	idp.challenge, idp.nonce = q.Get("code_challenge"), q.Get("nonce")
	var c *http.Cookie
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == stateCookie {
			c = ck
		}
	}
	if c == nil || !c.HttpOnly || c.Value != q.Get("state") {
		t.Fatalf("state cookie: %+v", c)
	}
	return c, q.Get("state")
}

func callback(h http.Handler, c *http.Cookie, query string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", "/auth/callback?"+query, nil)
	if c != nil {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func sessionCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == cookieName && c.Value != "" {
			return c
		}
	}
	return nil
}

func TestOIDCLoginEndToEnd(t *testing.T) {
	idp := newFakeIdP(t, "book-tracker")
	h := newOIDCServer(t, idp)
	c, state := startLogin(t, h, idp)

	rec := callback(h, c, "code=abc&state="+state)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("callback: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	sc := sessionCookie(rec)
	if sc == nil || !sc.HttpOnly {
		t.Fatal("no session cookie")
	}
	req := httptest.NewRequest("GET", "/api/me", nil)
	req.AddCookie(sc)
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	if out.Code != http.StatusOK || !strings.Contains(out.Body.String(), "Alice Martin") {
		t.Fatalf("me: %d %s", out.Code, out.Body.String())
	}

	// The same identity (sub) maps to the same user on the next login, with refreshed claims.
	idp.claims["name"] = "Alice M."
	c, state = startLogin(t, h, idp)
	sc = sessionCookie(callback(h, c, "code=abc&state="+state))
	req = httptest.NewRequest("GET", "/api/me", nil)
	req.AddCookie(sc)
	out = httptest.NewRecorder()
	h.ServeHTTP(out, req)
	if !strings.Contains(out.Body.String(), `"id":1`) || !strings.Contains(out.Body.String(), "Alice M.") {
		t.Fatalf("second login: %s", out.Body.String())
	}
}

func TestOIDCCallbackRejections(t *testing.T) {
	idp := newFakeIdP(t, "book-tracker")
	h := newOIDCServer(t, idp)

	expectFail := func(name string, rec *httptest.ResponseRecorder, code string) {
		t.Helper()
		if loc := rec.Header().Get("Location"); rec.Code != http.StatusSeeOther || !strings.Contains(loc, "login_error="+code) || sessionCookie(rec) != nil {
			t.Fatalf("%s: want redirect with login_error=%s and no session, got %d %q", name, code, rec.Code, loc)
		}
	}

	c, state := startLogin(t, h, idp)
	expectFail("no cookie", callback(h, nil, "code=abc&state="+state), "failed")
	expectFail("state mismatch", callback(h, &http.Cookie{Name: stateCookie, Value: "other"}, "code=abc&state="+state), "failed")
	expectFail("unknown state", callback(h, &http.Cookie{Name: stateCookie, Value: "x"}, "code=abc&state=x"), "expired")
	expectFail("denied", callback(h, c, "error=access_denied"), "denied")

	// A state can be used once.
	c, state = startLogin(t, h, idp)
	if rec := callback(h, c, "code=abc&state="+state); sessionCookie(rec) == nil {
		t.Fatal("first use should work")
	}
	expectFail("replay", callback(h, c, "code=abc&state="+state), "expired")

	// A wrong nonce in the ID token is refused.
	idp.wrongNonce = true
	c, state = startLogin(t, h, idp)
	expectFail("wrong nonce", callback(h, c, "code=abc&state="+state), "failed")
	idp.wrongNonce = false

	// A PKCE mismatch at the token endpoint is refused.
	c, state = startLogin(t, h, idp)
	idp.challenge = "tampered"
	expectFail("pkce", callback(h, c, "code=abc&state="+state), "failed")
}

func TestOIDCUnreachableProviderRedirectsWithError(t *testing.T) {
	idp := newFakeIdP(t, "book-tracker")
	h := newOIDCServer(t, idp)
	idp.srv.Close()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/auth/login", nil))
	if rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "login_error=unavailable") {
		t.Fatalf("got %d %s", rec.Code, rec.Header().Get("Location"))
	}
}

func TestDisplayName(t *testing.T) {
	for _, c := range []struct{ display, name, user, given, email, want string }{
		{"Ally", "Alice Martin", "alice", "", "a@x.org", "Ally"},
		{"", "Alice Martin", "alice", "", "a@x.org", "Alice Martin"},
		{"", "", "alice", "", "a@x.org", "alice"},
		{"", "", "", "", "bob@x.org", "bob"},
		{"", "", "", "", "", "reader"},
	} {
		if got := displayName(c.display, c.name, c.user, c.given, c.email); got != c.want {
			t.Errorf("displayName%+v = %q, want %q", c, got, c.want)
		}
	}
}

func TestConfigReportsOIDC(t *testing.T) {
	idp := newFakeIdP(t, "book-tracker")
	h := newOIDCServer(t, idp)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/config", nil))
	if !strings.Contains(rec.Body.String(), `"oidc":true`) {
		t.Fatalf("config: %s", rec.Body.String())
	}
}

func TestOIDCAdminRoleFollowsGroups(t *testing.T) {
	idp := newFakeIdP(t, "book-tracker")
	h := newOIDCServer(t, idp)
	isAdmin := func() bool {
		c, state := startLogin(t, h, idp)
		sc := sessionCookie(callback(h, c, "code=abc&state="+state))
		if sc == nil {
			t.Fatal("no session")
		}
		req := httptest.NewRequest("GET", "/api/me", nil)
		req.AddCookie(sc)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return strings.Contains(rec.Body.String(), `"is_admin":true`)
	}
	if isAdmin() {
		t.Fatal("no groups: must not be admin")
	}
	idp.claims["groups"] = []string{"books-tracker-users"}
	if isAdmin() {
		t.Fatal("users group only: must not be admin")
	}
	idp.claims["groups"] = []string{"books-tracker-users", "books-tracker-admin"}
	if !isAdmin() {
		t.Fatal("admin group: must be admin")
	}
	idp.claims["groups"] = []string{"books-tracker-users"}
	if isAdmin() {
		t.Fatal("removed from the admin group: the role must be withdrawn at the next sign-in")
	}
}
