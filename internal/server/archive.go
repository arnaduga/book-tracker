package server

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/arnaud/book-tracker/internal/store"
	"github.com/arnaud/book-tracker/internal/version"
)

// A full backup is a zip: the database (users, books, reads...) as "book-tracker.db", the cover images the books
// use under "covers/", and a small "manifest.json".
const (
	archiveDB       = "book-tracker.db"
	archiveCovers   = "covers/"
	archiveManifest = "manifest.json"

	maxRestoreBytes = 2 << 30 // uploaded file
	maxRestoreDB    = 1 << 30 // database inside the archive, once decompressed
	maxArchiveFiles = 100_000
)

// handleAdminArchive downloads the database and the covers its books use, as one zip.
func (s *Server) handleAdminArchive(w http.ResponseWriter, r *http.Request, u store.User) {
	snap, cleanup, err := s.store.Snapshot(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	defer cleanup()
	out, err := os.CreateTemp(filepath.Dir(snap), "archive-*.zip")
	if err != nil {
		fail(w, err)
		return
	}
	defer out.Close()

	covers, missing, err := s.writeArchive(r, out, snap)
	if err != nil {
		fail(w, err)
		return
	}
	info, err := out.Stat()
	if err != nil {
		fail(w, err)
		return
	}
	name := "book-tracker-full-" + time.Now().UTC().Format("20060102-150405") + ".zip"
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, name, time.Time{}, out)
	log.Printf("full backup downloaded by %q (%d bytes, %d covers, %d missing)", u.Name, info.Size(), covers, missing)
}

// writeArchive fills the zip; it returns how many covers it holds and how many a book refers to but are not on disk.
func (s *Server) writeArchive(r *http.Request, out io.Writer, snap string) (covers, missing int, err error) {
	zw := zip.NewWriter(out)
	manifest, _ := json.Marshal(map[string]any{"format": 1, "app_version": version.Version, "created_at": time.Now().UTC().Format(time.RFC3339)})
	if err := zipBytes(zw, archiveManifest, zip.Deflate, manifest); err != nil {
		return 0, 0, err
	}
	if err := zipFile(zw, archiveDB, zip.Deflate, snap); err != nil {
		return 0, 0, err
	}
	if s.covers != nil {
		names, err := store.CoverFilesIn(r.Context(), snap)
		if err != nil {
			return 0, 0, err
		}
		for _, n := range names {
			if !coverNameRe.MatchString(n) {
				continue
			}
			// Images are already compressed: store them as they are.
			if err := zipFile(zw, archiveCovers+n, zip.Store, filepath.Join(s.covers.Dir, n)); err != nil {
				if errors.Is(err, os.ErrNotExist) {
					missing++
					continue
				}
				return 0, 0, err
			}
			covers++
		}
	}
	return covers, missing, zw.Close()
}

func zipBytes(zw *zip.Writer, name string, method uint16, data []byte) error {
	w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: method, Modified: time.Now()})
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func zipFile(zw *zip.Writer, name string, method uint16, file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: method, Modified: time.Now()})
	if err != nil {
		return err
	}
	_, err = io.Copy(w, f)
	return err
}

type restoreResponse struct {
	store.RestoreResult
	CoversRestored int `json:"covers_restored"`
	CoversMissing  int `json:"covers_missing"`
}

