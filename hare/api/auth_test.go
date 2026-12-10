package api

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.bfi.io/bfitech/hare/store"
)

// goodToken is a session that newFakeAccounts already knows.
const goodToken = "good-token"

type fakeAccounts struct {
	users    map[string]store.User
	sessions map[string]int // token hash -> user id
	nextID   int
}

func newFakeAccounts() *fakeAccounts {
	f := &fakeAccounts{
		users:    map[string]store.User{},
		sessions: map[string]int{},
		nextID:   1,
	}
	u, _ := f.CreateUser(context.Background(), "sam", "x")
	f.sessions[string(hashToken(goodToken))] = u.ID
	return f
}

func (f *fakeAccounts) CreateUser(
	_ context.Context, username, hash string,
) (store.User, error) {
	if _, ok := f.users[username]; ok {
		return store.User{}, store.ErrUserExists
	}
	u := store.User{
		ID: f.nextID, Username: username, PasswordHash: hash,
	}
	f.nextID++
	f.users[username] = u
	return u, nil
}

func (f *fakeAccounts) UserByName(
	_ context.Context, username string,
) (store.User, error) {
	u, ok := f.users[username]
	if !ok {
		return store.User{}, store.ErrNoUser
	}
	return u, nil
}

func (f *fakeAccounts) CreateSession(
	_ context.Context, userID int, tokenHash []byte, _ time.Time,
) error {
	f.sessions[string(tokenHash)] = userID
	return nil
}

func (f *fakeAccounts) SessionUser(
	_ context.Context, tokenHash []byte, _ time.Time,
) (store.User, error) {
	id, ok := f.sessions[string(tokenHash)]
	if !ok {
		return store.User{}, store.ErrNoSession
	}
	for _, u := range f.users {
		if u.ID == id {
			return u, nil
		}
	}
	return store.User{}, store.ErrNoSession
}

func (f *fakeAccounts) DeleteSession(
	_ context.Context, tokenHash []byte,
) error {
	delete(f.sessions, string(tokenHash))
	return nil
}

func post(
	srv *Server, path, body string, cookies ...*http.Cookie,
) *httptest.ResponseRecorder {
	req := httptest.NewRequest(
		http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func newAuthServer() (*Server, *fakeAccounts) {
	acc := newFakeAccounts()
	return New(fakeReader{}, acc), acc
}

func sessionCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == cookieName {
			return c
		}
	}
	return nil
}

const newUser = `{"username":"Budi","password":"correct-horse"}`

// TestRegister tests that registering logs the new user in.
func TestRegister(t *testing.T) {
	srv, acc := newAuthServer()
	rec := post(srv, "/api/v1/auth/register", newUser)
	require.Equal(t, http.StatusCreated, rec.Code)
	assert.Contains(t, rec.Body.String(), `"username":"budi"`)

	c := sessionCookie(rec)
	require.NotNil(t, c)
	assert.True(t, c.HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, c.SameSite)

	u := acc.users["budi"]
	assert.NotEqual(t, "correct-horse", u.PasswordHash)
	assert.True(t, strings.HasPrefix(u.PasswordHash, "$2"))
	assert.NotContains(t, acc.sessions, c.Value,
		"only the hash of the token may be stored")
}

// TestRegisterRejects tests validation and duplicate usernames.
func TestRegisterRejects(t *testing.T) {
	cases := map[string]struct {
		body string
		code int
	}{
		"short name": {`{"username":"ab","password":"correct-horse"}`,
			http.StatusBadRequest},
		"bad chars": {`{"username":"a b!","password":"correct-horse"}`,
			http.StatusBadRequest},
		"short password": {`{"username":"budi","password":"short"}`,
			http.StatusBadRequest},
		"long password": {`{"username":"budi","password":"` +
			strings.Repeat("x", 73) + `"}`, http.StatusBadRequest},
		"taken": {`{"username":"SAM","password":"correct-horse"}`,
			http.StatusConflict},
		"unknown field": {
			`{"username":"budi","password":"correct-horse","a":1}`,
			http.StatusBadRequest},
		"not json": {`username=budi`, http.StatusBadRequest},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv, _ := newAuthServer()
			rec := post(srv, "/api/v1/auth/register", tc.body)
			assert.Equal(t, tc.code, rec.Code)
			assert.Nil(t, sessionCookie(rec))
		})
	}
}

// TestContentType tests that form posts are refused.
func TestContentType(t *testing.T) {
	srv, _ := newAuthServer()
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/auth/login", strings.NewReader(newUser))
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	assert.Equal(t, http.StatusUnsupportedMediaType, rec.Code)
}

// TestLogin tests right and wrong credentials.
func TestLogin(t *testing.T) {
	srv, _ := newAuthServer()
	require.Equal(t, http.StatusCreated,
		post(srv, "/api/v1/auth/register", newUser).Code)

	rec := post(srv, "/api/v1/auth/login", newUser)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.NotNil(t, sessionCookie(rec))

	bad := `{"username":"budi","password":"wrong-password"}`
	rec = post(srv, "/api/v1/auth/login", bad)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Nil(t, sessionCookie(rec))

	ghost := `{"username":"ghost","password":"correct-horse"}`
	rec2 := post(srv, "/api/v1/auth/login", ghost)
	assert.Equal(t, http.StatusUnauthorized, rec2.Code)
	assert.Equal(t, rec.Body.String(), rec2.Body.String(),
		"unknown user and wrong password must look the same")
}

// TestMeAndLogout tests the session lifecycle.
func TestMeAndLogout(t *testing.T) {
	srv, _ := newAuthServer()
	cookie := &http.Cookie{Name: cookieName, Value: goodToken}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"username":"sam"`)

	rec = post(srv, "/api/v1/auth/logout", "", cookie)
	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Equal(t, -1, sessionCookie(rec).MaxAge)

	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

// TestProtected tests that weather data needs a session.
func TestProtected(t *testing.T) {
	srv, _ := newAuthServer()
	paths := []string{
		"/api/v1/provinces", "/api/v1/provinces/31/cities",
		"/api/v1/auth/me",
	}
	for _, p := range paths {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, p)

		req.AddCookie(&http.Cookie{Name: cookieName, Value: "forged"})
		rec = httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, p)
	}
}

// TestRateLimit tests that repeated attempts are slowed down.
func TestRateLimit(t *testing.T) {
	srv, _ := newAuthServer()
	body := `{"username":"sam","password":"wrong-password"}`
	for i := 0; i < 10; i++ {
		rec := post(srv, "/api/v1/auth/login", body)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	}
	rec := post(srv, "/api/v1/auth/login", body)
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
}

// TestLimiterWindow tests that old hits are forgotten.
func TestLimiterWindow(t *testing.T) {
	l := newLimiter(2, time.Minute)
	t0 := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	assert.True(t, l.allow("a", t0))
	assert.True(t, l.allow("a", t0))
	assert.False(t, l.allow("a", t0.Add(time.Second)))
	assert.True(t, l.allow("b", t0), "keys are independent")
	assert.True(t, l.allow("a", t0.Add(2*time.Minute)))
}

// TestPreflight tests that CORS preflight carries credentials.
func TestPreflight(t *testing.T) {
	srv, _ := newAuthServer()
	req := httptest.NewRequest(http.MethodOptions,
		"/api/v1/auth/login", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNoContent, rec.Code)
	h := rec.Header()
	assert.Equal(t, "http://localhost:5173",
		h.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", h.Get("Access-Control-Allow-Credentials"))
	assert.Contains(t, h.Get("Access-Control-Allow-Headers"),
		"Content-Type")
}
