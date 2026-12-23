package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const maxCoverBytes = 5 << 20

// Cover images are only downloaded from the hosts our metadata sources use. The URL comes from the
// browser (it was returned by a lookup), so this allowlist is what stops the server from being
// used to fetch arbitrary internal or external addresses.
var coverHostSuffixes = []string{"openlibrary.org", "archive.org", "books.google.com", "googleusercontent.com", "gstatic.com"}

func coverHostAllowed(host string) bool {
	host = strings.ToLower(host)
	for _, suffix := range coverHostSuffixes {
		if host == suffix || strings.HasSuffix(host, "."+suffix) {
			return true
		}
	}
	return false
}

// Doer is the part of *http.Client used to download covers.
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// CoverStore downloads cover images into Dir under content-addressed names.
type CoverStore struct {
	Dir    string
	Client Doer
	Allow  func(host string) bool
}

// NewCoverStore returns a store that downloads from the allowlisted hosts only, redirects included.
func NewCoverStore(dir string) *CoverStore {
	cs := &CoverStore{Dir: dir, Allow: coverHostAllowed}
	cs.Client = &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 4 {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "https" || !cs.Allow(req.URL.Hostname()) {
				return fmt.Errorf("redirect to a host that is not allowed: %s", req.URL.Hostname())
			}
			return nil
		},
	}
	return cs
}

var coverNameRe = regexp.MustCompile(`^[0-9a-f]{16}\.(jpg|png|webp)$`)

var coverExt = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}

// Fetch downloads the image at rawURL and returns the stored file name.
func (cs *CoverStore) Fetch(ctx context.Context, rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || !cs.Allow(u.Hostname()) {
		return "", errors.New("cover URL is not allowed")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "book-tracker/1.0 (self-hosted reading log)")
	resp, err := cs.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("cover download: HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxCoverBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) < 1500 && len(data) <= maxCoverBytes { // Open Library and Google serve a 1x1 or tiny placeholder when they have no cover
		return "", errors.New("cover is a placeholder")
	}
	return cs.Save(data)
}

// Errors returned by Save.
var (
	ErrCoverTooLarge = errors.New("cover is too large")
	ErrCoverNotImage = errors.New("cover is not a JPEG, PNG or WebP image")
)

// Save validates image bytes (type sniffed from the content, size limited) and stores them
// under a content-hash name, returning the file name.
func (cs *CoverStore) Save(data []byte) (string, error) {
	if len(data) > maxCoverBytes {
		return "", ErrCoverTooLarge
	}
	ext, ok := coverExt[http.DetectContentType(data)]
	if !ok {
		return "", ErrCoverNotImage
	}
	sum := sha256.Sum256(data)
	name := hex.EncodeToString(sum[:8]) + ext
	path := filepath.Join(cs.Dir, name)
	if _, err := os.Stat(path); err == nil {
		return name, nil
	}
	tmp, err := os.CreateTemp(cs.Dir, "cover-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return "", err
	}
	return name, os.Rename(tmp.Name(), path)
}

// serveCover serves a stored cover. File names are content hashes, so they can be cached forever.
func (s *Server) serveCover(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if s.covers == nil || !coverNameRe.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, filepath.Join(s.covers.Dir, name))
}
