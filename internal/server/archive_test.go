package server

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/arnaud/book-tracker/internal/lookup"
	"github.com/arnaud/book-tracker/internal/store"
)

// newInstance is a complete application on disk: its own database file and covers directory.
type instance struct {
	h     http.Handler
	st    *store.Store
	dir   string
	cover *CoverStore
}

func newInstance(t *testing.T) instance {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "book-tracker.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	cs := &CoverStore{Dir: filepath.Join(dir, "covers"), Client: &fakeCoverClient{}, Allow: coverHostAllowed}
	if err := os.MkdirAll(cs.Dir, 0o750); err != nil {
		t.Fatal(err)
	}
	h := New(st, Config{DevLogin: true, Providers: []lookup.Provider{}, Covers: cs}, fstest.MapFS{"index.html": {Data: []byte("hi")}})
	return instance{h: h, st: st, dir: dir, cover: cs}
}

func (in instance) do(c *http.Cookie, method, path string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if c != nil {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	in.h.ServeHTTP(rec, req)
	return rec
}

// populate gives the instance two users, a book with a cover, and a read by each.
func populate(t *testing.T, in instance) (admin, bob *http.Cookie, cover string) {
	t.Helper()
	admin, bob = login(t, in.h, "admin"), login(t, in.h, "bob")
	rec := in.do(admin, "POST", "/api/books", []byte(`{"title":"Dune","authors":["Frank Herbert"],"isbn13":"9782070368228"}`))
	var b struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil || rec.Code != http.StatusCreated {
		t.Fatalf("create book: %d %s", rec.Code, rec.Body.String())
	}
	if rec := in.do(admin, "PUT", "/api/books/"+itoa(b.ID)+"/cover", noisyPNG(t)); rec.Code != http.StatusOK && rec.Code != http.StatusNoContent {
		t.Fatalf("cover: %d %s", rec.Code, rec.Body.String())
	}
	for _, c := range []*http.Cookie{admin, bob} {
		if rec := in.do(c, "POST", "/api/reads", []byte(`{"book_id":`+itoa(b.ID)+`,"started_on":"2026-01-02","finished_on":"2026-01-20"}`)); rec.Code != http.StatusCreated {
			t.Fatalf("read: %d %s", rec.Code, rec.Body.String())
		}
	}
	files, _ := os.ReadDir(in.cover.Dir)
	for _, f := range files {
		cover = f.Name()
	}
	if cover == "" {
		t.Fatal("the book has no cover on disk")
	}
	return admin, bob, cover
}

func readZip(t *testing.T, data []byte) map[string][]byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("not a zip: %v", err)
	}
	out := map[string][]byte{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		out[f.Name] = b
	}
	return out
}

