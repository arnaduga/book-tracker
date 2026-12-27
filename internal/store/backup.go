package store

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Backup writes a consistent copy of the database to w: a standalone SQLite file, taken while the
// application keeps running (VACUUM INTO). Live sign-in data (sessions, pending logins) is removed from the
// copy, so a backup file that is stored elsewhere holds nothing that could be used to sign in; restoring it
// simply signs everyone out.
//
// The copy is made next to the database (the data volume is the one writable place in the container).
func (s *Store) Backup(ctx context.Context, w io.Writer) error {
	base := os.TempDir()
	if s.path != "" {
		base = filepath.Dir(s.path)
	}
	dir, err := os.MkdirTemp(base, "backup-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "copy.db")

	if _, err := s.DB.ExecContext(ctx, `VACUUM INTO ?`, file); err != nil {
		return fmt.Errorf("vacuum into: %w", err)
	}
	if err := stripSignIns(ctx, file); err != nil {
		return err
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(w, f)
	return err
}

// stripSignIns empties the sign-in tables of a database file and leaves it a single self-contained file.
func stripSignIns(ctx context.Context, file string) error {
	db, err := sql.Open("sqlite", "file:"+file)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, q := range []string{`DELETE FROM sessions`, `DELETE FROM login_states`, `PRAGMA journal_mode = DELETE`} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("%s: %w", q, err)
		}
	}
	return nil
}
