package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// Errors returned by the user and session methods.
var (
	ErrUserExists = errors.New("store: username already taken")
	ErrNoUser     = errors.New("store: no such user")
	ErrNoSession  = errors.New("store: no valid session")
)

// uniqueViolation is the PostgreSQL error code for a duplicate key.
const uniqueViolation = "23505"

// Account roles.
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

// User is an account. Username is always lower case.
type User struct {
	ID           int
	Username     string
	PasswordHash string
	CreatedAt    time.Time
	Role         string
	MustChange   bool
}

// CreateUser adds an account. The password must already be hashed.
// It returns ErrUserExists when the username is taken.
func (s *Store) CreateUser(
	ctx context.Context, username, hash string,
) (User, error) {
	u := User{Username: username, PasswordHash: hash}
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO users (username, password_hash)
		VALUES ($1, $2) RETURNING id, created_at, role`,
		username, hash).Scan(&u.ID, &u.CreatedAt, &u.Role)
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == uniqueViolation {
		return User{}, ErrUserExists
	}
	return u, err
}

// UserByName finds an account, or returns ErrNoUser.
func (s *Store) UserByName(
	ctx context.Context, username string,
) (User, error) {
	u := User{Username: username}
	err := s.db.QueryRowContext(ctx, `
		SELECT id, password_hash, created_at, role, must_change
		FROM users WHERE username = $1`, username,
	).Scan(&u.ID, &u.PasswordHash, &u.CreatedAt,
		&u.Role, &u.MustChange)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNoUser
	}
	return u, err
}

// CreateSession stores the hash of a session token.
func (s *Store) CreateSession(
	ctx context.Context, userID int, tokenHash []byte,
	expires time.Time,
) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES ($1, $2, $3)`, tokenHash, userID, expires)
	return err
}

// SessionUser returns the owner of a session that has not expired,
// or ErrNoSession.
func (s *Store) SessionUser(
	ctx context.Context, tokenHash []byte, now time.Time,
) (User, error) {
	var u User
	err := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.username, u.password_hash, u.created_at,
			u.role, u.must_change
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > $2`,
		tokenHash, now,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt,
		&u.Role, &u.MustChange)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNoSession
	}
	return u, err
}

// DeleteSession ends one session. A missing session is not an error.
func (s *Store) DeleteSession(
	ctx context.Context, tokenHash []byte,
) error {
	_, err := s.db.ExecContext(ctx,
		`DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

// PurgeSessions removes expired sessions and returns how many.
func (s *Store) PurgeSessions(
	ctx context.Context, now time.Time,
) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		`DELETE FROM sessions WHERE expires_at <= $1`, now)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// oneUser turns "no row changed" into ErrNoUser.
func oneUser(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return ErrNoUser
	}
	return err
}
