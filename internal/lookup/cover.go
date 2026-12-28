package lookup

import (
	"net/url"
	"strings"
)

// CoverCandidates lists the places to look for a cover image, best first. The first one that gives a real
// image wins (the server downloads them in parallel and keeps the best answer):
//
//  1. the BnF catalogue image (from the record's ark): good quality for French editions
//  2. Epagine (Hachette Livre distribution): large images for many French publishers
//  3. Open Library, by ISBN
//  4. the cover announced by a metadata source (Google Books thumbnail, Open Library data)
//  5. Google Books, by ISBN, without an API key
//  6. the historical Amazon image server, by ISBN-10 (unofficial: the last resort)
//
// Every URL is checked against the cover host allowlist when it is downloaded.
func CoverCandidates(m Metadata) []string {
	var out []string
	seen := map[string]bool{}
	add := func(u string) {
		if u != "" && !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	for _, u := range m.CoverURLs {
		add(u)
	}
	isbn := m.ISBN13
	if len(isbn) == 13 {
		add("https://images.epagine.fr/" + isbn[10:] + "/" + isbn + "_1_75.jpg")
		add("https://covers.openlibrary.org/b/isbn/" + isbn + "-L.jpg?default=false")
	}
	add(m.CoverURL)
	if len(isbn) == 13 {
		add("https://books.google.com/books/content?" + url.Values{"vid": {"ISBN" + isbn}, "printsec": {"frontcover"}, "img": {"1"}, "zoom": {"1"}}.Encode())
		if isbn10 := toISBN10(isbn); isbn10 != "" {
			add("https://images-na.ssl-images-amazon.com/images/P/" + isbn10 + ".01.LZZZZZZZ.jpg")
		}
	}
	return out
}

// toISBN10 converts a 978-prefixed ISBN-13 to its ISBN-10 ("" for 979 and for malformed input).
func toISBN10(isbn13 string) string {
	if len(isbn13) != 13 || !strings.HasPrefix(isbn13, "978") {
		return ""
	}
	body := isbn13[3:12]
	sum := 0
	for i := 0; i < 9; i++ {
		if body[i] < '0' || body[i] > '9' {
			return ""
		}
		sum += int(body[i]-'0') * (10 - i)
	}
	check := (11 - sum%11) % 11
	if check == 10 {
		return body + "X"
	}
	return body + string(rune('0'+check))
}
