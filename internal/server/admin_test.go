package server

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/arnaud/book-tracker/internal/store"
)

func TestAdminEndpointsRequireAdmin(t *testing.T) {
	h := newTestServer(t, true)
	bob := login(t, h, "bob")
	for _, c := range [][2]string{
		{"GET", "/api/admin/users"}, {"DELETE", "/api/admin/users/1"}, {"GET", "/api/admin/books"},
		{"DELETE", "/api/admin/books/1"}, {"POST", "/api/admin/books/1/merge"},
		{"PUT", "/api/admin/reads/1"}, {"DELETE", "/api/admin/reads/1"}, {"POST", "/api/admin/users/1/reads"}, {"GET", "/api/admin/backup/database"},
	} {
		if rec := call(h, bob, c[0], c[1], `{"into":2}`); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"forbidden"`) {
			t.Errorf("%s %s as a regular user: %d %s", c[0], c[1], rec.Code, rec.Body.String())
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(c[0], c[1], nil))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without a session: %d", c[0], c[1], rec.Code)
		}
	}
	// The flag is exposed to the front end so it can show the menu.
	if rec := call(h, bob, "GET", "/api/me", ""); !strings.Contains(rec.Body.String(), `"is_admin":false`) {
		t.Errorf("me: %s", rec.Body.String())
	}
}

func TestAdminUsersBooksMergeDelete(t *testing.T) {
	h := newTestServer(t, true)
	admin, bob := login(t, h, "admin"), login(t, h, "bob")
	if rec := call(h, admin, "GET", "/api/me", ""); !strings.Contains(rec.Body.String(), `"is_admin":true`) {
		t.Fatalf("dev user admin should be admin: %s", rec.Body.String())
	}

	id := func(rec *httptest.ResponseRecorder) int {
		var v struct{ ID int }
		json.Unmarshal(rec.Body.Bytes(), &v)
		return v.ID
	}
	dup := id(call(h, bob, "POST", "/api/books", `{"title":"Dune (dup)","authors":["Frank Herbert"]}`))
	keep := id(call(h, bob, "POST", "/api/books", `{"title":"Dune","authors":["Frank Herbert"],"pages":600}`))
	empty := id(call(h, bob, "POST", "/api/books", `{"title":"Nobody reads me","authors":["X"]}`))
	call(h, bob, "POST", "/api/reads", `{"book_id":`+itoa(dup)+`,"started_on":"2026-01-01","finished_on":"2026-01-10"}`)

	rec := call(h, admin, "GET", "/api/admin/books?q=dune", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"reads":1`) || !strings.Contains(rec.Body.String(), `"added_by":"bob"`) {
		t.Fatalf("admin books: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(h, admin, "DELETE", "/api/admin/books/"+itoa(dup), ""); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "book_in_use") {
		t.Fatalf("delete a read book: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(h, admin, "POST", "/api/admin/books/"+itoa(dup)+"/merge", `{"into":`+itoa(dup)+`}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("merge into itself: %d", rec.Code)
	}
	if rec := call(h, admin, "POST", "/api/admin/books/"+itoa(dup)+"/merge", `{"into":99999}`); rec.Code != http.StatusNotFound {
		t.Fatalf("merge into unknown: %d", rec.Code)
	}
	if rec := call(h, admin, "POST", "/api/admin/books/"+itoa(dup)+"/merge", `{"into":`+itoa(keep)+`}`); rec.Code != http.StatusNoContent {
		t.Fatalf("merge: %d %s", rec.Code, rec.Body.String())
	}
	// Bob's read now points at the kept book, and the duplicate is gone.
	if rec := call(h, bob, "GET", "/api/reads", ""); !strings.Contains(rec.Body.String(), `"title":"Dune"`) || strings.Contains(rec.Body.String(), "dup") {
		t.Fatalf("reads after merge: %s", rec.Body.String())
	}
	if rec := call(h, bob, "GET", "/api/books/"+itoa(dup), ""); rec.Code != http.StatusNotFound {
		t.Fatalf("duplicate should be gone: %d", rec.Code)
	}
	if rec := call(h, admin, "DELETE", "/api/admin/books/"+itoa(empty), ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete unused book: %d", rec.Code)
	}

	// Users: listed with read counts; an admin cannot delete themself; deleting bob removes his reads.
	rec = call(h, admin, "GET", "/api/admin/users", "")
	if !strings.Contains(rec.Body.String(), `"name":"bob"`) || !strings.Contains(rec.Body.String(), `"reads":1`) {
		t.Fatalf("admin users: %s", rec.Body.String())
	}
	var users []struct {
		ID   int
		Name string
	}
	json.Unmarshal(rec.Body.Bytes(), &users)
	var adminID, bobID int
	for _, u := range users {
		if u.Name == "admin" {
			adminID = u.ID
		} else if u.Name == "bob" {
			bobID = u.ID
		}
	}
	if rec := call(h, admin, "DELETE", "/api/admin/users/"+itoa(adminID), ""); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "cannot_delete_self") {
		t.Fatalf("delete self: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(h, admin, "DELETE", "/api/admin/users/"+itoa(bobID), ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete user: %d", rec.Code)
	}
	if rec := call(h, bob, "GET", "/api/me", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("deleted user's session should be gone: %d", rec.Code)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestAdminManagesOtherUsersReads(t *testing.T) {
	h := newTestServer(t, true)
	admin, bob := login(t, h, "admin"), login(t, h, "bob")
	var book struct{ ID int }
	json.Unmarshal(call(h, bob, "POST", "/api/books", `{"title":"Dune","authors":["Frank Herbert"]}`).Body.Bytes(), &book)
	var read struct{ ID int }
	json.Unmarshal(call(h, bob, "POST", "/api/reads", `{"book_id":`+itoa(book.ID)+`,"started_on":"2026-01-01"}`).Body.Bytes(), &read)
	path := "/api/admin/reads/" + itoa(read.ID)

	// A regular user still cannot touch someone else's read through the normal endpoint.
	if rec := call(h, admin, "PUT", "/api/reads/"+itoa(read.ID), `{"book_id":1,"started_on":"2026-01-01"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("owner-only endpoint: %d", rec.Code)
	}
	// The admin can fix the dates (validated like for the owner), and the owner sees the change.
	if rec := call(h, admin, "PUT", path, `{"started_on":"2026-01-05","finished_on":"2026-01-02"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid dates: %d", rec.Code)
	}
	if rec := call(h, admin, "PUT", path, `{"started_on":"2026-01-05","finished_on":"2026-01-20"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("admin update: %d", rec.Code)
	}
	if rec := call(h, bob, "GET", "/api/reads", ""); !strings.Contains(rec.Body.String(), `"finished_on":"2026-01-20"`) {
		t.Fatalf("owner should see the fix: %s", rec.Body.String())
	}
	if rec := call(h, admin, "PUT", "/api/admin/reads/99999", `{"started_on":"2026-01-05"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown read: %d", rec.Code)
	}
	if rec := call(h, admin, "DELETE", path, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("admin delete: %d", rec.Code)
	}
	if rec := call(h, bob, "GET", "/api/reads", ""); strings.Contains(rec.Body.String(), "Dune") {
		t.Fatalf("read should be gone: %s", rec.Body.String())
	}
}

func TestPrivateReads(t *testing.T) {
	h := newTestServer(t, true)
	admin, alice, bob := login(t, h, "admin"), login(t, h, "alice"), login(t, h, "bob")
	var book struct{ ID int }
	json.Unmarshal(call(h, alice, "POST", "/api/books", `{"title":"Dune","authors":["Frank Herbert"]}`).Body.Bytes(), &book)
	call(h, alice, "POST", "/api/reads", `{"book_id":`+itoa(book.ID)+`,"started_on":"2026-01-01"}`)
	var users []struct {
		ID   int
		Name string
	}
	json.Unmarshal(call(h, bob, "GET", "/api/users", "").Body.Bytes(), &users)
	aliceID := 0
	for _, u := range users {
		if u.Name == "alice" {
			aliceID = u.ID
		}
	}
	readsOf := "/api/reads?user=" + itoa(aliceID)

	// Shared by default: visible in the readers list and on her reads page.
	if aliceID == 0 || call(h, bob, "GET", readsOf, "").Code != http.StatusOK {
		t.Fatalf("alice's reads should be shared by default (id %d)", aliceID)
	}
	if rec := call(h, alice, "GET", "/api/me", ""); !strings.Contains(rec.Body.String(), `"share_reads":true`) {
		t.Fatalf("me: %s", rec.Body.String())
	}

	// She turns sharing off.
	if rec := call(h, alice, "PUT", "/api/me", `{"share_reads":false}`); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"share_reads":false`) {
		t.Fatalf("update: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(h, bob, "GET", readsOf, ""); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "reads_private") {
		t.Fatalf("other reader: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(h, bob, "GET", "/api/users", ""); strings.Contains(rec.Body.String(), "alice") {
		t.Fatalf("private user must not be listed: %s", rec.Body.String())
	}
	// She still sees herself, an administrator can still manage her reads, and the flag is shown to the admin.
	if rec := call(h, alice, "GET", "/api/users", ""); !strings.Contains(rec.Body.String(), "alice") {
		t.Fatalf("alice should see herself in the list: %s", rec.Body.String())
	}
	if call(h, alice, "GET", "/api/reads", "").Code != http.StatusOK || call(h, admin, "GET", readsOf, "").Code != http.StatusOK {
		t.Fatal("owner and administrator must still reach the reads")
	}
	if rec := call(h, admin, "GET", "/api/admin/users", ""); !strings.Contains(rec.Body.String(), `"private":true`) {
		t.Fatalf("admin list: %s", rec.Body.String())
	}
	if rec := call(h, bob, "GET", "/api/reads?user=99999", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("unknown user: %d", rec.Code)
	}

	// And back on.
	call(h, alice, "PUT", "/api/me", `{"share_reads":true}`)
	if call(h, bob, "GET", readsOf, "").Code != http.StatusOK {
		t.Fatal("sharing back on should expose the reads again")
	}
}

func TestAdminAddsReadForAnotherUser(t *testing.T) {
	h := newTestServer(t, true)
	admin, bob := login(t, h, "admin"), login(t, h, "bob")
	var me struct{ ID int }
	rec := call(h, bob, "GET", "/api/me", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	var book struct{ ID int }
	if err := json.Unmarshal(call(h, bob, "POST", "/api/books", `{"title":"Dune"}`).Body.Bytes(), &book); err != nil {
		t.Fatal(err)
	}
	url := "/api/admin/users/" + itoa(me.ID) + "/reads"
	body := `{"book_id":` + itoa(book.ID) + `,"started_on":"2026-01-02","finished_on":"2026-01-10"}`
	if rec := call(h, admin, "POST", url, body); rec.Code != http.StatusCreated {
		t.Fatalf("admin add: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(h, bob, "GET", "/api/reads", ""); !strings.Contains(rec.Body.String(), `"started_on":"2026-01-02"`) {
		t.Errorf("bob does not see the read: %s", rec.Body.String())
	}
	if rec := call(h, admin, "GET", "/api/reads", ""); strings.Contains(rec.Body.String(), "2026-01-02") {
		t.Errorf("the read must belong to bob, not to the admin: %s", rec.Body.String())
	}
	if rec := call(h, admin, "POST", "/api/admin/users/99999/reads", body); rec.Code != http.StatusNotFound {
		t.Errorf("unknown user: %d", rec.Code)
	}
	if rec := call(h, admin, "POST", url, `{"book_id":99999,"started_on":"2026-01-02"}`); rec.Code != http.StatusNotFound {
		t.Errorf("unknown book: %d", rec.Code)
	}
	if rec := call(h, admin, "POST", url, `{"book_id":`+itoa(book.ID)+`,"started_on":"2999-01-02"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("future date: %d", rec.Code)
	}
}

func TestAdminDownloadsDatabaseBackup(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "book-tracker.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	h := New(st, Config{DevLogin: true}, fstest.MapFS{"index.html": {Data: []byte("hi")}})
	admin, bob := login(t, h, "admin"), login(t, h, "bob")
	if rec := call(h, bob, "POST", "/api/books", `{"title":"Dune"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create: %d", rec.Code)
	}

	rec := call(h, admin, "GET", "/api/admin/backup/database", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Disposition"), "attachment; filename=\"book-tracker-") {
		t.Fatalf("backup: %d %v", rec.Code, rec.Header())
	}
	if !strings.HasPrefix(rec.Body.String(), "SQLite format 3") {
		t.Fatalf("not a SQLite file: %.20q", rec.Body.String())
	}
	copyPath := filepath.Join(t.TempDir(), "copy.db")
	if err := os.WriteFile(copyPath, rec.Body.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+copyPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var books, sessions int
	if err := db.QueryRow(`SELECT COUNT(*) FROM books WHERE title = 'Dune'`).Scan(&books); err != nil || books != 1 {
		t.Errorf("book missing from the backup: %d %v", books, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&sessions); err != nil || sessions != 0 {
		t.Errorf("sessions must be stripped from the backup: %d %v", sessions, err)
	}
	// The live database keeps its sessions, and no temporary copy is left behind.
	if rec := call(h, admin, "GET", "/api/me", ""); rec.Code != http.StatusOK {
		t.Errorf("admin signed out by the backup: %d", rec.Code)
	}
	left, _ := filepath.Glob(filepath.Join(dir, "backup-*"))
	if len(left) != 0 {
		t.Errorf("temporary backup left behind: %v", left)
	}
}
