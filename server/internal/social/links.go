package social

// links.go is ADR 0213 slice 7 (#3313): a person's friend link. Anyone
// who holds it can send its owner a friend request without having shared
// a table. The link's token is shown once, when it is made; the table
// keeps its SHA-256 (friend_codes, migration 0048). Making a new link
// replaces the old one, which stops working at once.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"
)

// ErrNoLink is an unknown, replaced or turned-off friend link.
var ErrNoLink = errors.New("social: no such friend link")

// linkTokenBytes is the link token's entropy, as a pod link's.
const linkTokenBytes = 16

// LinkHash is what friend_codes.code_hash keeps for a token.
func LinkHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// MintLink makes (or replaces) user's friend link and returns its token,
// which is never stored, and when it was made.
func (s *Store) MintLink(ctx context.Context, user string) (string, time.Time, error) {
	b := make([]byte, linkTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	now := s.now()
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO friend_codes (user_id, code_hash, created_at) VALUES (?, ?, ?)
		 ON CONFLICT (user_id) DO UPDATE SET code_hash = excluded.code_hash, created_at = excluded.created_at`,
		user, LinkHash(token), ms(now)); err != nil {
		return "", time.Time{}, err
	}
	return token, fromMS(ms(now)), nil
}

// ClearLink turns user's friend link off. Idempotent.
func (s *Store) ClearLink(ctx context.Context, user string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM friend_codes WHERE user_id = ?`, user)
	return err
}

// LinkMade is when user made their live friend link, and false for none.
func (s *Store) LinkMade(ctx context.Context, user string) (time.Time, bool, error) {
	var at int64
	err := s.db.QueryRowContext(ctx, `SELECT created_at FROM friend_codes WHERE user_id = ?`, user).Scan(&at)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	return fromMS(at), true, nil
}

// LinkOwner is the person a friend link belongs to: ErrNoLink for a
// token that is nobody's, and for a deleted account.
func (s *Store) LinkOwner(ctx context.Context, token string) (string, error) {
	if token == "" {
		return "", ErrNoLink
	}
	var owner string
	err := s.db.QueryRowContext(ctx,
		`SELECT c.user_id FROM friend_codes c JOIN users u ON u.id = c.user_id AND u.deleted_at IS NULL
		 WHERE c.code_hash = ?`, LinkHash(token)).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoLink
	}
	return owner, err
}
