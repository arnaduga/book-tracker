package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// Book is a catalog entry, shared by all users.
type Book struct {
	ID            int64    `json:"id"`
	ISBN13        string   `json:"isbn13,omitempty"`
	Title         string   `json:"title"`
	Subtitle      string   `json:"subtitle,omitempty"`
	Authors       []string `json:"authors"`
	Series        string   `json:"series,omitempty"`
	SeriesNumber  *float64 `json:"series_number,omitempty"`
	Publisher     string   `json:"publisher,omitempty"`
	PublishedDate string   `json:"published_date,omitempty"`
	Pages         *int     `json:"pages,omitempty"`
	Language      string   `json:"language,omitempty"`
	Description   string   `json:"description,omitempty"`
	CoverFile     string   `json:"cover_file,omitempty"`
	Source        string   `json:"source,omitempty"`
	UpdatedAt     string   `json:"updated_at,omitempty"`
}

// ErrNotFound is returned when a row does not exist (or is not visible to the caller).
var ErrNotFound = errors.New("not found")

// ErrDuplicateISBN is returned when another book already has this ISBN.
var ErrDuplicateISBN = errors.New("a book with this ISBN already exists")

const bookCols = `b.id, COALESCE(b.isbn13,''), b.title, COALESCE(b.subtitle,''), COALESCE(b.series,''), b.series_number,
	COALESCE(b.publisher,''), COALESCE(b.published_date,''), b.pages, COALESCE(b.language,''),
	COALESCE(b.description,''), COALESCE(b.cover_file,''), COALESCE(b.source,''), b.updated_at`

type scanner interface{ Scan(dest ...any) error }

func scanBook(r scanner) (Book, error) {
	var b Book
	var sn sql.NullFloat64
	var pg sql.NullInt64
	err := r.Scan(&b.ID, &b.ISBN13, &b.Title, &b.Subtitle, &b.Series, &sn, &b.Publisher, &b.PublishedDate,
		&pg, &b.Language, &b.Description, &b.CoverFile, &b.Source, &b.UpdatedAt)
	if sn.Valid {
		b.SeriesNumber = &sn.Float64
	}
	if pg.Valid {
		p := int(pg.Int64)
		b.Pages = &p
	}
	b.Authors = []string{}
	return b, err
}

// fillAuthors loads the ordered author names of the given books.
func (s *Store) fillAuthors(books []Book) error {
	if len(books) == 0 {
		return nil
	}
	idx := make(map[int64]int, len(books))
	args := make([]any, 0, len(books))
	marks := make([]string, 0, len(books))
	for i, b := range books {
		idx[b.ID] = i
		args = append(args, b.ID)
		marks = append(marks, "?")
	}
	rows, err := s.DB.Query(`
		SELECT ba.book_id, a.name FROM book_authors ba JOIN authors a ON a.id = ba.author_id
		WHERE ba.book_id IN (`+strings.Join(marks, ",")+`) ORDER BY ba.book_id, ba.position`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return err
		}
		i := idx[id]
		books[i].Authors = append(books[i].Authors, name)
	}
	return rows.Err()
}

