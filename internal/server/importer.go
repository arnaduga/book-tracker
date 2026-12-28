package server

import (
	"context"
	"errors"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/arnaud/book-tracker/internal/lookup"
	"github.com/arnaud/book-tracker/internal/store"
)

// The import of reads (a CSV file read by the browser) works one row at a time: the browser sends each row here, gets
// back which book it is, with its cover, shows it to the user for review, and only then creates books and reads with
// the ordinary API. Nothing is written here.

// importRow is one line of the CSV file.
type importRow struct {
	Title         string   `json:"title"`
	Authors       []string `json:"authors"`
	ISBN13        string   `json:"isbn13"`
	Publisher     string   `json:"publisher"`
	PublishedDate string   `json:"published_date"`
	Series        string   `json:"series"`
	SeriesNumber  *float64 `json:"series_number"`
	Language      string   `json:"language"`
}

type importCandidate struct {
	lookup.Metadata
	Score float64 `json:"score"`
}

// importResult says which book a row is:
//   - existing: already in the catalog ("existing");
//   - found: an edition was identified online ("draft" holds the book to create, "cover_file" its cover);
//   - candidates: several editions are possible and none is certain ("draft" is the CSV data alone; the user chooses);
//   - manual: nothing was found, the book is created from the CSV data.
type importResult struct {
	Status     string            `json:"status"`
	Existing   *store.Book       `json:"existing,omitempty"`
	Draft      *store.Book       `json:"draft,omitempty"`
	Candidates []importCandidate `json:"candidates"`
}

