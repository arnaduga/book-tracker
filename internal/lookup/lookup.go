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
	// CoverURLs are extra cover candidates from a source that knows an image by other means than a URL
	// field (the BnF, through the record identifier). Not sent to the browser: see CoverCandidates.
	CoverURLs []string `json:"-"`
	Sources   []string `json:"sources"`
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
	dst.CoverURLs = append(dst.CoverURLs, src.CoverURLs...)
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

// Searcher is implemented by the providers that can also search by title.
type Searcher interface {
	Search(ctx context.Context, query string) ([]Metadata, error)
}

// maxSearchResults caps what the selection dialog has to show.
const maxSearchResults = 15

// Search looks a title up in every provider that supports it, concurrently, and returns the editions that carry an
// ISBN, without duplicates, in provider order (so BnF editions come first).
func Search(ctx context.Context, providers []Provider, query string) []Metadata {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}
	results := make([][]Metadata, len(providers))
	var wg sync.WaitGroup
	for i, p := range providers {
		s, ok := p.(Searcher)
		if !ok {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			pctx, cancel := context.WithTimeout(ctx, 8*time.Second)
			defer cancel()
			ms, err := s.Search(pctx, query)
			if err != nil {
				log.Printf("search %s: %v", p.Name(), err)
				return
			}
			results[i] = ms
		}()
	}
	wg.Wait()
	out := []Metadata{}
	seen := map[string]bool{}
	for _, ms := range results {
		for _, m := range ms {
			if m.ISBN13 == "" || seen[m.ISBN13] || len(out) >= maxSearchResults {
				continue
			}
			seen[m.ISBN13] = true
			if m.Authors == nil {
				m.Authors = []string{}
			}
			out = append(out, m)
		}
	}
	return out
}

// toISBN13 returns the bare ISBN-13 for an ISBN-10 or ISBN-13 written in any form, or "" if it is neither.
func toISBN13(s string) string {
	var d []byte
	for _, c := range []byte(s) {
		switch {
		case c >= '0' && c <= '9', (c == 'X' || c == 'x') && len(d) == 9:
			d = append(d, c)
		case c == '-' || c == ' ':
		default:
			return "" // text after the number ("2-07-036822-X (br.)") is not an ISBN we trust
		}
	}
	switch len(d) {
	case 13:
		if sum := isbn13Sum(string(d)); sum%10 == 0 && (d[0] == '9') {
			return string(d)
		}
	case 10:
		core := "978" + string(d[:9])
		return core + string(rune('0'+(10-isbn13Sum(core+"0")%10)%10))
	}
	return ""
}

func isbn13Sum(s string) int {
	sum := 0
	for i := 0; i < len(s); i++ {
		w := 1
		if i%2 == 1 {
			w = 3
		}
		sum += int(s[i]-'0') * w
	}
	return sum
}