// GetBook returns one book with its authors.
func (s *Store) GetBook(id int64) (Book, error) {
	b, err := scanBook(s.DB.QueryRow(`SELECT `+bookCols+` FROM books b WHERE b.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Book{}, ErrNotFound
	}
	if err != nil {
		return Book{}, err
	}
	list := []Book{b}
	if err := s.fillAuthors(list); err != nil {
		return Book{}, err
	}
	return list[0], nil
}

// BookByISBN returns the catalog entry for an ISBN-13, or ErrNotFound.
func (s *Store) BookByISBN(isbn string) (Book, error) {
	var id int64
	err := s.DB.QueryRow(`SELECT id FROM books WHERE isbn13 = ?`, isbn).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return Book{}, ErrNotFound
	}
	if err != nil {
		return Book{}, err
	}
	return s.GetBook(id)
}

// SearchBooks finds catalog books whose title, series, author or ISBN contains q.
// An empty q returns the most recently added books.
func (s *Store) SearchBooks(q string, limit int) ([]Book, error) {
	q = strings.TrimSpace(q)
	var rows *sql.Rows
	var err error
	if q == "" {
		rows, err = s.DB.Query(`SELECT `+bookCols+` FROM books b ORDER BY b.id DESC LIMIT ?`, limit)
	} else {
		like := "%" + escapeLike(q) + "%"
		rows, err = s.DB.Query(`SELECT `+bookCols+` FROM books b
			WHERE b.title LIKE ?1 ESCAPE '\' OR b.series LIKE ?1 ESCAPE '\' OR b.isbn13 LIKE ?1 ESCAPE '\'
			   OR EXISTS (SELECT 1 FROM book_authors ba JOIN authors a ON a.id = ba.author_id
			              WHERE ba.book_id = b.id AND a.name LIKE ?1 ESCAPE '\')
			ORDER BY b.title COLLATE NOCASE LIMIT ?2`, like, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Book{}
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, s.fillAuthors(out)
}

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

func nullStr(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return strings.TrimSpace(s)
}

// CreateBook inserts a book and its authors. b.ID is ignored.
func (s *Store) CreateBook(b Book, userID int64) (Book, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return Book{}, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT INTO books (isbn13, title, subtitle, series, series_number, publisher, published_date,
			pages, language, description, cover_file, source, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		nullStr(b.ISBN13), strings.TrimSpace(b.Title), nullStr(b.Subtitle), nullStr(b.Series), b.SeriesNumber,
		nullStr(b.Publisher), nullStr(b.PublishedDate), b.Pages, nullStr(b.Language), nullStr(b.Description),
		nullStr(b.CoverFile), nullStr(b.Source), userID)
	if err != nil {
		return Book{}, mapBookErr(err)
	}
	id, _ := res.LastInsertId()
	if err := setAuthors(tx, id, b.Authors); err != nil {
		return Book{}, err
	}
	if err := tx.Commit(); err != nil {
		return Book{}, err
	}
	return s.GetBook(id)
}

// UpdateBook replaces the editable fields of a book (any user may edit the shared catalog).
func (s *Store) UpdateBook(id int64, b Book) (Book, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return Book{}, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE books SET isbn13 = ?, title = ?, subtitle = ?, series = ?, series_number = ?,
			publisher = ?, published_date = ?, pages = ?, language = ?, description = ?,
			cover_file = COALESCE(?, cover_file), updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?`,
		nullStr(b.ISBN13), strings.TrimSpace(b.Title), nullStr(b.Subtitle), nullStr(b.Series), b.SeriesNumber,
		nullStr(b.Publisher), nullStr(b.PublishedDate), b.Pages, nullStr(b.Language), nullStr(b.Description),
		nullStr(b.CoverFile), id)
	if err != nil {
		return Book{}, mapBookErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Book{}, ErrNotFound
	}
	if _, err := tx.Exec(`DELETE FROM book_authors WHERE book_id = ?`, id); err != nil {
		return Book{}, err
	}
	if err := setAuthors(tx, id, b.Authors); err != nil {
		return Book{}, err
	}
	if err := tx.Commit(); err != nil {
		return Book{}, err
	}
	return s.GetBook(id)
}

func mapBookErr(err error) error {
	if strings.Contains(err.Error(), "UNIQUE constraint failed: books.isbn13") {
		return ErrDuplicateISBN
	}
	return err
}

func setAuthors(tx *sql.Tx, bookID int64, names []string) error {
	seen := map[string]bool{}
	pos := 0
	for _, n := range names {
		n = strings.TrimSpace(n)
		key := strings.ToLower(n)
		if n == "" || seen[key] {
			continue
		}
		seen[key] = true
		if _, err := tx.Exec(`INSERT OR IGNORE INTO authors (name) VALUES (?)`, n); err != nil {
			return err
		}
		var aid int64
		if err := tx.QueryRow(`SELECT id FROM authors WHERE name = ?`, n).Scan(&aid); err != nil {
			return fmt.Errorf("author %q: %w", n, err)
		}
		if _, err := tx.Exec(`INSERT INTO book_authors (book_id, author_id, position) VALUES (?, ?, ?)`, bookID, aid, pos); err != nil {
			return err
		}
		pos++
	}
	return nil
}

// SetCover sets (or, with "", removes) the cover file of a book.
func (s *Store) SetCover(id int64, file string) error {
	res, err := s.DB.Exec(`UPDATE books SET cover_file = NULLIF(?, ''), updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now') WHERE id = ?`, file, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
