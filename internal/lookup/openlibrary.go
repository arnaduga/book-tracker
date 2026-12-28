package lookup

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// OpenLibrary queries openlibrary.org: good for English books, covers and sometimes series.
type OpenLibrary struct {
	Client  Doer
	BaseURL string // default https://openlibrary.org
}

func (OpenLibrary) Name() string { return "openlibrary" }

type olData struct {
	Title         string `json:"title"`
	Subtitle      string `json:"subtitle"`
	NumberOfPages int    `json:"number_of_pages"`
	PublishDate   string `json:"publish_date"`
	Authors       []struct {
		Name string `json:"name"`
	} `json:"authors"`
	Publishers []struct {
		Name string `json:"name"`
	} `json:"publishers"`
	Cover struct {
		Large  string `json:"large"`
		Medium string `json:"medium"`
	} `json:"cover"`
}

type olEdition struct {
	Series    []string `json:"series"`
	Languages []struct {
		Key string `json:"key"`
	} `json:"languages"`
	Description json.RawMessage `json:"description"`
}

func (o OpenLibrary) Lookup(ctx context.Context, isbn13 string) (*Metadata, error) {
	base := o.BaseURL
	if base == "" {
		base = "https://openlibrary.org"
	}
	params := url.Values{"bibkeys": {"ISBN:" + isbn13}, "format": {"json"}, "jscmd": {"data"}}
	body, err := get(ctx, o.Client, base+"/api/books?"+params.Encode())
	if err != nil || body == nil {
		return nil, err
	}
	var data map[string]olData
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("openlibrary: bad JSON: %w", err)
	}
	d, ok := data["ISBN:"+isbn13]
	if !ok || d.Title == "" {
		return nil, nil
	}
	m := &Metadata{
		Title: cleanText(d.Title), Subtitle: cleanText(d.Subtitle), Pages: d.NumberOfPages,
		PublishedDate: normalizeDate(d.PublishDate), CoverURL: firstNonEmpty(d.Cover.Large, d.Cover.Medium),
	}
	for _, a := range d.Authors {
		m.Authors = append(m.Authors, cleanText(a.Name))
	}
	if len(d.Publishers) > 0 {
		m.Publisher = cleanText(d.Publishers[0].Name)
	}

	// The edition record carries the series and language, which the "data" view omits.
	// Best effort: a failure here must not lose the rest.
	if eb, err := get(ctx, o.Client, base+"/isbn/"+isbn13+".json"); err == nil && eb != nil {
		var e olEdition
		if json.Unmarshal(eb, &e) == nil {
			if len(e.Series) > 0 {
				m.Series, m.SeriesNumber = splitSeries(e.Series[0])
			}
			if len(e.Languages) > 0 {
				m.Language = normalizeLang(e.Languages[0].Key)
			}
		}
	}
	return m, nil
}

var seriesNumRe = regexp.MustCompile(`^(.*?)\s*(?:[;,]\s*#?|#)\s*(?:(?:vol|v|no|n°|tome|book)\.?\s*)?(\d+(?:\.\d+)?)\s*$`)

// splitSeries turns "Harry Potter ; 3" or "Discworld, #4" into ("Harry Potter", 3).
func splitSeries(s string) (string, *float64) {
	s = cleanText(s)
	if m := seriesNumRe.FindStringSubmatch(s); m != nil && strings.TrimSpace(m[1]) != "" {
		if n, err := strconv.ParseFloat(m[2], 64); err == nil {
			return strings.TrimSpace(m[1]), &n
		}
	}
	return s, nil
}

// Search finds works by title. A work has many editions: the first ISBN-13 listed stands for it, and the form
// then looks that ISBN up (the user can still edit everything).
func (o OpenLibrary) Search(ctx context.Context, query string) ([]Metadata, error) {
	base := o.BaseURL
	if base == "" {
		base = "https://openlibrary.org"
	}
	params := url.Values{"title": {query}, "limit": {"6"}, "fields": {"title,author_name,first_publish_year,isbn,publisher"}}
	body, err := get(ctx, o.Client, base+"/search.json?"+params.Encode())
	if err != nil || body == nil {
		return nil, err
	}
	var res struct {
		Docs []struct {
			Title     string   `json:"title"`
			Authors   []string `json:"author_name"`
			Year      int      `json:"first_publish_year"`
			ISBN      []string `json:"isbn"`
			Publisher []string `json:"publisher"`
		} `json:"docs"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("openlibrary: bad JSON: %w", err)
	}
	var out []Metadata
	for _, d := range res.Docs {
		var isbn string
		for _, c := range d.ISBN {
			if len(strings.ReplaceAll(c, "-", "")) == 13 {
				if isbn = toISBN13(c); isbn != "" {
					break
				}
			}
		}
		if isbn == "" || d.Title == "" {
			continue
		}
		m := Metadata{ISBN13: isbn, Title: cleanText(d.Title), Authors: d.Authors, Sources: []string{o.Name()}}
		if d.Year > 0 {
			m.PublishedDate = strconv.Itoa(d.Year)
		}
		out = append(out, m)
	}
	return out, nil
}
