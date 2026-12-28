package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// DataDir is the directory that holds the database file (the one writable place of the container). For an
// in-memory database it is the system temporary directory.
func (s *Store) DataDir() string {
	if s.path != "" {
		return filepath.Dir(s.path)
	}
	return os.TempDir()
}

// Snapshot writes a consistent copy of the database into a new file and returns its path, together with a function
// that deletes it. The copy is taken while the application keeps running (VACUUM INTO) and is a single standalone
// SQLite file. It holds everything (users, books, authors, reads, settings) except live sign-in data (sessions,
// pending logins), so that a backup stored elsewhere holds nothing that could be used to sign in.
func (s *Store) Snapshot(ctx context.Context) (string, func(), error) {
	dir, err := os.MkdirTemp(s.DataDir(), "backup-*")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { os.RemoveAll(dir) }
	file := filepath.Join(dir, "copy.db")
	if _, err := s.DB.ExecContext(ctx, `VACUUM INTO ?`, file); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("vacuum into: %w", err)
	}
	if err := stripSignIns(ctx, file); err != nil {
		cleanup()
		return "", nil, err
	}
	return file, cleanup, nil
}

// Backup writes a Snapshot to w.
func (s *Store) Backup(ctx context.Context, w io.Writer) error {
	file, cleanup, err := s.Snapshot(ctx)
	if err != nil {
		return err
	}
	defer cleanup()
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

// CoverFilesIn lists the cover files that the books of a database file refer to.
func CoverFilesIn(ctx context.Context, file string) ([]string, error) {
	db, err := openReadOnly(file)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, `SELECT DISTINCT cover_file FROM books WHERE cover_file IS NOT NULL AND cover_file != ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func openReadOnly(file string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+file+"?mode=ro")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

// ErrBadBackup means the file is not a usable Book tracker database.
var ErrBadBackup = errors.New("not a valid Book tracker backup")

// ErrBackupTooNew means the backup comes from a newer version of the application than this one.
var ErrBackupTooNew = errors.New("backup made by a newer version")

// RestoreResult counts what a restore put in place.
type RestoreResult struct {
	Users int `json:"users"`
	Books int `json:"books"`
	Reads int `json:"reads"`
}

// Restore replaces the content of the live database with the content of a backup file (made by Backup or Snapshot,
// possibly by an older version: columns it lacks take their default). It is all or nothing: the data is copied in one
// transaction, so any failure leaves the live database as it was. Everyone is signed out afterwards: the sessions
// belong to user rows that no longer exist (or now mean someone else).
//
// Before anything is changed, a copy of the current database is kept in <data dir>/pre-restore (the newest three are
// retained), so that a restore made by mistake can itself be undone.
func (s *Store) Restore(ctx context.Context, file string) (RestoreResult, error) {
	var res RestoreResult
	if err := s.checkBackup(ctx, file); err != nil {
		return res, err
	}
	if err := s.keepPreRestoreCopy(ctx); err != nil {
		return res, fmt.Errorf("keep a copy of the current database: %w", err)
	}

	conn, err := s.DB.Conn(ctx)
	if err != nil {
		return res, err
	}
	defer conn.Close()
	// ATTACH is not allowed inside a transaction.
	if _, err := conn.ExecContext(ctx, `ATTACH DATABASE ? AS bk`, file); err != nil {
		return res, fmt.Errorf("attach: %w", err)
	}
	defer conn.ExecContext(context.WithoutCancel(ctx), `DETACH DATABASE bk`)

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	// Rows reference each other in any order while the tables are rewritten: check the keys at commit time.
	if _, err := tx.ExecContext(ctx, `PRAGMA defer_foreign_keys = ON`); err != nil {
		return res, err
	}
	tables, err := tablesOf(ctx, tx, "main")
	if err != nil {
		return res, err
	}
	backupTables, err := tablesOf(ctx, tx, "bk")
	if err != nil {
		return res, err
	}
	inBackup := map[string]bool{}
	for _, t := range backupTables {
		inBackup[t] = true
	}
	// Empty everything first: deleting users cascades to their reads and sessions, which would otherwise erase
	// rows that were just restored.
	for _, t := range tables {
		if _, err := tx.ExecContext(ctx, `DELETE FROM main.`+quote(t)); err != nil {
			return res, fmt.Errorf("clear %s: %w", t, err)
		}
	}
	for _, t := range tables {
		if t == "sessions" || t == "login_states" || !inBackup[t] {
			continue // sign-in data is never restored
		}
		cols, err := commonColumns(ctx, tx, t)
		if err != nil {
			return res, err
		}
		list := strings.Join(cols, ", ")
		if _, err := tx.ExecContext(ctx, `INSERT INTO main.`+quote(t)+` (`+list+`) SELECT `+list+` FROM bk.`+quote(t)); err != nil {
			return res, fmt.Errorf("restore %s: %w", t, err)
		}
	}
	rows, err := tx.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		return res, err
	}
	broken := rows.Next()
	rows.Close()
	if broken {
		return res, fmt.Errorf("%w: rows refer to rows that are missing", ErrBadBackup)
	}
	for table, dst := range map[string]*int{"users": &res.Users, "books": &res.Books, "reads": &res.Reads} {
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM main.`+table).Scan(dst); err != nil {
			return res, err
		}
	}
	return res, tx.Commit()
}

