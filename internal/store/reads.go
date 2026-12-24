package store

import (
	"database/sql"
	"errors"
)

// Read is one reading of a book by a user. FinishedOn is empty while in progress.
type Read struct {
	ID         int64  `json:"id"`
	UserID     int64  `json:"user_id"`
	BookID     int64  `json:"book_id"`
	StartedOn  string `json:"started_on"`
	FinishedOn string `json:"finished_on,omitempty"`
	Book       *Book  `json:"book,omitempty"`
}

// PublicUser is what other users may see about someone.
type PublicUser struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Finished int    `json:"finished"`
	Reading  int    `json:"reading"`
}

// ListUsers returns the readers who share their reads, plus the viewer, with their number of finished and
// in-progress reads. Users who keep their reads private are not listed at all.
func (s *Store) ListUsers(viewerID int64) ([]PublicUser, error) {
	rows, err := s.DB.Query(`
		SELECT u.id, u.name,
		       COALESCE(SUM(r.finished_on IS NOT NULL), 0), COALESCE(SUM(r.id IS NOT NULL AND r.finished_on IS NULL), 0)
		FROM users u LEFT JOIN reads r ON r.user_id = u.id
		WHERE u.share_reads = 1 OR u.id = ?
		GROUP BY u.id ORDER BY u.name COLLATE NOCASE`, viewerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PublicUser{}
	for rows.Next() {
		var u PublicUser
		if err := rows.Scan(&u.ID, &u.Name, &u.Finished, &u.Reading); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// ReadsShared reports whether a user shares their reads. ErrNotFound if the user does not exist.
func (s *Store) ReadsShared(id int64) (bool, error) {
	var share bool
	err := s.DB.QueryRow(`SELECT share_reads FROM users WHERE id = ?`, id).Scan(&share)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrNotFound
	}
	return share, err
}

// ListReads returns a user's reads with their book, in progress first then most recently finished first.
func (s *Store) ListReads(userID int64) ([]Read, error) {
	rows, err := s.DB.Query(`
		SELECT r.id, r.user_id, r.book_id, r.started_on, COALESCE(r.finished_on, ''), `+bookCols+`
		FROM reads r JOIN books b ON b.id = r.book_id
		WHERE r.user_id = ?
		ORDER BY (r.finished_on IS NULL) DESC, r.finished_on DESC, r.started_on DESC, r.id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Read{}
	books := []Book{}
	for rows.Next() {
		var r Read
		var b Book
		var sn sql.NullFloat64
		var pg sql.NullInt64
		if err := rows.Scan(&r.ID, &r.UserID, &r.BookID, &r.StartedOn, &r.FinishedOn,
			&b.ID, &b.ISBN13, &b.Title, &b.Subtitle, &b.Series, &sn, &b.Publisher, &b.PublishedDate,
			&pg, &b.Language, &b.Description, &b.CoverFile, &b.Source, &b.UpdatedAt); err != nil {
			return nil, err
		}
		if sn.Valid {
			b.SeriesNumber = &sn.Float64
		}
		if pg.Valid {
			p := int(pg.Int64)
			b.Pages = &p
		}
		b.Authors = []string{}
		out = append(out, r)
		books = append(books, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.fillAuthors(books); err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Book = &books[i]
	}
	return out, nil
}

// CreateRead records that a user started (and maybe finished) a book.
func (s *Store) CreateRead(userID, bookID int64, startedOn, finishedOn string) (int64, error) {
	if _, err := s.GetBook(bookID); err != nil {
		return 0, err
	}
	res, err := s.DB.Exec(`INSERT INTO reads (user_id, book_id, started_on, finished_on) VALUES (?, ?, ?, ?)`,
		userID, bookID, startedOn, nullStr(finishedOn))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UpdateRead changes the dates of a read; only its owner may do so.
func (s *Store) UpdateRead(id, userID int64, startedOn, finishedOn string) error {
	res, err := s.DB.Exec(`UPDATE reads SET started_on = ?, finished_on = ? WHERE id = ? AND user_id = ?`,
		startedOn, nullStr(finishedOn), id, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteRead removes a read; only its owner may do so.
func (s *Store) DeleteRead(id, userID int64) error {
	res, err := s.DB.Exec(`DELETE FROM reads WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
