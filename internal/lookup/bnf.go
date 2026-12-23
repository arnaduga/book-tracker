package lookup

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// BnF queries the catalogue of the Bibliothèque nationale de France (SRU, UNIMARC).
// Best source for French editions; it provides no cover.
type BnF struct {
	Client  Doer
	BaseURL string // default https://catalogue.bnf.fr/api/SRU
}

func (BnF) Name() string { return "bnf" }

type unimarcRecord struct {
	Fields []struct {
		Tag  string `xml:"tag,attr"`
		Subs []struct {
			Code string `xml:"code,attr"`
			Text string `xml:",chardata"`
		} `xml:"subfield"`
	} `xml:"datafield"`
}

type sruResponse struct {
	Records []struct {
		Record unimarcRecord `xml:"recordData>record"`
	} `xml:"records>record"`
}

func (b BnF) Lookup(ctx context.Context, isbn13 string) (*Metadata, error) {
	base := b.BaseURL
	if base == "" {
		base = "https://catalogue.bnf.fr/api/SRU"
	}
	// The BnF indexes some ISBNs bare and others hyphenated: try both.
	for _, q := range []string{isbn13, hyphenate(isbn13)} {
		if q == "" {
			continue
		}
		params := url.Values{
			"version": {"1.2"}, "operation": {"searchRetrieve"}, "recordSchema": {"unimarcxchange"},
			"maximumRecords": {"1"}, "query": {fmt.Sprintf(`bib.isbn adj "%s"`, q)},
		}
		body, err := get(ctx, b.Client, base+"?"+params.Encode())
		if err != nil {
			return nil, err
		}
		if body == nil {
			continue
		}
		m, err := parseBnF(body)
		if err != nil {
			return nil, err
		}
		if m != nil {
			return m, nil
		}
	}
	return nil, nil
}

// hyphenate guesses the hyphenated form of a French-language ISBN-13 (978-2-XX-XXXXXX-X).
// The publisher part has a variable length, so this is a best effort; a miss just finds no record.
// Other language groups return "".
func hyphenate(isbn13 string) string {
	if len(isbn13) != 13 || !strings.HasPrefix(isbn13, "9782") {
		return ""
	}
	return isbn13[:3] + "-" + isbn13[3:4] + "-" + isbn13[4:6] + "-" + isbn13[6:12] + "-" + isbn13[12:]
}

func parseBnF(body []byte) (*Metadata, error) {
	var resp sruResponse
	if err := xml.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("bnf: bad XML: %w", err)
	}
	if len(resp.Records) == 0 {
		return nil, nil
	}
	rec := resp.Records[0].Record
	sub := func(tag, code string) string {
		for _, f := range rec.Fields {
			if f.Tag != tag {
				continue
			}
			for _, s := range f.Subs {
				if s.Code == code {
					return cleanText(s.Text)
				}
			}
		}
		return ""
	}

	m := &Metadata{}
	m.Title = sub("200", "a")
	m.Subtitle = sub("200", "e")
	// A numbered volume of a literary series is encoded as: $a series, $h number, $i volume title.
	if num, volTitle := sub("200", "h"), sub("200", "i"); num != "" && volTitle != "" {
		m.Series = m.Title
		m.Title = volTitle
		if n, err := strconv.ParseFloat(num, 64); err == nil {
			m.SeriesNumber = &n
		}
	}
	m.Publisher = sub("210", "c")
	m.PublishedDate = normalizeDate(sub("210", "d"))
	if d := sub("100", "a"); m.PublishedDate == "" && len(d) >= 13 { // general processing data, positions 9-12 = first date
		m.PublishedDate = normalizeDate(d[9:13])
	}
	if pm := pagesRe.FindStringSubmatch(sub("215", "a")); pm != nil {
		m.Pages, _ = strconv.Atoi(pm[1])
	}
	m.Language = normalizeLang(sub("101", "a"))
	m.Description = sub("330", "a")

	for _, f := range rec.Fields {
		if f.Tag != "700" && f.Tag != "701" {
			continue
		}
		var family, given string
		for _, s := range f.Subs {
			switch s.Code {
			case "a":
				family = cleanText(s.Text)
			case "b":
				given = cleanText(s.Text)
			}
		}
		if name := strings.TrimSpace(given + " " + family); name != "" {
			m.Authors = append(m.Authors, name)
		}
	}
	if m.Title == "" {
		return nil, nil
	}
	return m, nil
}

var pagesRe = regexp.MustCompile(`(\d+)\s*p\.`)

// get performs a GET and returns the body (limited to 4 MiB).
func get(ctx context.Context, c Doer, u string) ([]byte, error) {
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "book-tracker/1.0 (self-hosted reading log)")
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, req.URL.Host)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
}
