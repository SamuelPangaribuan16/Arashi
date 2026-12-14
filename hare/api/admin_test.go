package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.bfi.io/bfitech/hare/store"
)

func (f *fakeAccounts) ListUsers(
	_ context.Context,
) ([]store.User, error) {
	var out []store.User
	for _, u := range f.users {
		out = append(out, u)
	}
	return out, nil
}

func (f *fakeAccounts) byID(id int) (string, bool) {
	for name, u := range f.users {
		if u.ID == id {
			return name, true
		}
	}
	return "", false
}

func (f *fakeAccounts) dropSessions(id int) {
	for k, v := range f.sessions {
		if v == id {
			delete(f.sessions, k)
		}
	}
}

func (f *fakeAccounts) SetPassword(
	_ context.Context, id int, hash string, must bool,
) error {
	name, ok := f.byID(id)
	if !ok {
		return store.ErrNoUser
	}
	u := f.users[name]
	u.PasswordHash, u.MustChange = hash, must
	f.users[name] = u
	f.dropSessions(id)
	return nil
}

func (f *fakeAccounts) DeleteUser(_ context.Context, id int) error {
	name, ok := f.byID(id)
	if !ok {
		return store.ErrNoUser
	}
	delete(f.users, name)
	f.dropSessions(id)
	return nil
}

func call(
	srv *Server, method, path string, c *http.Cookie,
) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Content-Type", "application/json")
	if c != nil {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

// adminSetup has admin "sam" and ordinary user "budi".
func adminSetup(t *testing.T) (
	srv *Server, acc *fakeAccounts, admin, budi *http.Cookie,
) {
	srv, acc = newAuthServer()
	u := acc.users["sam"]
	u.Role = store.RoleAdmin
	acc.users["sam"] = u
	rec := post(srv, "/api/v1/auth/register", newUser)
	require.Equal(t, http.StatusCreated, rec.Code)
	admin = &http.Cookie{Name: cookieName, Value: goodToken}
	return srv, acc, admin, sessionCookie(rec)
}

func userPath(acc *fakeAccounts, name string) string {
	return "/api/v1/admin/users/" +
		strconv.Itoa(acc.users[name].ID)
}

// TestAdminOnly tests that others cannot use the admin API.
func TestAdminOnly(t *testing.T) {
	srv, acc, _, budi := adminSetup(t)
	paths := map[string]string{
		"/api/v1/admin/users":              http.MethodGet,
		userPath(acc, "sam") + "/password": http.MethodPost,
		userPath(acc, "sam"):               http.MethodDelete,
	}
	for p, m := range paths {
		rec := call(srv, m, p, budi)
		assert.Equal(t, http.StatusForbidden, rec.Code, p)
		rec = call(srv, m, p, nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, p)
	}
	assert.Contains(t, acc.users, "sam")
}

// TestAdminList tests the list, which never carries hashes.
func TestAdminList(t *testing.T) {
	srv, _, admin, _ := adminSetup(t)
	rec := call(srv, http.MethodGet, "/api/v1/admin/users", admin)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"username":"budi"`)
	assert.NotContains(t, rec.Body.String(), "$2")
}

// TestResetThenChange tests a reset through to a new password.
func TestResetThenChange(t *testing.T) {
	srv, acc, admin, budi := adminSetup(t)
	rec := call(srv, http.MethodPost,
		userPath(acc, "budi")+"/password", admin)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	var body struct{ Password string }
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.Password, 16)

	// old session and old password are gone
	rec = call(srv, http.MethodGet, "/api/v1/provinces", budi)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	rec = post(srv, "/api/v1/auth/login", newUser)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	rec = post(srv, "/api/v1/auth/login",
		`{"username":"budi","password":"`+body.Password+`"}`)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"must_change":true`)
	temp := sessionCookie(rec)
	rec = call(srv, http.MethodGet, "/api/v1/provinces", temp)
	assert.Equal(t, http.StatusForbidden, rec.Code)

	change := func(old, pw string) *httptest.ResponseRecorder {
		return post(srv, "/api/v1/auth/password",
			`{"old_password":"`+old+`","new_password":"`+pw+`"}`,
			temp)
	}
	assert.Equal(t, http.StatusForbidden,
		change("wrong-one", "brand-new-pass").Code)
	assert.Equal(t, http.StatusBadRequest,
		change(body.Password, "short").Code)
	assert.Equal(t, http.StatusBadRequest,
		change(body.Password, body.Password).Code)

	rec = change(body.Password, "brand-new-pass")
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"must_change":false`)
	rec = call(srv, http.MethodGet, "/api/v1/provinces",
		sessionCookie(rec))
	assert.Equal(t, http.StatusOK, rec.Code)
}

// TestDeleteUser tests removal and the own-account guard.
func TestDeleteUser(t *testing.T) {
	srv, acc, admin, budi := adminSetup(t)
	own := userPath(acc, "sam")
	rec := call(srv, http.MethodDelete, own, admin)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	rec = call(srv, http.MethodPost, own+"/password", admin)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	path := userPath(acc, "budi")
	rec = call(srv, http.MethodDelete, path, admin)
	assert.Equal(t, http.StatusNoContent, rec.Code)
	rec = call(srv, http.MethodGet, "/api/v1/auth/me", budi)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	for _, p := range []string{path, "/api/v1/admin/users/x"} {
		rec = call(srv, http.MethodDelete, p, admin)
		assert.Equal(t, http.StatusNotFound, rec.Code, p)
	}
}

// TestResetNeedsJSON tests that a plain form post is refused.
func TestResetNeedsJSON(t *testing.T) {
	srv, acc, admin, _ := adminSetup(t)
	req := httptest.NewRequest(http.MethodPost,
		userPath(acc, "budi")+"/password", nil)
	req.AddCookie(admin)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	assert.Equal(t, http.StatusUnsupportedMediaType, rec.Code)
}