func (s *Server) handleImportResolve(w http.ResponseWriter, r *http.Request, _ store.User) {
	var row importRow
	if err := decode(w, r, &row); err != nil {
		fail(w, err)
		return
	}
	row.Title = strings.TrimSpace(row.Title)
	if row.Title == "" && strings.TrimSpace(row.ISBN13) == "" {
		fail(w, badRequest("title_required", "The title is required."))
		return
	}
	if len(row.Title) > 300 || len(row.Authors) > 20 {
		fail(w, badRequest("text_too_long", "The title or description is too long."))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	res, err := s.resolveRow(ctx, row)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) resolveRow(ctx context.Context, row importRow) (importResult, error) {
	res := importResult{Candidates: []importCandidate{}}
	if strings.TrimSpace(row.ISBN13) != "" {
		isbn := normalizeISBN(row.ISBN13)
		if isbn == "" {
			return res, badRequest("isbn_invalid", "This ISBN is not valid. Check the digits and try again.")
		}
		return s.resolveISBN(ctx, row, isbn, nil)
	}

	if b, ok, err := s.catalogMatch(row); err != nil {
		return res, err
	} else if ok {
		res.Status, res.Existing = "existing", &b
		return res, nil
	}

	cands := s.searchCandidates(ctx, row)
	if len(cands) == 0 {
		res.Status, res.Draft = "manual", draftFrom(row, nil, "")
		return res, nil
	}
	if best := cands[0]; confident(cands) {
		return s.resolveISBN(ctx, row, best.ISBN13, cands)
	}
	// Nothing resembles the row: the candidates are kept, in case, but the book is created from the CSV.
	res.Status, res.Draft, res.Candidates = "candidates", draftFrom(row, nil, ""), cands
	if cands[0].Score < 0.3 {
		res.Status = "manual"
	}
	return res, nil
}

// resolveISBN identifies an edition by its ISBN: the catalog first, then the online sources and their covers.
func (s *Server) resolveISBN(ctx context.Context, row importRow, isbn string, cands []importCandidate) (importResult, error) {
	res := importResult{Candidates: []importCandidate{}}
	if cands != nil {
		res.Candidates = cands
	}
	if b, err := s.store.BookByISBN(isbn); err == nil {
		res.Status, res.Existing = "existing", &b
		return res, nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return res, err
	}
	m, err := lookup.Find(ctx, s.providers, isbn)
	if err != nil { // unknown to the sources: keep the ISBN, the cover sources can still know it
		m = lookup.Metadata{ISBN13: isbn}
		res.Status = "manual"
	} else {
		res.Status = "found"
	}
	cover := ""
	if s.covers != nil {
		if name, _, err := s.covers.Find(ctx, lookup.CoverCandidates(m)); err == nil {
			cover = name
		}
	}
	res.Draft = draftFrom(row, &m, cover)
	return res, nil
}

// draftFrom builds the book to create. What the sources say wins; the CSV fills what they do not know.
func draftFrom(row importRow, m *lookup.Metadata, cover string) *store.Book {
	b := store.Book{Title: row.Title, Authors: row.Authors, Series: row.Series, SeriesNumber: row.SeriesNumber,
		Publisher: row.Publisher, PublishedDate: row.PublishedDate, Language: cleanLang(row.Language), CoverFile: cover, Source: "import"}
	if m != nil {
		b.ISBN13, b.Source = m.ISBN13, "import"
		pick := func(dst *string, v string) {
			if v != "" {
				*dst = v
			}
		}
		pick(&b.Title, m.Title)
		pick(&b.Subtitle, m.Subtitle)
		pick(&b.Publisher, m.Publisher)
		pick(&b.PublishedDate, m.PublishedDate)
		pick(&b.Description, m.Description)
		pick(&b.Language, m.Language)
		if len(m.Authors) > 0 {
			b.Authors = m.Authors
		}
		if m.Series != "" {
			b.Series, b.SeriesNumber = m.Series, m.SeriesNumber
		}
		if m.Pages > 0 {
			p := m.Pages
			b.Pages = &p
		}
	}
	if b.Title == "" {
		b.Title = row.Title
	}
	if b.Authors == nil {
		b.Authors = []string{}
	}
	if len(b.PublishedDate) > 10 || !partRe.MatchString(b.PublishedDate) {
		b.PublishedDate = ""
	}
	if b.Series == "" {
		b.SeriesNumber = nil
	}
	return &b
}

// catalogMatch finds the catalog book that a row without ISBN designates: same title (or same series and number) and,
// when both sides know them, a common author.
func (s *Server) catalogMatch(row importRow) (store.Book, bool, error) {
	queries := []string{row.Title}
	if row.Series != "" {
		queries = append(queries, row.Series)
	}
	seen := map[int64]bool{}
	for _, q := range queries {
		if strings.TrimSpace(q) == "" {
			continue
		}
		books, err := s.store.SearchBooks(q, 40)
		if err != nil {
			return store.Book{}, false, err
		}
		for _, b := range books {
			if seen[b.ID] {
				continue
			}
			seen[b.ID] = true
			sameTitle := normText(b.Title) == normText(row.Title)
			sameVolume := row.Series != "" && b.Series != "" && normText(b.Series) == normText(row.Series) &&
				row.SeriesNumber != nil && b.SeriesNumber != nil && *row.SeriesNumber == *b.SeriesNumber
			if !(sameTitle || sameVolume) {
				continue
			}
			if len(row.Authors) > 0 && len(b.Authors) > 0 && authorScore(row.Authors, b.Authors) == 0 {
				continue
			}
			return b, true, nil
		}
	}
	return store.Book{}, false, nil
}

// searchCandidates asks the online sources for editions of the row's book, with a few wordings of the title (the
// sources index "Blackwater. 4, La guerre", not the long title a reading app shows), ranked by resemblance.
func (s *Server) searchCandidates(ctx context.Context, row importRow) []importCandidate {
	var queries []string
	add := func(q string) {
		q = strings.Join(strings.Fields(q), " ")
		for _, x := range queries {
			if x == q {
				return
			}
		}
		if q != "" {
			queries = append(queries, q)
		}
	}
	if row.Series != "" {
		add(row.Series + " " + row.Title)
	}
	add(row.Title)
	if row.Series != "" && row.SeriesNumber != nil {
		add(row.Series + " " + strconv.FormatFloat(*row.SeriesNumber, 'f', -1, 64))
	}

	byISBN := map[string]importCandidate{}
	for i, q := range queries {
		if i >= 3 || ctx.Err() != nil {
			break
		}
		for _, m := range lookup.Search(ctx, s.providers, q) {
			c := importCandidate{Metadata: m, Score: score(row, m)}
			if old, ok := byISBN[m.ISBN13]; !ok || c.Score > old.Score {
				byISBN[m.ISBN13] = c
			}
		}
		if len(byISBN) > 0 && confident(sortedCandidates(byISBN)) {
			break
		}
	}
	out := sortedCandidates(byISBN)
	if len(out) > 8 {
		out = out[:8]
	}
	return out
}

func sortedCandidates(m map[string]importCandidate) []importCandidate {
	out := make([]importCandidate, 0, len(m))
	for _, c := range m {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].ISBN13 < out[j].ISBN13
	})
	return out
}

// confident: the best candidate is a clear match, and not a toss-up with the next one.
func confident(c []importCandidate) bool {
	if len(c) == 0 || c[0].Score < 0.75 {
		return false
	}
	return len(c) == 1 || c[0].Score >= 0.92 || c[0].Score-c[1].Score >= 0.08
}

