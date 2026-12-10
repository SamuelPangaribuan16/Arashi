package store

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUsers tests account creation and lookup.
func TestUsers(t *testing.T) {
	s, ctx := newTestStore(t)

	u, err := s.CreateUser(ctx, "sam", "hash1")
	require.NoError(t, err)
	assert.NotZero(t, u.ID)

	_, err = s.CreateUser(ctx, "sam", "hash2")
	assert.ErrorIs(t, err, ErrUserExists)

	got, err := s.UserByName(ctx, "sam")
	require.NoError(t, err)
	assert.Equal(t, "hash1", got.PasswordHash)

	_, err = s.UserByName(ctx, "nobody")
	assert.ErrorIs(t, err, ErrNoUser)
}

// TestUsernameLowerCase tests that the database refuses upper case.
func TestUsernameLowerCase(t *testing.T) {
	s, ctx := newTestStore(t)
	_, err := s.CreateUser(ctx, "Sam", "h")
	assert.Error(t, err)
}

// TestSessions tests session lookup, expiry, logout and purge.
func TestSessions(t *testing.T) {
	s, ctx := newTestStore(t)
	u, err := s.CreateUser(ctx, "sam", "h")
	require.NoError(t, err)

	now := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	live := []byte("live-token-hash")
	old := []byte("old-token-hash")
	require.NoError(t, s.CreateSession(
		ctx, u.ID, live, now.Add(time.Hour)))
	require.NoError(t, s.CreateSession(
		ctx, u.ID, old, now.Add(-time.Hour)))

	got, err := s.SessionUser(ctx, live, now)
	require.NoError(t, err)
	assert.Equal(t, "sam", got.Username)

	_, err = s.SessionUser(ctx, old, now)
	assert.ErrorIs(t, err, ErrNoSession)
	_, err = s.SessionUser(ctx, []byte("unknown"), now)
	assert.ErrorIs(t, err, ErrNoSession)

	n, err := s.PurgeSessions(ctx, now)
	require.NoError(t, err)
	assert.Equal(t, int64(1), n)

	require.NoError(t, s.DeleteSession(ctx, live))
	require.NoError(t, s.DeleteSession(ctx, live))
	_, err = s.SessionUser(ctx, live, now)
	assert.ErrorIs(t, err, ErrNoSession)
}
