package store

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAdmin tests roles, password replacement and deletion.
func TestAdmin(t *testing.T) {
	s, ctx := newTestStore(t)
	u, err := s.CreateUser(ctx, "budi", "old")
	require.NoError(t, err)
	assert.Equal(t, RoleUser, u.Role)
	_, err = s.CreateUser(ctx, "ani", "h")
	require.NoError(t, err)

	require.NoError(t, s.SetRole(ctx, "budi", RoleAdmin))
	assert.ErrorIs(t, s.SetRole(ctx, "nobody", RoleAdmin), ErrNoUser)
	assert.Error(t, s.SetRole(ctx, "budi", "root"))

	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	tok := []byte("token-hash")
	require.NoError(t, s.CreateSession(
		ctx, u.ID, tok, now.Add(time.Hour)))
	got, err := s.SessionUser(ctx, tok, now)
	require.NoError(t, err)
	assert.Equal(t, RoleAdmin, got.Role)

	require.NoError(t, s.SetPassword(ctx, u.ID, "new", true))
	_, err = s.SessionUser(ctx, tok, now)
	assert.ErrorIs(t, err, ErrNoSession)
	got, err = s.UserByName(ctx, "budi")
	require.NoError(t, err)
	assert.Equal(t, "new", got.PasswordHash)
	assert.True(t, got.MustChange)

	all, err := s.ListUsers(ctx)
	require.NoError(t, err)
	require.Len(t, all, 2)
	assert.Equal(t, "ani", all[0].Username)
	assert.Empty(t, all[0].PasswordHash)

	require.NoError(t, s.DeleteUser(ctx, u.ID))
	assert.ErrorIs(t, s.DeleteUser(ctx, u.ID), ErrNoUser)
	assert.ErrorIs(t,
		s.SetPassword(ctx, u.ID, "x", false), ErrNoUser)
}
