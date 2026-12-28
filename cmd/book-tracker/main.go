package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	booktracker "github.com/arnaud/book-tracker"
	"github.com/arnaud/book-tracker/internal/server"
	"github.com/arnaud/book-tracker/internal/store"
	"github.com/arnaud/book-tracker/internal/version"
	"github.com/arnaud/book-tracker/web"
)

func main() {
	addr := env("BT_ADDR", ":8080")
	dataDir := env("BT_DATA_DIR", "./data")

	if err := os.MkdirAll(filepath.Join(dataDir, "covers"), 0o750); err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dataDir, "book-tracker.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	var assets fs.FS
	if dir := env("BT_WEB_DIR", ""); dir != "" {
		// Development: serve the front-end from disk so edits show up on reload.
		assets = os.DirFS(dir)
	} else {
		sub, err := fs.Sub(web.Files, "static")
		if err != nil {
			log.Fatal(err)
		}
		assets = sub
	}
	oidcCfg := oidcFromEnv()
	if err := checkDevLogin(env("BT_DEV_LOGIN", "") == "1", env("BT_PUBLIC_URL", "")); err != nil {
		log.Fatal(err)
	}
	handler := server.New(st, server.Config{
		OIDC:      oidcCfg,
		Changelog: booktracker.WhatsNew,
		DevLogin:  env("BT_DEV_LOGIN", "") == "1",
		// Cookies are Secure whenever the public URL is https (or when forced).
		SecureCookies: env("BT_SECURE_COOKIES", "") == "1" || strings.HasPrefix(env("BT_PUBLIC_URL", ""), "https://"),
		CoversDir:     filepath.Join(dataDir, "covers"),
		// BT_GOOGLE_BOOKS_API_KEY wins; GOOGLE_BOOKS_API_KEY is accepted too.
		GoogleBooksAPIKey: env("BT_GOOGLE_BOOKS_API_KEY", env("GOOGLE_BOOKS_API_KEY", "")),
	}, assets)

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		for range time.Tick(time.Hour) {
			if err := st.PurgeExpiredSessions(); err != nil {
				log.Printf("purge sessions: %v", err)
			}
			// Covers fetched by a lookup that was never saved.
			if n, err := server.PurgeOrphanCovers(st, filepath.Join(dataDir, "covers"), 24*time.Hour); err != nil {
				log.Printf("purge covers: %v", err)
			} else if n > 0 {
				log.Printf("purged %d unused cover files", n)
			}
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()

	log.Printf("book-tracker %s listening on %s (data: %s)", version.String(), addr, dataDir)
	// Optional built-in HTTPS for local tests on a phone (the camera needs a secure origin).
	// In the cluster TLS is terminated by the ingress, so these stay unset there.
	certFile, keyFile := env("BT_TLS_CERT", ""), env("BT_TLS_KEY", "")
	serve := srv.ListenAndServe
	if certFile != "" || keyFile != "" {
		if certFile == "" || keyFile == "" {
			log.Fatal("BT_TLS_CERT and BT_TLS_KEY must be set together")
		}
		serve = func() error { return srv.ListenAndServeTLS(certFile, keyFile) }
	}
	if err := serve(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// oidcFromEnv reads the OIDC settings. It returns nil when none is set, and stops the program when
// the configuration is only partly there (better than silently running without sign-in).
func oidcFromEnv() *server.OIDCConfig {
	c := server.OIDCConfig{
		Issuer:       strings.TrimRight(env("BT_OIDC_ISSUER", ""), "/"),
		ClientID:     env("BT_OIDC_CLIENT_ID", ""),
		ClientSecret: env("BT_OIDC_CLIENT_SECRET", ""),
		AdminGroup:   env("BT_ADMIN_GROUP", ""),
		PublicURL:    env("BT_PUBLIC_URL", ""),
	}
	if c.Issuer == "" && c.ClientID == "" && c.ClientSecret == "" {
		return nil
	}
	if c.Issuer == "" || c.ClientID == "" || c.PublicURL == "" {
		log.Fatal("OIDC needs BT_OIDC_ISSUER, BT_OIDC_CLIENT_ID and BT_PUBLIC_URL (BT_OIDC_CLIENT_SECRET is optional for a public client)")
	}
	log.Printf("OIDC sign-in enabled (issuer %s, redirect %s/auth/callback, admin group %q)", c.Issuer, strings.TrimRight(c.PublicURL, "/"), c.AdminGroup)
	return &c
}

// checkDevLogin refuses the passwordless dev login on a public https deployment: anyone could sign in as
// "admin" there. (Local http URLs and runs without a public URL stay allowed.)
func checkDevLogin(devLogin bool, publicURL string) error {
	if devLogin && strings.HasPrefix(strings.ToLower(publicURL), "https://") {
		return errors.New("BT_DEV_LOGIN=1 is not allowed when BT_PUBLIC_URL is https: unset BT_DEV_LOGIN")
	}
	return nil
}
