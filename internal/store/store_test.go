package store

import "testing"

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
