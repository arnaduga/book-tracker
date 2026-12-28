package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/arnaud/book-tracker/internal/lookup"
	"github.com/arnaud/book-tracker/internal/store"
)

const (
	maxCoverBytes = 5 << 20
	minCoverBytes = 4096
)

// Cover images are only downloaded from the hosts our metadata sources use. The URL comes from the
// browser (it was returned by a lookup), so this allowlist is what stops the server from being
// used to fetch arbitrary internal or external addresses.
var coverHostSuffixes = []string{
	"openlibrary.org", "archive.org", "books.google.com", "googleusercontent.com", "gstatic.com", // Open Library, Google Books
	"catalogue.bnf.fr", "images.epagine.fr", "images-na.ssl-images-amazon.com", // BnF, Hachette Livre distribution, Amazon
}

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
	if u.Hostname() == "catalogue.bnf.fr" {
		if err := lookup.WaitBnF(ctx); err != nil { // the catalogue cuts off clients that go too fast
			return "", err
		}
	}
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
	// Sources answer 200 with a stock "no image" picture when they have no cover: a 1x1 gif (Amazon, Open Library),
	// a 1.2 KB PNG (Google), a 2.7 KB PNG (Epagine). A real cover is always bigger than this.
	if len(data) < minCoverBytes {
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
	return cs.write(hex.EncodeToString(sum[:8])+ext, data)
}

// Restore puts back a cover taken from a backup, under the name it had. The name must be the one Save would give
// these bytes (so a backup cannot plant a file under another name), and the bytes must be an image. Unlike Save, a
// small image is accepted: it was stored by an earlier version, and a book may refer to it.
func (cs *CoverStore) Restore(name string, data []byte) error {
	if !coverNameRe.MatchString(name) || len(data) > maxCoverBytes {
		return ErrCoverNotImage
	}
	ext, ok := coverExt[http.DetectContentType(data)]
	sum := sha256.Sum256(data)
	if !ok || name != hex.EncodeToString(sum[:8])+ext {
		return ErrCoverNotImage
	}
	_, err := cs.write(name, data)
	return err
}

// write stores the bytes under name unless they are already there.
func (cs *CoverStore) write(name string, data []byte) (string, error) {
	path := filepath.Join(cs.Dir, name)
	if _, err := os.Stat(path); err == nil {
		// Known image: refresh its date so that the cleanup of unused covers leaves it alone for now.
		now := time.Now()
		_ = os.Chtimes(path, now, now)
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
	if err := os.Chmod(tmp.Name(), 0o640); err != nil {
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

// Has reports whether a cover file with this name exists (names are validated, so this cannot leave Dir).
func (cs *CoverStore) Has(name string) bool {
	if !coverNameRe.MatchString(name) {
		return false
	}
	_, err := os.Stat(filepath.Join(cs.Dir, name))
	return err == nil
}

type coverResult struct {
	name string
	err  error
}

// Find downloads the candidates in parallel and keeps the first one, in list order, that is a real image: a
// slow or failing source never delays a better one more than the shared timeout, and as soon as the best
// available answer is known the other downloads are cancelled. It returns the stored file name and the
// candidate URL it came from, or ErrNoCover.
func (cs *CoverStore) Find(ctx context.Context, urls []string) (name, from string, err error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	results := make([]chan coverResult, len(urls))
	for i, u := range urls {
		results[i] = make(chan coverResult, 1)
		go func() {
			n, err := cs.Fetch(ctx, u)
			results[i] <- coverResult{n, err}
		}()
	}
	for i := range urls {
		r := <-results[i]
		if r.err != nil {
			log.Printf("cover candidate %s: %v", urlHost(urls[i]), r.err)
			continue
		}
		cancel()
		go cs.dropLosers(results[i+1:], r.name)
		return r.name, urls[i], nil
	}
	return "", "", ErrNoCover
}

// dropLosers deletes the files that lower-priority candidates stored before they were cancelled.
// The file kept by the caller is never touched, even when another candidate produced the same image.
func (cs *CoverStore) dropLosers(rest []chan coverResult, keep string) {
	for _, ch := range rest {
		if r := <-ch; r.err == nil && r.name != keep {
			_ = os.Remove(filepath.Join(cs.Dir, r.name))
		}
	}
}

func urlHost(raw string) string {
	if u, err := url.Parse(raw); err == nil {
		return u.Hostname()
	}
	return "?"
}

// ErrNoCover means no candidate gave a usable image.
var ErrNoCover = errors.New("no cover found")

// PurgeOrphanCovers deletes cover files that no book uses and that are older than maxAge. Covers found by an
// online lookup are stored before the book is saved, so a lookup that is abandoned leaves a file behind.
func PurgeOrphanCovers(st *store.Store, dir string, maxAge time.Duration) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil || time.Since(info.ModTime()) < maxAge {
			continue
		}
		name := e.Name()
		stale := strings.HasSuffix(name, ".tmp") // an interrupted download
		if !stale && coverNameRe.MatchString(name) {
			used, err := st.CoverInUse(name)
			if err != nil {
				return removed, err
			}
			stale = !used
		}
		if stale && os.Remove(filepath.Join(dir, name)) == nil {
			removed++
		}
	}
	return removed, nil
}
