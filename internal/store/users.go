package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"
)

// User is an authenticated person. Identity comes from the OIDC provider (sub claim).
type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	// Language is the user's UI language override ("fr" or "en"); empty means follow the browser.
	Language string `json:"language"`
}

// UpsertUser creates the user on first login and refreshes name/email afterwards.
func (s *Store) UpsertUser(sub, name, email string) (User, error) {
	_, err := s.DB.Exec(`
		INSERT INTO users (oidc_sub, name, email) VALUES (?, ?, NULLIF(?, ''))
		ON CONFLICT(oidc_sub) DO UPDATE SET name = excluded.name, email = excluded.email`,
		sub, name, email)
	if err != nil {
		return User{}, err
	}
	var u User
	var em, lang sql.NullString
	err = s.DB.QueryRow(`SELECT id, name, email, language FROM users WHERE oidc_sub = ?`, sub).Scan(&u.ID, &u.Name, &em, &lang)
	u.Email, u.Language = em.String, lang.String
	return u, err
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// CreateSession returns a new random session token (to put in a cookie). Only its hash is stored.
func (s *Store) CreateSession(userID int64, ttl time.Duration) (string, time.Time, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	expires := time.Now().UTC().Add(ttl)
	_, err := s.DB.Exec(`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)`,
		hashToken(token), userID, expires.Format(time.RFC3339))
	return token, expires, err
}

// UserBySession resolves a session token to its user. It returns ErrNoSession if the
// token is unknown or expired.
func (s *Store) UserBySession(token string) (User, error) {
	var u User
	var em, lang sql.NullString
	err := s.DB.QueryRow(`
		SELECT u.id, u.name, u.email, u.language FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > ?`,
		hashToken(token), time.Now().UTC().Format(time.RFC3339)).Scan(&u.ID, &u.Name, &em, &lang)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNoSession
	}
	u.Email, u.Language = em.String, lang.String
	return u, err
}

// SetLanguage stores the user's UI language override ("fr", "en", or "" to follow the browser).
func (s *Store) SetLanguage(userID int64, language string) error {
	_, err := s.DB.Exec(`UPDATE users SET language = NULLIF(?, '') WHERE id = ?`, language, userID)
	return err
}

// DeleteSession removes a session (logout).
func (s *Store) DeleteSession(token string) error {
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE token_hash = ?`, hashToken(token))
	return err
}

// PurgeExpiredSessions deletes sessions past their expiry.
func (s *Store) PurgeExpiredSessions() error {
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, time.Now().UTC().Format(time.RFC3339))
	return err
}

// ErrNoSession means the session token is missing, unknown or expired.
var ErrNoSession = errors.New("no valid session")
