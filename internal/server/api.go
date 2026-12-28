package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/arnaud/book-tracker/internal/lookup"
	"github.com/arnaud/book-tracker/internal/store"
)

const maxBody = 64 << 10

var (
	dayRe  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	partRe = regexp.MustCompile(`^\d{4}(-\d{2}(-\d{2})?)?$`)
)

// apiError carries a stable machine-readable Code (translated by the front-end)
// and an English Msg used as a fallback.
type apiError struct {
	Status int
	Code   string
	Msg    string
}

func (e apiError) Error() string { return e.Msg }

func badRequest(code, msg string) error { return apiError{http.StatusBadRequest, code, msg} }

func fail(w http.ResponseWriter, err error) {
	var ae apiError
	switch {
	case errors.As(err, &ae):
		writeJSON(w, ae.Status, map[string]string{"code": ae.Code, "error": ae.Msg})
	case errors.Is(err, store.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"code": "not_found", "error": "Not found."})
	case errors.Is(err, store.ErrBookInUse):
		writeJSON(w, http.StatusConflict, map[string]string{"code": "book_in_use", "error": "This book has reads. Merge it into another book instead."})
	case errors.Is(err, store.ErrBackupTooNew):
		writeJSON(w, http.StatusConflict, map[string]string{"code": "restore_too_new", "error": "This backup was made by a newer version of Book tracker. Update the application first."})
	case errors.Is(err, store.ErrBadBackup):
		writeJSON(w, http.StatusBadRequest, map[string]string{"code": "restore_invalid", "error": "This file is not a valid Book tracker backup."})
	case errors.Is(err, store.ErrSameBook):
		writeJSON(w, http.StatusBadRequest, map[string]string{"code": "same_book", "error": "Choose a different book."})
	case errors.Is(err, store.ErrDuplicateISBN):
		writeJSON(w, http.StatusConflict, map[string]string{"code": "duplicate_isbn", "error": "A book with this ISBN already exists in the catalog."})
	default:
		log.Printf("internal error: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"code": "internal", "error": "Something went wrong on the server."})
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return badRequest("invalid_json", "The request body is not valid JSON.")
	}
	return nil
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, store.ErrNotFound
	}
	return id, nil
}

func validDay(s string) bool {
	if !dayRe.MatchString(s) {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// validateBook normalises and checks a book payload.
func validateBook(b *store.Book) error {
	b.Title = strings.TrimSpace(b.Title)
	if b.Title == "" {
		return badRequest("title_required", "The title is required.")
	}
	if len(b.Title) > 300 || len(b.Description) > 10000 || len(b.Subtitle) > 300 || len(b.Series) > 200 ||
		len(b.Publisher) > 200 || len(b.PublishedDate) > 10 {
		return badRequest("text_too_long", "The title or description is too long.")
	}
	if strings.TrimSpace(b.ISBN13) != "" {
		isbn := normalizeISBN(b.ISBN13)
		if isbn == "" {
			return badRequest("isbn_invalid", "This ISBN is not valid. Check the digits and try again.")
		}
		b.ISBN13 = isbn
	} else {
		b.ISBN13 = ""
	}
	if b.PublishedDate = strings.TrimSpace(b.PublishedDate); b.PublishedDate != "" && !partRe.MatchString(b.PublishedDate) {
		return badRequest("published_date_invalid", "The publication date must look like 2024, 2024-05 or 2024-05-17.")
	}
	if b.Pages != nil && (*b.Pages <= 0 || *b.Pages > 20000) {
		return badRequest("pages_invalid", "The number of pages must be between 1 and 20000.")
	}
	if b.SeriesNumber != nil && *b.SeriesNumber < 0 {
		return badRequest("series_number_invalid", "The number in the series cannot be negative.")
	}
	if b.Series == "" {
		b.SeriesNumber = nil
	}
	b.Language = cleanLang(b.Language)
	if len(b.Authors) > 20 {
		return badRequest("too_many_authors", "Too many authors.")
	}
	for _, a := range b.Authors {
		if len(a) > 200 {
			return badRequest("text_too_long", "The title or description is too long.")
		}
	}
	return nil
}

func (s *Server) handleSearchBooks(w http.ResponseWriter, r *http.Request, _ store.User) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if isbn := normalizeISBN(q); isbn != "" {
		q = isbn // an ISBN-10 or a hyphenated ISBN finds the book stored under its bare ISBN-13
	}
	books, err := s.store.SearchBooks(q, 30)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, books)
}

