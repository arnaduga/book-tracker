package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

func TestMigrateAndConstraints(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	u, err := s.UpsertUser("sub1", "Alice", "")
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.DB.Exec(`INSERT INTO books (title) VALUES ('Dune')`)
	if err != nil {
		t.Fatal(err)
	}
	bookID, _ := res.LastInsertId()

	if _, err := s.DB.Exec(`INSERT INTO reads (user_id, book_id, started_on, finished_on) VALUES (?, ?, '2026-01-10', '2026-01-20')`, u.ID, bookID); err != nil {
		t.Fatalf("valid read rejected: %v", err)
	}
	if _, err := s.DB.Exec(`INSERT INTO reads (user_id, book_id, started_on, finished_on) VALUES (?, ?, '2026-01-10', '2026-01-05')`, u.ID, bookID); err == nil {
		t.Fatal("finish before start must be rejected")
	}
	if _, err := s.DB.Exec(`INSERT INTO reads (user_id, book_id, started_on) VALUES (?, ?, 'yesterday')`, u.ID, bookID); err == nil {
		t.Fatal("non-ISO date must be rejected")
	}
	if _, err := s.DB.Exec(`DELETE FROM books WHERE id = ?`, bookID); err == nil {
		t.Fatal("deleting a book that has reads must be rejected")
	}
}

func TestUpsertUserIsIdempotent(t *testing.T) {
	s, _ := Open(":memory:")
	defer s.Close()
	a, _ := s.UpsertUser("sub1", "Alice", "")
	b, err := s.UpsertUser("sub1", "Alice B", "a@example.org")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID || b.Name != "Alice B" {
		t.Fatalf("unexpected: %+v %+v", a, b)
	}
}

func TestRestoreIsAllOrNothing(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(filepath.Join(dir, "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	u, err := st.UpsertUser("sub-1", "Ann", "ann@example.org")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateBook(Book{Title: "Keep me"}, u.ID); err != nil {
		t.Fatal(err)
	}

	// A healthy database whose reads refer to a book that is not there.
	snap, cleanup, err := st.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	raw, _ := sql.Open("sqlite", "file:"+snap)
	for _, q := range []string{`PRAGMA foreign_keys = OFF`, `INSERT INTO reads (user_id, book_id, started_on, finished_on) VALUES (1, 999, '2026-01-01', '2026-01-02')`} {
		if _, err := raw.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	raw.Close()

	if _, err := st.Restore(context.Background(), snap); !errors.Is(err, ErrBadBackup) {
		t.Fatalf("Restore = %v, want ErrBadBackup", err)
	}
	var n int
	st.DB.QueryRow(`SELECT COUNT(*) FROM books WHERE title='Keep me'`).Scan(&n)
	if n != 1 {
		t.Fatal("the live database was changed by a failed restore")
	}
}

func TestRestoreAcceptsABackupFromAnOlderSchema(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(filepath.Join(dir, "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.UpsertUser("sub-1", "Ann", "ann@example.org"); err != nil {
		t.Fatal(err)
	}
	snap, cleanup, err := st.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	raw, _ := sql.Open("sqlite", "file:"+snap)
	// An earlier version had no such column.
	if _, err := raw.Exec(`ALTER TABLE users DROP COLUMN share_reads`); err != nil {
		t.Fatal(err)
	}
	raw.Close()
	res, err := st.Restore(context.Background(), snap)
	if err != nil || res.Users != 1 {
		t.Fatalf("Restore = %+v, %v", res, err)
	}
	var share int
	st.DB.QueryRow(`SELECT share_reads FROM users`).Scan(&share)
	if share != 1 {
		t.Errorf("share_reads = %d, want its default (1)", share)
	}
}
