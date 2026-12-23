// Package lookup finds book metadata from an ISBN by querying several public sources
// (BnF, Google Books, Open Library) in parallel and merging their answers field by field.
package lookup

import (
	"context"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Metadata is what the sources know about a book. Zero values mean "unknown".
type Metadata struct {
	ISBN13        string   `json:"isbn13"`
	Title         string   `json:"title,omitempty"`
	Subtitle      string   `json:"subtitle,omitempty"`
	Authors       []string `json:"authors"`
	Series        string   `json:"series,omitempty"`
	SeriesNumber  *float64 `json:"series_number,omitempty"`
	Publisher     string   `json:"publisher,omitempty"`
	PublishedDate string   `json:"published_date,omitempty"`
	Pages         int      `json:"pages,omitempty"`
	Language      string   `json:"language,omitempty"` // ISO 639-1
	Description   string   `json:"description,omitempty"`
	CoverURL      string   `json:"cover_url,omitempty"`
	Sources       []string `json:"sources"`
}

// Provider is one metadata source. Lookup returns (nil, nil) when the ISBN is unknown to it.
type Provider interface {
	Name() string
	Lookup(ctx context.Context, isbn13 string) (*Metadata, error)
}

// ErrNotFound means no source knows this ISBN.
var ErrNotFound = errors.New("isbn not found in any source")

// Find queries all providers concurrently (each with its own timeout) and merges the
// results. Providers earlier in the list win when several have a value for a field.
func Find(ctx context.Context, providers []Provider, isbn13 string) (Metadata, error) {
	results := make([]*Metadata, len(providers))
	var wg sync.WaitGroup
	for i, p := range providers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pctx, cancel := context.WithTimeout(ctx, 8*time.Second)
			defer cancel()
			m, err := p.Lookup(pctx, isbn13)
			if err != nil {
				log.Printf("lookup %s %s: %v", p.Name(), isbn13, err)
				return
			}
			results[i] = m
		}()
	}
	wg.Wait()

	out := Metadata{ISBN13: isbn13, Authors: []string{}, Sources: []string{}}
	found := false
	for i, m := range results {
		if m == nil {
			continue
		}
		found = true
		out.Sources = append(out.Sources, providers[i].Name())
		merge(&out, m)
	}
	if !found {
		return Metadata{}, ErrNotFound
	}
	return out, nil
}

func merge(dst, src *Metadata) {
	if dst.Title == "" {
		dst.Title = src.Title
	}
	if dst.Subtitle == "" {
		dst.Subtitle = src.Subtitle
	}
	if len(dst.Authors) == 0 {
		dst.Authors = append(dst.Authors, src.Authors...)
	}
	if dst.Series == "" && src.Series != "" {
		dst.Series, dst.SeriesNumber = src.Series, src.SeriesNumber
	}
	if dst.Publisher == "" {
		dst.Publisher = src.Publisher
	}
	if dst.PublishedDate == "" {
		dst.PublishedDate = src.PublishedDate
	}
	if dst.Pages == 0 {
		dst.Pages = src.Pages
	}
	if dst.Language == "" {
		dst.Language = src.Language
	}
	if dst.Description == "" {
		dst.Description = src.Description
	}
	if dst.CoverURL == "" {
		dst.CoverURL = src.CoverURL
	}
}

var (
	yearRe = regexp.MustCompile(`(?:^|\D)((?:1[5-9]|20)\d{2})(?:\D|$)`)
	isoRe  = regexp.MustCompile(`^\d{4}(-\d{2}(-\d{2})?)?$`)
)

// normalizeDate keeps ISO dates as they are and otherwise extracts a 4-digit year
// ("DL 2007", "Mar 1, 2007", "c1993" all become a year). Returns "" if none is found.
func normalizeDate(s string) string {
	s = strings.TrimSpace(s)
	if isoRe.MatchString(s) {
		return s
	}
	if m := yearRe.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return ""
}

var langCodes = map[string]string{
	"fre": "fr", "fra": "fr", "fr": "fr", "eng": "en", "en": "en", "spa": "es", "es": "es",
	"ger": "de", "deu": "de", "de": "de", "ita": "it", "it": "it", "por": "pt", "pt": "pt",
	"dut": "nl", "nld": "nl", "nl": "nl", "lat": "la", "rus": "ru", "jpn": "ja",
}

// normalizeLang maps ISO 639-2 ("fre") and 639-1 ("fr") codes to 639-1. Unknown codes give "".
func normalizeLang(code string) string {
	code = strings.ToLower(strings.TrimSpace(code))
	code = strings.TrimPrefix(code, "/languages/")
	return langCodes[code]
}

func cleanText(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// Doer is the part of *http.Client the providers need (lets tests inject fakes).
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}
