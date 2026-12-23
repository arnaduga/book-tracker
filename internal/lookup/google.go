package lookup

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// GoogleBooks queries the Google Books volumes API. It needs an API key: anonymous
// requests have a zero quota.
type GoogleBooks struct {
	Client  Doer
	APIKey  string
	BaseURL string // default https://www.googleapis.com/books/v1/volumes
}

func (GoogleBooks) Name() string { return "google" }

type googleVolumes struct {
	Items []struct {
		VolumeInfo struct {
			Title         string   `json:"title"`
			Subtitle      string   `json:"subtitle"`
			Authors       []string `json:"authors"`
			Publisher     string   `json:"publisher"`
			PublishedDate string   `json:"publishedDate"`
			Description   string   `json:"description"`
			PageCount     int      `json:"pageCount"`
			Language      string   `json:"language"`
			ImageLinks    struct {
				Thumbnail      string `json:"thumbnail"`
				SmallThumbnail string `json:"smallThumbnail"`
			} `json:"imageLinks"`
		} `json:"volumeInfo"`
	} `json:"items"`
}

func (g GoogleBooks) Lookup(ctx context.Context, isbn13 string) (*Metadata, error) {
	if g.APIKey == "" {
		return nil, nil // not configured: silently skipped
	}
	base := g.BaseURL
	if base == "" {
		base = "https://www.googleapis.com/books/v1/volumes"
	}
	params := url.Values{"q": {"isbn:" + isbn13}, "maxResults": {"1"}, "key": {g.APIKey}}
	body, err := get(ctx, g.Client, base+"?"+params.Encode())
	if err != nil {
		// Never leak the key into logs.
		return nil, fmt.Errorf("%s", strings.ReplaceAll(err.Error(), g.APIKey, "***"))
	}
	if body == nil {
		return nil, nil
	}
	var v googleVolumes
	if err := json.Unmarshal(body, &v); err != nil {
		return nil, fmt.Errorf("google: bad JSON: %w", err)
	}
	if len(v.Items) == 0 || v.Items[0].VolumeInfo.Title == "" {
		return nil, nil
	}
	vi := v.Items[0].VolumeInfo
	m := &Metadata{
		Title: cleanText(vi.Title), Subtitle: cleanText(vi.Subtitle), Authors: vi.Authors,
		Publisher: cleanText(vi.Publisher), PublishedDate: normalizeDate(vi.PublishedDate),
		Pages: vi.PageCount, Language: normalizeLang(vi.Language), Description: strings.TrimSpace(vi.Description),
	}
	if c := firstNonEmpty(vi.ImageLinks.Thumbnail, vi.ImageLinks.SmallThumbnail); c != "" {
		// Ask for https and drop the page-curl effect.
		c = strings.Replace(c, "http://", "https://", 1)
		m.CoverURL = strings.Replace(c, "&edge=curl", "", 1)
	}
	return m, nil
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}
