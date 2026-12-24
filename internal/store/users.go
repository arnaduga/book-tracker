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
	// Theme is the user's theme override ("light" or "dark"); empty means follow the system.
	Theme string `json:"theme"`
	// IsAdmin is set from the identity provider's groups at each sign-in.
	IsAdmin bool `json:"is_admin"`
	// ShareReads says whether other readers can see this user's reads and statistics.
	ShareReads bool `json:"share_reads"`
	// SessionExpires is when the session this user was resolved from ends (set by UserBySession only).
	SessionExpires time.Time `json:"-"`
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
	var em, lang, theme sql.NullString
	err = s.DB.QueryRow(`SELECT id, name, email, language, theme, is_admin, share_reads FROM users WHERE oidc_sub = ?`, sub).Scan(&u.ID, &u.Name, &em, &lang, &theme, &u.IsAdmin, &u.ShareReads)
	u.Email, u.Language, u.Theme = em.String, lang.String, theme.String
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
	var em, lang, theme sql.NullString
	var expires string
	err := s.DB.QueryRow(`
		SELECT u.id, u.name, u.email, u.language, u.theme, u.is_admin, u.share_reads, s.expires_at FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > ?`,
		hashToken(token), time.Now().UTC().Format(time.RFC3339)).Scan(&u.ID, &u.Name, &em, &lang, &theme, &u.IsAdmin, &u.ShareReads, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNoSession
	}
	u.SessionExpires, _ = time.Parse(time.RFC3339, expires)
	u.Email, u.Language, u.Theme = em.String, lang.String, theme.String
	return u, err
}

// SetShareReads stores whether the user's reads are visible to other readers.
func (s *Store) SetShareReads(userID int64, share bool) error {
	_, err := s.DB.Exec(`UPDATE users SET share_reads = ? WHERE id = ?`, share, userID)
	return err
}

// SetTheme stores the user's theme override ("light", "dark", or "" to follow the system).
func (s *Store) SetTheme(userID int64, theme string) error {
	_, err := s.DB.Exec(`UPDATE users SET theme = NULLIF(?, '') WHERE id = ?`, theme, userID)
	return err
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

// PurgeExpiredSessions deletes sessions and pending logins past their expiry.
func (s *Store) PurgeExpiredSessions() error {
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := s.DB.Exec(`DELETE FROM login_states WHERE expires_at <= ?`, now); err != nil {
		return err
	}
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, now)
	return err
}

// SaveLoginState remembers an in-flight OIDC login for ttl.
func (s *Store) SaveLoginState(state, verifier, nonce string, ttl time.Duration) error {
	_, err := s.DB.Exec(`INSERT INTO login_states (state, verifier, nonce, expires_at) VALUES (?, ?, ?, ?)`,
		state, verifier, nonce, time.Now().UTC().Add(ttl).Format(time.RFC3339))
	return err
}

// TakeLoginState returns and deletes the login state (single use). ErrNotFound if unknown or expired.
func (s *Store) TakeLoginState(state string) (verifier, nonce string, err error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback()
	var expires string
	err = tx.QueryRow(`SELECT verifier, nonce, expires_at FROM login_states WHERE state = ?`, state).Scan(&verifier, &nonce, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", ErrNotFound
	}
	if err != nil {
		return "", "", err
	}
	if _, err := tx.Exec(`DELETE FROM login_states WHERE state = ?`, state); err != nil {
		return "", "", err
	}
	if err := tx.Commit(); err != nil {
		return "", "", err
	}
	if expires <= time.Now().UTC().Format(time.RFC3339) {
		return "", "", ErrNotFound
	}
	return verifier, nonce, nil
}

// ErrNoSession means the session token is missing, unknown or expired.
var ErrNoSession = errors.New("no valid session")