// handleAdminRestore replaces the whole content of the application with an uploaded backup: either the zip made by
// the full backup, or the bare database file. It is all or nothing, and everyone, the administrator included, is
// signed out afterwards.
func (s *Server) handleAdminRestore(w http.ResponseWriter, r *http.Request, u store.User) {
	work, err := os.MkdirTemp(s.store.DataDir(), "restore-*")
	if err != nil {
		fail(w, err)
		return
	}
	defer os.RemoveAll(work)

	upload := filepath.Join(work, "upload")
	if err := saveUpload(http.MaxBytesReader(w, r.Body, maxRestoreBytes), upload); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			fail(w, apiError{http.StatusRequestEntityTooLarge, "restore_too_large", "This file is too large to be a backup."})
			return
		}
		fail(w, err)
		return
	}

	dbFile, coverEntries, closeZip, err := openBackup(upload, work)
	if err != nil {
		fail(w, err)
		return
	}
	defer closeZip()

	// Covers first: if the database then fails to restore, they are merely unused files, which the cleanup removes.
	var resp restoreResponse
	if s.covers != nil {
		for _, e := range coverEntries {
			if err := s.restoreCover(e); err == nil {
				resp.CoversRestored++
			} else {
				log.Printf("restore: skipping cover %s: %v", e.Name, err)
			}
		}
		if used, err := store.CoverFilesIn(r.Context(), dbFile); err == nil {
			for _, n := range used {
				if !s.covers.Has(n) {
					resp.CoversMissing++
				}
			}
		}
	}
	res, err := s.store.Restore(r.Context(), dbFile)
	if err != nil {
		fail(w, err)
		return
	}
	resp.RestoreResult = res
	log.Printf("DATABASE RESTORED by %q: %d users, %d books, %d reads, %d covers (%d missing); everyone signed out",
		u.Name, res.Users, res.Books, res.Reads, resp.CoversRestored, resp.CoversMissing)
	// The session cookie now points to nothing: drop it so that the browser goes to the sign-in page.
	s.clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, resp)
}

func saveUpload(src io.Reader, dst string) error {
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, src); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

var errInvalidBackup = apiError{http.StatusBadRequest, "restore_invalid", "This file is not a valid Book tracker backup."}

// openBackup works out what was uploaded. For a zip it extracts the database into work and lists the cover entries
// (read later, one at a time); for anything else the upload itself is taken for the database, and checked by the store.
func openBackup(upload, work string) (dbFile string, covers []*zip.File, closeFn func(), err error) {
	noop := func() {}
	f, err := os.Open(upload)
	if err != nil {
		return "", nil, noop, err
	}
	head := make([]byte, 4)
	n, _ := io.ReadFull(f, head)
	f.Close()
	if n < 4 || string(head) != "PK\x03\x04" {
		return upload, nil, noop, nil
	}
	zr, err := zip.OpenReader(upload)
	if err != nil || len(zr.File) > maxArchiveFiles {
		if zr != nil {
			zr.Close()
		}
		return "", nil, noop, errInvalidBackup
	}
	dbFile = filepath.Join(work, "restored.db")
	found := false
	for _, e := range zr.File {
		switch {
		case e.Name == archiveDB:
			if err := extractEntry(e, dbFile, maxRestoreDB); err != nil {
				zr.Close()
				return "", nil, noop, errInvalidBackup
			}
			found = true
		case path.Dir(e.Name)+"/" == archiveCovers && coverNameRe.MatchString(path.Base(e.Name)):
			covers = append(covers, e)
		}
	}
	if !found {
		zr.Close()
		return "", nil, noop, errInvalidBackup
	}
	return dbFile, covers, func() { zr.Close() }, nil
}

// extractEntry copies one zip entry to a file, refusing to write more than limit bytes (a zip can lie about its size).
func extractEntry(e *zip.File, dst string, limit int64) error {
	rc, err := e.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(rc, limit+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > limit {
		err = errInvalidBackup
	}
	return err
}

func (s *Server) restoreCover(e *zip.File) error {
	if e.UncompressedSize64 > maxCoverBytes {
		return ErrCoverTooLarge
	}
	rc, err := e.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, maxCoverBytes+1))
	if err != nil {
		return err
	}
	return s.covers.Restore(path.Base(e.Name), data)
}

func (s *Server) clearSessionCookie(w http.ResponseWriter, _ *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: s.sessionCookieName(), Path: "/", MaxAge: -1, HttpOnly: true, Secure: s.cfg.SecureCookies, SameSite: http.SameSiteLaxMode})
}
