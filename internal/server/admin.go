package server

import (
	"bytes"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/arnaud/book-tracker/internal/store"
)

// requireAdmin lets only administrators through. The role comes from the identity provider's groups
// and is stored at sign-in, so the check is made here on the server, not only by hiding menus.
func (s *Server) requireAdmin(h userHandler) http.HandlerFunc {
	return s.requireUser(func(w http.ResponseWriter, r *http.Request, u store.User) {
		if !u.IsAdmin {
			fail(w, apiError{http.StatusForbidden, "forbidden", "Administrators only."})
			return
		}
		if time.Since(u.SessionExpires.Add(-sessionTTL)) > adminSessionMax {
			fail(w, apiError{http.StatusForbidden, "admin_reauth", "Sign in again to use administration."})
			return
		}
		h(w, r, u)
	})
}

func (s *Server) handleAdminUsers(w http.ResponseWriter, r *http.Request, u store.User) {
	users, err := s.store.AdminUsers()
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func (s *Server) handleAdminDeleteUser(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err == nil && id == u.ID {
		err = apiError{http.StatusConflict, "cannot_delete_self", "You cannot delete your own account."}
	}
	if err == nil {
		err = s.store.DeleteUser(id)
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleAdminCreateRead records a read on behalf of another user, with the same validation as for its owner.
func (s *Server) handleAdminCreateRead(w http.ResponseWriter, r *http.Request, u store.User) {
	userID, err := pathID(r)
	var in readInput
	if err == nil {
		err = decode(w, r, &in)
	}
	if err == nil {
		err = in.validate()
	}
	if err == nil {
		_, err = s.store.ReadsShared(userID) // only checks that the user exists
	}
	var id int64
	if err == nil {
		id, err = s.store.CreateRead(userID, in.BookID, in.StartedOn, in.FinishedOn)
	}
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

// handleAdminBackup streams a consistent copy of the SQLite database as a file download.
func (s *Server) handleAdminBackup(w http.ResponseWriter, r *http.Request, u store.User) {
	// Build the copy in a buffer first: a failure must be a clean error, not a truncated download.
	var buf bytes.Buffer
	if err := s.store.Backup(r.Context(), &buf); err != nil {
		fail(w, err)
		return
	}
	name := "book-tracker-" + time.Now().UTC().Format("20060102-150405") + ".db"
	w.Header().Set("Content-Type", "application/vnd.sqlite3")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(buf.Bytes())
	log.Printf("database backup downloaded by %q (%d bytes)", u.Name, buf.Len())
}

// handleAdminUpdateRead edits the dates of any user's read, with the same validation as for its owner.
func (s *Server) handleAdminUpdateRead(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	var in readInput
	if err == nil {
		err = decode(w, r, &in)
	}
	if err == nil {
		err = in.validate()
	}
	if err == nil {
		err = s.store.AdminUpdateRead(id, in.StartedOn, in.FinishedOn)
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAdminDeleteRead(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err == nil {
		err = s.store.AdminDeleteRead(id)
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAdminBooks(w http.ResponseWriter, r *http.Request, u store.User) {
	books, err := s.store.AdminBooks(r.URL.Query().Get("q"), 50)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, books)
}

func (s *Server) handleAdminDeleteBook(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	var cover string
	if err == nil {
		cover, err = s.store.DeleteBook(id)
	}
	if err != nil {
		fail(w, err)
		return
	}
	s.removeCoverIfUnused(cover)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAdminMergeBook(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	var in struct {
		Into int64 `json:"into"`
	}
	if err == nil {
		err = decode(w, r, &in)
	}
	var cover string
	if err == nil {
		cover, err = s.store.MergeBooks(id, in.Into)
	}
	if err != nil {
		fail(w, err)
		return
	}
	s.removeCoverIfUnused(cover)
	w.WriteHeader(http.StatusNoContent)
}

// removeCoverIfUnused deletes a cover file no book references anymore (best effort).
func (s *Server) removeCoverIfUnused(file string) {
	if file == "" || s.covers == nil || file != filepath.Base(file) {
		return
	}
	if used, err := s.store.CoverInUse(file); err != nil || used {
		return
	}
	_ = os.Remove(filepath.Join(s.covers.Dir, file))
}
