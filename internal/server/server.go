// Package server holds the HTTP layer: routing, sessions, JSON API and static files.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/arnaud/book-tracker/internal/lookup"
	"github.com/arnaud/book-tracker/internal/store"
	"github.com/arnaud/book-tracker/internal/version"
)

const (
	cookieName = "session"
	sessionTTL = 30 * 24 * time.Hour
	// adminSessionMax is how old a session may be for administrator actions. The role is only read from the
	// identity provider at sign-in, so this bounds how long a demoted administrator keeps the rights.
	adminSessionMax = 24 * time.Hour
)

// sessionCookieName: over https the cookie gets the __Host- prefix, so a sibling subdomain cannot set or
// shadow it (the browser only accepts the prefix with Secure, Path=/ and no Domain).
func (s *Server) sessionCookieName() string {
	if s.cfg.SecureCookies {
		return "__Host-" + cookieName
	}
	return cookieName
}

// Config is the server configuration.
type Config struct {
	// DevLogin enables /auth/dev, a passwordless login for local development.
	// It must never be enabled in production.
	DevLogin bool
	// SecureCookies sets the Secure flag on the session cookie (true behind HTTPS).
	SecureCookies bool
	// CoversDir is where downloaded cover images are stored and served from.
	CoversDir string
	// GoogleBooksAPIKey enables the Google Books source (anonymous access has no quota).
	GoogleBooksAPIKey string
	// Providers overrides the metadata sources (tests). Default: BnF, Google Books, Open Library.
	Providers []lookup.Provider
	// Changelog is the text served at /api/changelog: the user-facing release notes (WHATS_NEW.md, Keep a Changelog layout).
	Changelog string
	// OIDC enables sign-in through an OpenID Connect provider (nil: only the dev login, if enabled).
	OIDC *OIDCConfig
	// Covers overrides the cover downloader (tests).
	Covers *CoverStore
}

// Server wires the store, the config and the static assets together.
type Server struct {
	store     *store.Store
	cfg       Config
	web       fs.FS
	providers []lookup.Provider
	covers    *CoverStore
	oidc      *oidcClient

	lookupLimit, coverLimit, writeLimit, backupLimit, importLimit *limiter
}

// New builds the HTTP handler.
func New(st *store.Store, cfg Config, web fs.FS) http.Handler {
	s := &Server{store: st, cfg: cfg, web: web, providers: cfg.Providers, covers: cfg.Covers,
		lookupLimit: newLimiter(3*time.Second, 20), coverLimit: newLimiter(6*time.Second, 10), writeLimit: newLimiter(2*time.Second, 30), backupLimit: newLimiter(time.Minute, 3), importLimit: newLimiter(1500*time.Millisecond, 30)}
	if s.providers == nil {
		s.providers = []lookup.Provider{
			lookup.BnF{}, // first: best data for French editions
			lookup.GoogleBooks{APIKey: cfg.GoogleBooksAPIKey},
			lookup.OpenLibrary{},
		}
	}
	if cfg.OIDC != nil {
		s.oidc = &oidcClient{cfg: *cfg.OIDC}
	}
	if s.covers == nil && cfg.CoversDir != "" {
		s.covers = NewCoverStore(cfg.CoversDir)
	}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /api/config", s.handleConfig)
	mux.HandleFunc("GET /api/changelog", s.handleChangelog)
	mux.HandleFunc("GET /api/me", s.requireUser(s.handleMe))
	mux.HandleFunc("PUT /api/me", s.requireUser(s.handleUpdateMe))
	mux.HandleFunc("GET /api/users", s.requireUser(s.handleListUsers))
	mux.HandleFunc("GET /api/admin/backup/database", s.requireAdmin(limited(s.backupLimit, s.handleAdminBackup)))
	mux.HandleFunc("GET /api/admin/backup/archive", s.requireAdmin(limited(s.backupLimit, s.handleAdminArchive)))
	mux.HandleFunc("POST /api/admin/restore", s.requireAdmin(limited(s.backupLimit, s.handleAdminRestore)))
	mux.HandleFunc("GET /api/admin/users", s.requireAdmin(s.handleAdminUsers))
	mux.HandleFunc("DELETE /api/admin/users/{id}", s.requireAdmin(s.handleAdminDeleteUser))
	mux.HandleFunc("POST /api/admin/users/{id}/reads", s.requireAdmin(s.handleAdminCreateRead))
	mux.HandleFunc("PUT /api/admin/reads/{id}", s.requireAdmin(s.handleAdminUpdateRead))
	mux.HandleFunc("DELETE /api/admin/reads/{id}", s.requireAdmin(s.handleAdminDeleteRead))
	mux.HandleFunc("GET /api/admin/books", s.requireAdmin(s.handleAdminBooks))
	mux.HandleFunc("DELETE /api/admin/books/{id}", s.requireAdmin(s.handleAdminDeleteBook))
	mux.HandleFunc("POST /api/admin/books/{id}/merge", s.requireAdmin(s.handleAdminMergeBook))
	mux.HandleFunc("GET /api/books", s.requireUser(s.handleSearchBooks))
	mux.HandleFunc("POST /api/books", s.requireUser(limited(s.writeLimit, s.handleCreateBook)))
	mux.HandleFunc("PUT /api/books/{id}/cover", s.requireUser(limited(s.coverLimit, s.handleUploadCover)))
	mux.HandleFunc("DELETE /api/books/{id}/cover", s.requireUser(s.handleDeleteCover))
	mux.HandleFunc("GET /api/lookup", s.requireUser(limited(s.lookupLimit, s.handleLookup)))
	mux.HandleFunc("POST /api/import/resolve", s.requireUser(limited(s.importLimit, s.handleImportResolve)))
	mux.HandleFunc("GET /api/lookup/search", s.requireUser(limited(s.lookupLimit, s.handleSearchOnline)))
	mux.HandleFunc("GET /api/covers/search", s.requireUser(limited(s.lookupLimit, s.handleSearchCover)))
	mux.HandleFunc("GET /covers/{name}", s.serveCover)
	mux.HandleFunc("GET /api/books/{id}", s.requireUser(s.handleGetBook))
	mux.HandleFunc("PUT /api/books/{id}", s.requireUser(limited(s.writeLimit, s.handleUpdateBook)))
	mux.HandleFunc("GET /api/reads", s.requireUser(s.handleListReads))
	mux.HandleFunc("POST /api/reads", s.requireUser(s.handleCreateRead))
	mux.HandleFunc("PUT /api/reads/{id}", s.requireUser(s.handleUpdateRead))
	mux.HandleFunc("DELETE /api/reads/{id}", s.requireUser(s.handleDeleteRead))
	mux.HandleFunc("POST /auth/logout", s.handleLogout)
	if s.oidc != nil {
		mux.HandleFunc("GET /auth/login", s.handleLogin)
		mux.HandleFunc("GET /auth/callback", s.handleCallback)
	}
	if cfg.DevLogin {
		log.Println("WARNING: dev login enabled (/auth/dev)")
		mux.HandleFunc("GET /auth/dev", s.handleDevLogin)
	}
	// no-cache: browsers revalidate on each load, so a new release is never masked by stale assets.
	files := http.FileServerFS(web)
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		if strings.HasSuffix(r.URL.Path, ".webmanifest") {
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		files.ServeHTTP(w, r)
	}))

	// Cross-origin browser requests that change state are refused (CSRF), on top of SameSite=Lax cookies.
	// Requests without Origin / Sec-Fetch-Site headers (curl, tests) pass: they cannot come from a victim's browser.
	return securityHeaders(cfg.SecureCookies, http.NewCrossOriginProtection().Handler(mux))
}

