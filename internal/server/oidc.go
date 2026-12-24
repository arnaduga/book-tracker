package server

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// OIDCConfig configures sign-in through an OpenID Connect provider (pocket-id).
// Flow: authorization code + PKCE (S256), state bound to the browser by a cookie, nonce in the ID token.
type OIDCConfig struct {
	Issuer       string // e.g. https://id.example.org
	ClientID     string
	ClientSecret string // empty for a public client (PKCE only)
	AdminGroup   string // members of this group ("groups" claim) are administrators; empty: nobody
	PublicURL    string // public base URL of this app; the redirect URI is PublicURL + /auth/callback
}

const (
	stateCookie = "oidc_state"
	loginTTL    = 10 * time.Minute
)

type oidcClient struct {
	cfg OIDCConfig

	mu       sync.Mutex
	oauth    *oauth2.Config
	verifier *oidc.IDTokenVerifier
}

// get discovers the provider on first use and caches it. Discovery is lazy so that the app starts
// even when the identity provider is briefly unreachable; the next login attempt retries.
func (c *oidcClient) get(ctx context.Context) (*oauth2.Config, *oidc.IDTokenVerifier, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.oauth != nil {
		return c.oauth, c.verifier, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	provider, err := oidc.NewProvider(ctx, c.cfg.Issuer)
	if err != nil {
		return nil, nil, fmt.Errorf("oidc discovery for %s: %w", c.cfg.Issuer, err)
	}
	style := oauth2.AuthStyleAutoDetect
	if c.cfg.ClientSecret == "" {
		style = oauth2.AuthStyleInParams
	}
	ep := provider.Endpoint()
	ep.AuthStyle = style
	c.oauth = &oauth2.Config{
		ClientID:     c.cfg.ClientID,
		ClientSecret: c.cfg.ClientSecret,
		Endpoint:     ep,
		RedirectURL:  strings.TrimRight(c.cfg.PublicURL, "/") + "/auth/callback",
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email", "groups"},
	}
	c.verifier = provider.Verifier(&oidc.Config{ClientID: c.cfg.ClientID, SupportedSigningAlgs: []string{"RS256", "PS256", "ES256", "ES384"}})
	return c.oauth, c.verifier, nil
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (s *Server) loginRedirect(w http.ResponseWriter, r *http.Request, code string) {
	http.Redirect(w, r, "/?login_error="+url.QueryEscape(code), http.StatusSeeOther)
}

// handleLogin starts the authorization code flow.
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	oauth, _, err := s.oidc.get(r.Context())
	if err != nil {
		log.Printf("login: %v", err)
		s.loginRedirect(w, r, "unavailable")
		return
	}
	state, err1 := randomToken(24)
	nonce, err2 := randomToken(24)
	verifier := oauth2.GenerateVerifier()
	if err := errors.Join(err1, err2); err != nil {
		log.Printf("login: %v", err)
		s.loginRedirect(w, r, "failed")
		return
	}
	if err := s.store.SaveLoginState(state, verifier, nonce, loginTTL); err != nil {
		log.Printf("login: %v", err)
		s.loginRedirect(w, r, "failed")
		return
	}
	// The cookie ties the callback to this browser (protects against login CSRF).
	http.SetCookie(w, &http.Cookie{
		Name: stateCookie, Value: state, Path: "/auth", MaxAge: int(loginTTL.Seconds()),
		HttpOnly: true, Secure: s.cfg.SecureCookies, SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, oauth.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oidc.Nonce(nonce)), http.StatusFound)
}

// handleCallback finishes the flow: checks state, exchanges the code, verifies the ID token, opens a session.
func (s *Server) handleCallback(w http.ResponseWriter, r *http.Request) {
	// Whatever happens, the state cookie is single use.
	http.SetCookie(w, &http.Cookie{Name: stateCookie, Path: "/auth", MaxAge: -1, HttpOnly: true, Secure: s.cfg.SecureCookies, SameSite: http.SameSiteLaxMode})

	q := r.URL.Query()
	if e := q.Get("error"); e != "" {
		if e == "access_denied" {
			s.loginRedirect(w, r, "denied")
		} else {
			log.Printf("login: provider returned error %q: %s", e, q.Get("error_description"))
			s.loginRedirect(w, r, "failed")
		}
		return
	}
	state, code := q.Get("state"), q.Get("code")
	c, err := r.Cookie(stateCookie)
	if err != nil || state == "" || code == "" || subtle.ConstantTimeCompare([]byte(c.Value), []byte(state)) != 1 {
		s.loginRedirect(w, r, "failed")
		return
	}
	verifier, nonce, err := s.store.TakeLoginState(state)
	if err != nil {
		s.loginRedirect(w, r, "expired")
		return
	}
	oauth, idVerifier, err := s.oidc.get(r.Context())
	if err != nil {
		log.Printf("login: %v", err)
		s.loginRedirect(w, r, "unavailable")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	tok, err := oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		log.Printf("login: code exchange: %v", err)
		s.loginRedirect(w, r, "failed")
		return
	}
	raw, _ := tok.Extra("id_token").(string)
	idToken, err := idVerifier.Verify(ctx, raw)
	if err != nil || subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(nonce)) != 1 {
		log.Printf("login: invalid ID token: %v", err)
		s.loginRedirect(w, r, "failed")
		return
	}
	var claims struct {
		DisplayName       string   `json:"display_name"`
		Name              string   `json:"name"`
		PreferredUsername string   `json:"preferred_username"`
		GivenName         string   `json:"given_name"`
		Email             string   `json:"email"`
		Groups            []string `json:"groups"`
	}
	if err := idToken.Claims(&claims); err != nil {
		log.Printf("login: claims: %v", err)
		s.loginRedirect(w, r, "failed")
		return
	}
	user, err := s.store.UpsertUser(idToken.Subject, displayName(claims.DisplayName, claims.Name, claims.PreferredUsername, claims.GivenName, claims.Email), claims.Email)
	if err == nil {
		// The role follows the provider's groups at every sign-in (demoted there = demoted here).
		err = s.store.SetUserAdmin(user.ID, s.oidc.cfg.AdminGroup != "" && slices.Contains(claims.Groups, s.oidc.cfg.AdminGroup))
	}
	if err == nil {
		err = s.startSession(w, user)
	}
	if err != nil {
		log.Printf("login: %v", err)
		s.loginRedirect(w, r, "failed")
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// displayName picks the best human name among the identity claims (pocket-id's "Display name" first).
func displayName(display, name, username, given, email string) string {
	for _, c := range []string{display, name, username, given} {
		if c = strings.TrimSpace(c); c != "" {
			return c
		}
	}
	if i := strings.IndexByte(email, '@'); i > 0 {
		return email[:i]
	}
	return "reader"
}