func count(t *testing.T, dbBytes []byte, query string) int {
	t.Helper()
	p := filepath.Join(t.TempDir(), "x.db")
	if err := os.WriteFile(p, dbBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+p+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow(query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestFullBackupHoldsUsersReadsAndCovers(t *testing.T) {
	src := newInstance(t)
	admin, _, cover := populate(t, src)

	rec := src.do(admin, "GET", "/api/admin/backup/archive", nil)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("archive: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	files := readZip(t, rec.Body.Bytes())
	db, ok := files["book-tracker.db"]
	if !ok || files["manifest.json"] == nil {
		t.Fatalf("missing database or manifest: %v", keys(files))
	}
	if !bytes.Equal(files["covers/"+cover], noisyPNG(t)) {
		t.Errorf("the cover is not in the archive: %v", keys(files))
	}
	for q, want := range map[string]int{
		`SELECT COUNT(*) FROM users`: 2, `SELECT COUNT(*) FROM reads`: 2, `SELECT COUNT(*) FROM books`: 1,
		`SELECT COUNT(*) FROM sessions`: 0, // nothing that can sign in
	} {
		if got := count(t, db, q); got != want {
			t.Errorf("%s = %d, want %d", q, got, want)
		}
	}
	// The bare database backup also keeps users and reads.
	bare := src.do(admin, "GET", "/api/admin/backup/database", nil)
	if count(t, bare.Body.Bytes(), `SELECT COUNT(*) FROM users`) != 2 || count(t, bare.Body.Bytes(), `SELECT COUNT(*) FROM reads`) != 2 {
		t.Error("the database backup lost users or reads")
	}
}

func keys(m map[string][]byte) []string {
	var k []string
	for n := range m {
		k = append(k, n)
	}
	return k
}

func TestRestoreRebuildsAnEmptyInstance(t *testing.T) {
	src := newInstance(t)
	admin, _, cover := populate(t, src)
	archive := src.do(admin, "GET", "/api/admin/backup/archive", nil).Body.Bytes()

	dst := newInstance(t) // a fresh installation
	newAdmin := login(t, dst.h, "admin")
	rec := dst.do(newAdmin, "POST", "/api/admin/restore", archive)
	if rec.Code != http.StatusOK {
		t.Fatalf("restore: %d %s", rec.Code, rec.Body.String())
	}
	var res struct {
		Users, Books, Reads int
		CoversRestored      int `json:"covers_restored"`
		CoversMissing       int `json:"covers_missing"`
	}
	json.Unmarshal(rec.Body.Bytes(), &res)
	if res.Users != 2 || res.Books != 1 || res.Reads != 2 || res.CoversRestored != 1 || res.CoversMissing != 0 {
		t.Fatalf("counts: %s", rec.Body.String())
	}
	// Everyone is signed out, the administrator too.
	if rec := dst.do(newAdmin, "GET", "/api/me", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("old session still works: %d", rec.Code)
	}
	// Signing in again finds the restored users with their reads and the cover.
	bob := login(t, dst.h, "bob")
	rec = dst.do(bob, "GET", "/api/reads", nil)
	if !strings.Contains(rec.Body.String(), "Dune") || !strings.Contains(rec.Body.String(), "2026-01-20") {
		t.Errorf("bob's read was not restored: %s", rec.Body.String())
	}
	if rec := dst.do(nil, "GET", "/covers/"+cover, nil); rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), noisyPNG(t)) {
		t.Errorf("cover not restored: %d", rec.Code)
	}
	// A copy of what was there before was kept.
	if m, _ := filepath.Glob(filepath.Join(dst.dir, "pre-restore", "pre-restore-*.db")); len(m) != 1 {
		t.Errorf("pre-restore copy: %v", m)
	}
}

func TestRestoreFromTheBareDatabase(t *testing.T) {
	src := newInstance(t)
	admin, _, _ := populate(t, src)
	bare := src.do(admin, "GET", "/api/admin/backup/database", nil).Body.Bytes()
	dst := newInstance(t)
	rec := dst.do(login(t, dst.h, "admin"), "POST", "/api/admin/restore", bare)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"covers_missing":1`) {
		t.Fatalf("restore .db: %d %s (the cover is not in a bare database)", rec.Code, rec.Body.String())
	}
}

func TestRestoreRefusesBadFilesAndChangesNothing(t *testing.T) {
	zipOf := func(entries map[string][]byte) []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for n, b := range entries {
			w, _ := zw.Create(n)
			w.Write(b)
		}
		zw.Close()
		return buf.Bytes()
	}
	bad := map[string][]byte{
		"empty":           {},
		"text":            []byte("not a backup"),
		"fake sqlite":     append([]byte("SQLite format 3\x00"), bytes.Repeat([]byte{1}, 200)...),
		"zip without db":  zipOf(map[string][]byte{"hello.txt": []byte("x")}),
		"db in a subpath": zipOf(map[string][]byte{"../book-tracker.db": []byte("x")}),
	}
	for name, body := range bad {
		in := newInstance(t) // one per case: restores are rate limited
		admin, _, _ := populate(t, in)
		rec := in.do(admin, "POST", "/api/admin/restore", body)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "restore_invalid") {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
		}
		// Still signed in, still has its data.
		if rec := in.do(admin, "GET", "/api/books?q=dune", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Dune") {
			t.Errorf("%s: data changed by a refused restore: %d %s", name, rec.Code, rec.Body.String())
		}
	}
}

func TestRestoreNeverPlantsCoversUnderAnotherName(t *testing.T) {
	src := newInstance(t)
	admin, _, _ := populate(t, src)
	db := readZip(t, src.do(admin, "GET", "/api/admin/backup/archive", nil).Body.Bytes())["book-tracker.db"]

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("book-tracker.db")
	w.Write(db)
	w, _ = zw.Create("covers/0123456789abcdef.png") // a name that is not the hash of these bytes
	w.Write(noisyPNG(t))
	w, _ = zw.Create("covers/aaaaaaaaaaaaaaaa.jpg") // not an image at all
	w.Write([]byte("<script>alert(1)</script>"))
	w, _ = zw.Create("covers/../../evil.png")
	w.Write(noisyPNG(t))
	zw.Close()

	dst := newInstance(t)
	rec := dst.do(login(t, dst.h, "admin"), "POST", "/api/admin/restore", buf.Bytes())
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"covers_restored":0`) {
		t.Fatalf("restore: %d %s", rec.Code, rec.Body.String())
	}
	if files, _ := os.ReadDir(dst.cover.Dir); len(files) != 0 {
		t.Errorf("unexpected cover files: %v", files)
	}
	if _, err := os.Stat(filepath.Join(dst.dir, "evil.png")); err == nil {
		t.Error("a path outside the covers directory was written")
	}
}

func TestRestoreRefusesABackupFromANewerVersion(t *testing.T) {
	src := newInstance(t)
	admin, _, _ := populate(t, src)
	db := readZip(t, src.do(admin, "GET", "/api/admin/backup/archive", nil).Body.Bytes())["book-tracker.db"]
	p := filepath.Join(t.TempDir(), "new.db")
	os.WriteFile(p, db, 0o600)
	raw, _ := sql.Open("sqlite", "file:"+p)
	if _, err := raw.Exec(`INSERT INTO schema_migrations(version) VALUES (9999)`); err != nil {
		t.Fatal(err)
	}
	raw.Close()
	newer, _ := os.ReadFile(p)

	dst := newInstance(t)
	rec := dst.do(login(t, dst.h, "admin"), "POST", "/api/admin/restore", newer)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "restore_too_new") {
		t.Errorf("newer backup: %d %s", rec.Code, rec.Body.String())
	}
}

func TestBackupRoutesAreForAdministratorsOnly(t *testing.T) {
	in := newInstance(t)
	bob := login(t, in.h, "bob")
	for _, r := range [][2]string{{"GET", "/api/admin/backup/archive"}, {"POST", "/api/admin/restore"}} {
		if rec := in.do(bob, r[0], r[1], nil); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s: %d", r[0], r[1], rec.Code)
		}
		if rec := in.do(nil, r[0], r[1], nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s anonymous: %d", r[0], r[1], rec.Code)
		}
	}
}