type userHandler func(w http.ResponseWriter, r *http.Request, u store.User)

// requireUser rejects requests without a valid session with 401.
func (s *Server) requireUser(h userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.currentUser(r)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"code": "unauthenticated", "error": "unauthenticated"})
			return
		}
		h(w, r, u)
	}
}

func (s *Server) currentUser(r *http.Request) (store.User, error) {
	c, err := r.Cookie(s.sessionCookieName())
	if err != nil {
		return store.User{}, store.ErrNoSession
	}
	return s.store.UserBySession(c.Value)
}

func (s *Server) startSession(w http.ResponseWriter, u store.User) error {
	token, expires, err := s.store.CreateSession(u.ID, sessionTTL)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     s.sessionCookieName(),
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   s.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.DB.PingContext(ctx); err != nil {
		http.Error(w, "db unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte("ok"))
}

// handleConfig tells the (unauthenticated) front-end how sign-in works.
func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"dev_login": s.cfg.DevLogin, "oidc": s.oidc != nil, "version": version.Version, "commit": version.CommitShort()})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request, u store.User) {
	writeJSON(w, http.StatusOK, u)
}

// handleChangelog serves the changelog as Markdown. It is public, like the version in /api/config.
func (s *Server) handleChangelog(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Changelog == "" {
		fail(w, store.ErrNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	_, _ = w.Write([]byte(s.cfg.Changelog))
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(s.sessionCookieName()); err == nil {
		_ = s.store.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: s.sessionCookieName(), Path: "/", MaxAge: -1, HttpOnly: true, Secure: s.cfg.SecureCookies, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(http.StatusNoContent)
}

// handleDevLogin logs in as ?name=... (default "dev"), creating the user if needed.
func (s *Server) handleDevLogin(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "dev"
	}
	u, err := s.store.UpsertUser("dev:"+name, name, "")
	if err == nil {
		// Dev convenience: the dev user named "admin" is an administrator.
		err = s.store.SetUserAdmin(u.ID, name == "admin")
	}
	if err == nil {
		err = s.startSession(w, u)
	}
	if err != nil {
		log.Printf("dev login: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil && !errors.Is(err, context.Canceled) {
		log.Printf("write json: %v", err)
	}
}

// csp: scripts, fonts, images and connections only from this origin. Inline styles stay allowed because the
// UI sets a few style attributes; inline scripts, plugins, framing and foreign form targets are not.
const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; " +
	"object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

func securityHeaders(secure bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy", csp)
		h.Set("Permissions-Policy", "camera=(self), microphone=(), geolocation=(), payment=()")
		if secure {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}