func (s *Server) handleGetBook(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, err := pathID(r)
	if err == nil {
		var b store.Book
		if b, err = s.store.GetBook(id); err == nil {
			writeJSON(w, http.StatusOK, b)
			return
		}
	}
	fail(w, err)
}

// bookInput is a book plus an optional cover to download (a URL returned by /api/lookup).
type bookInput struct {
	store.Book
	CoverURL string `json:"cover_url"`
}

// The embedded Book already carries "cover_file": the name of a cover stored by a lookup.

// attachCover sets b.CoverFile. The browser normally sends the file an earlier lookup already stored (cover_file,
// shown to the user before saving); an unknown name is ignored. Otherwise a cover_url is downloaded now. A failure
// only means "no cover": it is logged, not returned.
func (s *Server) attachCover(r *http.Request, b *store.Book, coverFile, coverURL string) {
	b.CoverFile = ""
	if s.covers == nil {
		return
	}
	if coverFile != "" {
		if s.covers.Has(coverFile) {
			b.CoverFile = coverFile
		}
		return
	}
	if coverURL == "" {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	name, err := s.covers.Fetch(ctx, coverURL)
	if err != nil {
		log.Printf("cover %q: %v", coverURL, err)
		return
	}
	b.CoverFile = name
}

func (s *Server) handleCreateBook(w http.ResponseWriter, r *http.Request, u store.User) {
	var in bookInput
	if err := decode(w, r, &in); err != nil {
		fail(w, err)
		return
	}
	b := in.Book
	if err := validateBook(&b); err != nil {
		fail(w, err)
		return
	}
	if b.Source == "" {
		b.Source = "manual"
	}
	s.attachCover(r, &b, in.CoverFile, in.CoverURL)
	created, err := s.store.CreateBook(b, u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdateBook(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, err := pathID(r)
	if err != nil {
		fail(w, err)
		return
	}
	var in bookInput
	if err := decode(w, r, &in); err != nil {
		fail(w, err)
		return
	}
	b := in.Book
	if err := validateBook(&b); err != nil {
		fail(w, err)
		return
	}
	old, err := s.store.GetBook(id)
	if err != nil {
		fail(w, err)
		return
	}
	s.attachCover(r, &b, in.CoverFile, in.CoverURL) // an empty result keeps the current cover
	updated, err := s.store.UpdateBook(id, b)
	if err != nil {
		s.removeCoverIfUnused(b.CoverFile)
		fail(w, err)
		return
	}
	if updated.CoverFile != old.CoverFile {
		s.removeCoverIfUnused(old.CoverFile)
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request, u store.User) {
	users, err := s.store.ListUsers(u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, users)
}

// handleListReads returns the reads of ?user=ID (default: the caller). Reads are visible to every reader unless
// their owner made them private; administrators can always see them (they manage them).
func (s *Server) handleListReads(w http.ResponseWriter, r *http.Request, u store.User) {
	target := u.ID
	if q := r.URL.Query().Get("user"); q != "" {
		id, err := strconv.ParseInt(q, 10, 64)
		if err != nil {
			fail(w, badRequest("invalid_user", "Invalid user."))
			return
		}
		shared, err := s.store.ReadsShared(id)
		if errors.Is(err, store.ErrNotFound) && !u.IsAdmin {
			err = nil // same answer as for a private reader: user IDs cannot be probed
		}
		if err != nil {
			fail(w, err)
			return
		}
		if id != u.ID && !shared && !u.IsAdmin {
			fail(w, apiError{http.StatusForbidden, "reads_private", "This reader keeps their reads private."})
			return
		}
		target = id
	}
	reads, err := s.store.ListReads(target)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, reads)
}

type readInput struct {
	BookID     int64  `json:"book_id"`
	StartedOn  string `json:"started_on"`
	FinishedOn string `json:"finished_on"`
}

func (in *readInput) validate() error {
	if !validDay(in.StartedOn) {
		return badRequest("start_date_invalid", "Enter the start date as a valid day.")
	}
	if in.FinishedOn != "" {
		if !validDay(in.FinishedOn) {
			return badRequest("end_date_invalid", "Enter the end date as a valid day, or leave it empty if you are still reading.")
		}
		if in.FinishedOn < in.StartedOn {
			return badRequest("end_before_start", "The end date cannot be before the start date.")
		}
	}
	today := time.Now().UTC().AddDate(0, 0, 2).Format("2006-01-02") // small slack for time zones
	if in.StartedOn > today || (in.FinishedOn != "" && in.FinishedOn > today) {
		return badRequest("date_in_future", "Dates cannot be in the future.")
	}
	return nil
}

func (s *Server) handleCreateRead(w http.ResponseWriter, r *http.Request, u store.User) {
	var in readInput
	if err := decode(w, r, &in); err != nil {
		fail(w, err)
		return
	}
	if err := in.validate(); err != nil {
		fail(w, err)
		return
	}
	id, err := s.store.CreateRead(u.ID, in.BookID, in.StartedOn, in.FinishedOn)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (s *Server) handleUpdateRead(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		fail(w, err)
		return
	}
	var in readInput
	if err := decode(w, r, &in); err != nil {
		fail(w, err)
		return
	}
	if err := in.validate(); err != nil {
		fail(w, err)
		return
	}
	if err := s.store.UpdateRead(id, u.ID, in.StartedOn, in.FinishedOn); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDeleteRead(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err == nil {
		err = s.store.DeleteRead(id, u.ID)
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// settingsInput is a partial update: only the fields present in the JSON body are changed.
type settingsInput struct {
	Language *string `json:"language"`
	Theme    *string `json:"theme"`
	// ShareReads: whether other readers may see my reads and statistics.
	ShareReads *bool `json:"share_reads"`
}

// handleUpdateMe saves the caller's settings (UI language and theme overrides).
func (s *Server) handleUpdateMe(w http.ResponseWriter, r *http.Request, u store.User) {
	var in settingsInput
	if err := decode(w, r, &in); err != nil {
		fail(w, err)
		return
	}
	if in.Language != nil && *in.Language != "" && *in.Language != "fr" && *in.Language != "en" {
		fail(w, badRequest("language_invalid", "The language must be fr, en or empty."))
		return
	}
	if in.Theme != nil && *in.Theme != "" && *in.Theme != "light" && *in.Theme != "dark" {
		fail(w, badRequest("theme_invalid", "The theme must be light, dark or empty."))
		return
	}
	if in.Language != nil {
		if err := s.store.SetLanguage(u.ID, *in.Language); err != nil {
			fail(w, err)
			return
		}
		u.Language = *in.Language
	}
	if in.Theme != nil {
		if err := s.store.SetTheme(u.ID, *in.Theme); err != nil {
			fail(w, err)
			return
		}
		u.Theme = *in.Theme
	}
	if in.ShareReads != nil {
		if err := s.store.SetShareReads(u.ID, *in.ShareReads); err != nil {
			fail(w, err)
			return
		}
		u.ShareReads = *in.ShareReads
	}
	writeJSON(w, http.StatusOK, u)
}

// handleLookup finds a book by ISBN: first in the shared catalog, then in the online sources.
func (s *Server) handleLookup(w http.ResponseWriter, r *http.Request, _ store.User) {
	isbn := normalizeISBN(r.URL.Query().Get("isbn"))
	if isbn == "" {
		fail(w, badRequest("isbn_invalid", "This ISBN is not valid. Check the digits and try again."))
		return
	}
	if b, err := s.store.BookByISBN(isbn); err == nil {
		writeJSON(w, http.StatusOK, map[string]any{"existing": b})
		return
	} else if !errors.Is(err, store.ErrNotFound) {
		fail(w, err)
		return
	}
	m, err := lookup.Find(r.Context(), s.providers, isbn)
	if errors.Is(err, lookup.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"code": "isbn_not_found", "error": "No source knows this ISBN."})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	// Find the cover now, so that the user sees it (or learns there is none) before saving the book.
	coverFile := s.findCover(r, m)
	writeJSON(w, http.StatusOK, map[string]any{"metadata": m, "cover_file": coverFile})
}

// handleSearchOnline looks a title up in the online sources: the editions found, each with an ISBN to pick from.
func (s *Server) handleSearchOnline(w http.ResponseWriter, r *http.Request, _ store.User) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" || len(q) > 200 {
		fail(w, badRequest("query_invalid", "Type a title to search for."))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": lookup.Search(r.Context(), s.providers, q)})
}

// findCover stores the best cover found for the book and returns its file name ("" when there is none).
func (s *Server) findCover(r *http.Request, m lookup.Metadata) string {
	if s.covers == nil {
		return ""
	}
	name, from, err := s.covers.Find(r.Context(), lookup.CoverCandidates(m))
	if err != nil {
		return ""
	}
	log.Printf("cover for %s found at %s", m.ISBN13, urlHost(from))
	return name
}

// handleSearchCover looks for a cover by ISBN (for a book that has none, or a wrong one): it asks the metadata
// sources first, since the BnF image is reached through its record, then falls back to the ISBN-only sources.
func (s *Server) handleSearchCover(w http.ResponseWriter, r *http.Request, _ store.User) {
	isbn := normalizeISBN(r.URL.Query().Get("isbn"))
	if isbn == "" {
		fail(w, badRequest("isbn_invalid", "This ISBN is not valid. Check the digits and try again."))
		return
	}
	m, err := lookup.Find(r.Context(), s.providers, isbn)
	if err != nil {
		m = lookup.Metadata{ISBN13: isbn} // unknown to every source: the ISBN-only sources can still have an image
	}
	name := s.findCover(r, m)
	if name == "" {
		writeJSON(w, http.StatusNotFound, map[string]string{"code": "cover_not_found", "error": "No source has a cover for this ISBN."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"cover_file": name})
}

// handleUploadCover stores an uploaded image (raw request body) as the cover of a book.
func (s *Server) handleUploadCover(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, err := pathID(r)
	if err != nil {
		fail(w, err)
		return
	}
	if s.covers == nil {
		fail(w, apiError{http.StatusServiceUnavailable, "internal", "Covers are not enabled."})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxCoverBytes+1)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		fail(w, apiError{http.StatusRequestEntityTooLarge, "cover_too_large", "The image is too large (5 MB maximum)."})
		return
	}
	old, _ := s.store.GetBook(id) // unknown book: SetCover reports it below
	name, err := s.covers.Save(data)
	switch {
	case errors.Is(err, ErrCoverTooLarge):
		err = apiError{http.StatusRequestEntityTooLarge, "cover_too_large", "The image is too large (5 MB maximum)."}
	case errors.Is(err, ErrCoverNotImage):
		err = badRequest("cover_invalid", "The cover must be a JPEG, PNG or WebP image.")
	}
	if err == nil {
		err = s.store.SetCover(id, name)
	}
	if err != nil {
		s.removeCoverIfUnused(name)
		fail(w, err)
		return
	}
	if old.CoverFile != name {
		s.removeCoverIfUnused(old.CoverFile)
	}
	b, err := s.store.GetBook(id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleDeleteCover(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, err := pathID(r)
	var old store.Book
	if err == nil {
		old, err = s.store.GetBook(id)
	}
	if err == nil {
		err = s.store.SetCover(id, "")
	}
	if err != nil {
		fail(w, err)
		return
	}
	s.removeCoverIfUnused(old.CoverFile)
	w.WriteHeader(http.StatusNoContent)
}
