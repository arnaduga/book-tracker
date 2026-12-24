package store

import (
	"database/sql"
	"errors"
)

// ErrBookInUse is returned when deleting a book that still has reads.
var ErrBookInUse = errors.New("book has reads")

// ErrSameBook is returned when merging a book into itself.
var ErrSameBook = errors.New("cannot merge a book into itself")

// SetUserAdmin sets or clears the admin role of a user.
func (s *Store) SetUserAdmin(userID int64, admin bool) error {
	_, err := s.DB.Exec(`UPDATE users SET is_admin = ? WHERE id = ?`, admin, userID)
	return err
}

// AdminUpdateRead changes the dates of any user's read.
func (s *Store) AdminUpdateRead(id int64, startedOn, finishedOn string) error {
	res, err := s.DB.Exec(`UPDATE reads SET started_on = ?, finished_on = ? WHERE id = ?`, startedOn, nullStr(finishedOn), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// AdminDeleteRead removes any user's read.
func (s *Store) AdminDeleteRead(id int64) error {
	res, err := s.DB.Exec(`DELETE FROM reads WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// AdminUser is a user as listed on the administration page.
type AdminUser struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email,omitempty"`
	IsAdmin   bool   `json:"is_admin"`
	Private   bool   `json:"private"`
	Reads     int    `json:"reads"`
	CreatedAt string `json:"created_at"`
}

// AdminUsers lists all users with their number of reads.
func (s *Store) AdminUsers() ([]AdminUser, error) {
	rows, err := s.DB.Query(`
		SELECT u.id, u.name, COALESCE(u.email,''), u.is_admin, NOT u.share_reads, COUNT(r.id), u.created_at
		FROM users u LEFT JOIN reads r ON r.user_id = u.id
		GROUP BY u.id ORDER BY u.name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AdminUser{}
	for rows.Next() {
		var u AdminUser
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.IsAdmin, &u.Private, &u.Reads, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// DeleteUser removes a user with their reads and sessions. Books they added stay in the catalog.
func (s *Store) DeleteUser(id int64) error {
	res, err := s.DB.Exec(`DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// AdminBook is a catalog book with usage figures.
type AdminBook struct {
	Book
	Reads   int    `json:"reads"`
	AddedBy string `json:"added_by,omitempty"`
}

// AdminBooks searches the catalog like SearchBooks and adds the number of reads and who added each book.
func (s *Store) AdminBooks(q string, limit int) ([]AdminBook, error) {
	books, err := s.SearchBooks(q, limit)
	if err != nil {
		return nil, err
	}
	out := make([]AdminBook, 0, len(books))
	for _, b := range books {
		ab := AdminBook{Book: b}
		var by sql.NullString
		err := s.DB.QueryRow(`
			SELECT (SELECT COUNT(*) FROM reads WHERE book_id = b.id), u.name
			FROM books b LEFT JOIN users u ON u.id = b.created_by WHERE b.id = ?`, b.ID).Scan(&ab.Reads, &by)
		if err != nil {
			return nil, err
		}
		ab.AddedBy = by.String
		out = append(out, ab)
	}
	return out, nil
}

// DeleteBook removes a book that nobody has read. Its cover file is returned so the caller can clean up.
func (s *Store) DeleteBook(id int64) (coverFile string, err error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var reads int
	var cover sql.NullString
	err = tx.QueryRow(`SELECT (SELECT COUNT(*) FROM reads WHERE book_id = b.id), b.cover_file FROM books b WHERE b.id = ?`, id).Scan(&reads, &cover)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if reads > 0 {
		return "", ErrBookInUse
	}
	if _, err := tx.Exec(`DELETE FROM books WHERE id = ?`, id); err != nil {
		return "", err
	}
	return cover.String, tx.Commit()
}

// MergeBooks moves every read of book src onto book dst, then deletes src (a duplicate entry).
// It returns src's cover file when it is no longer used by dst, so the caller can clean up.
func (s *Store) MergeBooks(src, dst int64) (coverFile string, err error) {
	if src == dst {
		return "", ErrSameBook
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM books WHERE id IN (?, ?)`, src, dst).Scan(&n); err != nil {
		return "", err
	}
	if n != 2 {
		return "", ErrNotFound
	}
	var cover, dstCover sql.NullString
	if err := tx.QueryRow(`SELECT cover_file FROM books WHERE id = ?`, src).Scan(&cover); err != nil {
		return "", err
	}
	if err := tx.QueryRow(`SELECT cover_file FROM books WHERE id = ?`, dst).Scan(&dstCover); err != nil {
		return "", err
	}
	// The kept book adopts the duplicate's cover when it has none of its own.
	if dstCover.String == "" && cover.String != "" {
		if _, err := tx.Exec(`UPDATE books SET cover_file = ? WHERE id = ?`, cover.String, dst); err != nil {
			return "", err
		}
		cover.String = ""
	}
	if _, err := tx.Exec(`UPDATE reads SET book_id = ? WHERE book_id = ?`, dst, src); err != nil {
		return "", err
	}
	if _, err := tx.Exec(`DELETE FROM books WHERE id = ?`, src); err != nil {
		return "", err
	}
	return cover.String, tx.Commit()
}

// CoverInUse reports whether any book still references the cover file.
func (s *Store) CoverInUse(file string) (bool, error) {
	var n int
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM books WHERE cover_file = ?`, file).Scan(&n)
	return n > 0, err
}