// checkBackup makes sure the file is a healthy SQLite database made by Book tracker, not newer than this version.
func (s *Store) checkBackup(ctx context.Context, file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	head := make([]byte, 16)
	_, err = io.ReadFull(f, head)
	f.Close()
	if err != nil || string(head) != "SQLite format 3\x00" {
		return ErrBadBackup
	}
	db, err := openReadOnly(file)
	if err != nil {
		return ErrBadBackup
	}
	defer db.Close()
	var check string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&check); err != nil || check != "ok" {
		return fmt.Errorf("%w: the file is damaged", ErrBadBackup)
	}
	for _, t := range []string{"users", "books", "reads", "authors", "book_authors", "schema_migrations"} {
		var n int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, t).Scan(&n); err != nil || n == 0 {
			return fmt.Errorf("%w: table %s is missing", ErrBadBackup, t)
		}
	}
	var theirs, ours sql.NullInt64
	if err := db.QueryRowContext(ctx, `SELECT MAX(version) FROM schema_migrations`).Scan(&theirs); err != nil || !theirs.Valid {
		return ErrBadBackup
	}
	if err := s.DB.QueryRowContext(ctx, `SELECT MAX(version) FROM schema_migrations`).Scan(&ours); err != nil {
		return err
	}
	if theirs.Int64 > ours.Int64 {
		return ErrBackupTooNew
	}
	return nil
}

// keepPreRestoreCopy saves the current database before a restore replaces it, and prunes the older copies.
func (s *Store) keepPreRestoreCopy(ctx context.Context) error {
	if s.path == "" {
		return nil // in-memory database (tests)
	}
	snap, cleanup, err := s.Snapshot(ctx)
	if err != nil {
		return err
	}
	defer cleanup()
	dir := filepath.Join(s.DataDir(), "pre-restore")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	dst := filepath.Join(dir, "pre-restore-"+time.Now().UTC().Format("20060102-150405")+".db")
	if err := os.Rename(snap, dst); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(dir, "pre-restore-*.db"))
	sort.Strings(old) // the names sort by date
	for i := 0; i < len(old)-3; i++ {
		os.Remove(old[i])
	}
	return nil
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func tablesOf(ctx context.Context, q queryer, schema string) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT name FROM `+schema+`.sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' AND name != 'schema_migrations' ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// commonColumns lists the columns that a table has both in the live database and in the backup.
func commonColumns(ctx context.Context, q queryer, table string) ([]string, error) {
	cols := func(schema string) (map[string]bool, []string, error) {
		rows, err := q.QueryContext(ctx, `SELECT name FROM pragma_table_info(?, ?)`, table, schema)
		if err != nil {
			return nil, nil, err
		}
		defer rows.Close()
		set := map[string]bool{}
		var order []string
		for rows.Next() {
			var n string
			if err := rows.Scan(&n); err != nil {
				return nil, nil, err
			}
			set[n] = true
			order = append(order, n)
		}
		return set, order, rows.Err()
	}
	theirs, _, err := cols("bk")
	if err != nil {
		return nil, err
	}
	_, ours, err := cols("main")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, c := range ours {
		if theirs[c] {
			out = append(out, quote(c))
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: table %s has no known column", ErrBadBackup, table)
	}
	return out, nil
}

func quote(id string) string { return `"` + strings.ReplaceAll(id, `"`, `""`) + `"` }