// score rates how well an edition found online matches a row, from 0 to 1.
func score(row importRow, m lookup.Metadata) float64 {
	rowText := strings.TrimSpace(row.Series + " " + row.Title)
	candText := strings.TrimSpace(m.Series + " " + m.Title + " " + m.Subtitle)
	title := dice(tokens(rowText), tokens(candText))
	// The sources often title a volume "Wyld, T1" or "Wyld, tome 1": the series and its number, no volume title.
	candRest, candNumber := splitVolumeNumber(m.Title)
	if m.SeriesNumber == nil && candNumber != nil {
		m.SeriesNumber = candNumber
		if row.Series != "" && row.SeriesNumber != nil && *row.SeriesNumber == *candNumber && dice(tokens(row.Series), tokens(candRest)) >= 0.8 {
			title = math.Max(title, 0.9)
		}
	}
	if row.SeriesNumber != nil && m.SeriesNumber != nil && *row.SeriesNumber != *m.SeriesNumber {
		title *= 0.3 // another volume of the same series
	}
	author := 0.5 // unknown on either side: neutral
	if len(row.Authors) > 0 && len(m.Authors) > 0 {
		author = authorScore(row.Authors, m.Authors)
	}
	publisher := 0.5
	if rp := tokens(row.Publisher); len(rp) > 0 && m.Publisher != "" {
		publisher = 0
		if dice(rp, tokens(m.Publisher)) >= 0.5 {
			publisher = 1
		}
	}
	year := 0.5
	if ry, cy := yearOf(row.PublishedDate), yearOf(m.PublishedDate); ry > 0 && cy > 0 {
		switch d := math.Abs(float64(ry - cy)); {
		case d == 0:
			year = 1
		case d == 1:
			year = 0.5
		default:
			year = 0
		}
	}
	return 0.5*title + 0.3*author + 0.1*publisher + 0.1*year
}

var volumeRe = regexp.MustCompile(`(?i)^(.*?)[\s,.:-]+(?:t|tome|vol|vol\.|volume)\s*(\d+)\s*$`)

// splitVolumeNumber reads a title such as "Wyld, T1" or "Wyld - Tome 2" as ("Wyld", 1) and ("Wyld", 2).
func splitVolumeNumber(title string) (string, *float64) {
	m := volumeRe.FindStringSubmatch(strings.TrimSpace(title))
	if m == nil {
		return title, nil
	}
	n, err := strconv.ParseFloat(m[2], 64)
	if err != nil {
		return title, nil
	}
	return m[1], &n
}

var yearInRe = regexp.MustCompile(`\d{4}`)

func yearOf(s string) int {
	y, _ := strconv.Atoi(yearInRe.FindString(s))
	return y
}

// authorScore is 1 when an author of the row shares a family name with one of the candidate's, else 0.
func authorScore(a, b []string) float64 {
	last := func(names []string) map[string]bool {
		out := map[string]bool{}
		for _, n := range names {
			if t := tokens(n); len(t) > 0 {
				out[t[len(t)-1]] = true
			}
		}
		return out
	}
	lb := last(b)
	for k := range last(a) {
		if lb[k] {
			return 1
		}
	}
	return 0
}

// dice is the Dice coefficient of two word lists: 2|A∩B| / (|A|+|B|), on sets.
func dice(a, b []string) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	set := map[string]bool{}
	for _, x := range a {
		set[x] = true
	}
	bs := map[string]bool{}
	for _, x := range b {
		bs[x] = true
	}
	common := 0
	for x := range bs {
		if set[x] {
			common++
		}
	}
	return 2 * float64(common) / float64(len(set)+len(bs))
}

var accents = strings.NewReplacer("à", "a", "â", "a", "ä", "a", "á", "a", "ç", "c", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"î", "i", "ï", "i", "í", "i", "ô", "o", "ö", "o", "ó", "o", "ù", "u", "û", "u", "ü", "u", "ú", "u", "ÿ", "y", "œ", "oe", "æ", "ae", "ñ", "n")

// normText lowercases, removes accents and punctuation, and squeezes spaces.
func normText(s string) string { return strings.Join(tokens(s), " ") }

// tokens splits a text into lowercase words without accents or punctuation. Articles and other tiny words are kept:
// they carry no information but are the same on both sides.
func tokens(s string) []string {
	s = accents.Replace(strings.ToLower(s))
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}
