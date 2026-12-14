package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"go.bfi.io/bfitech/hare/store"
)

const (
	cookieName = "arashi_session"
	sessionTTL = 7 * 24 * time.Hour
	maxBody    = 4 << 10 // login bodies are tiny
)

// Username and password rules. bcrypt only reads 72 bytes.
const (
	minUser = 3
	maxUser = 32
	minPass = 8
	maxPass = 72
)

var userRE = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]*$`)

// dummyHash is compared against when a username does not exist, so
// that a missing user costs as much time as a wrong password.
var dummyHash, _ = bcrypt.GenerateFromPassword(
	[]byte("not-a-real-password"), bcrypt.DefaultCost)

// Accounts is the part of store.Store that login needs.
type Accounts interface {
	CreateUser(
		ctx context.Context, username, hash string,
	) (store.User, error)
	UserByName(
		ctx context.Context, username string,
	) (store.User, error)
	CreateSession(
		ctx context.Context, userID int, tokenHash []byte,
		expires time.Time,
	) error
	SessionUser(
		ctx context.Context, tokenHash []byte, now time.Time,
	) (store.User, error)
	DeleteSession(ctx context.Context, tokenHash []byte) error
	ListUsers(ctx context.Context) ([]store.User, error)
	SetPassword(
		ctx context.Context, id int, hash string, mustChange bool,
	) error
	DeleteUser(ctx context.Context, id int) error
}

// userBody is what the frontend learns about the logged-in user.
type userBody struct {
	Username   string `json:"username"`
	Role       string `json:"role"`
	MustChange bool   `json:"must_change"`
}

func bodyOf(u store.User) userBody {
	return userBody{u.Username, u.Role, u.MustChange}
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// check returns why the credentials are not acceptable for a new
// account, or an empty string.
func (c credentials) check() string {
	if n := len(c.Username); n < minUser || n > maxUser ||
		!userRE.MatchString(c.Username) {
		return "username 3-32 karakter: huruf kecil, angka, " +
			"titik, garis bawah, atau strip"
	}
	if n := len(c.Password); n < minPass || n > maxPass {
		return "password harus 8-72 karakter"
	}
	return ""
}

// isJSON requires a JSON content type, answering when it is not.
func isJSON(w http.ResponseWriter, r *http.Request) bool {
	mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mt != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType,
			"content-type harus application/json")
		return false
	}
	return true
}

// readJSON applies the rate limit and parses the body into v. On
// failure it has already answered and returns false.
func (s *Server) readJSON(
	w http.ResponseWriter, r *http.Request, v any,
) bool {
	if !s.limit.allow(clientKey(r), s.now()) {
		writeError(w, http.StatusTooManyRequests,
			"terlalu banyak percobaan, coba lagi sebentar")
		return false
	}
	if !isJSON(w, r) {
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "permintaan tidak valid")
		return false
	}
	return true
}

// readCreds parses a username and password.
func (s *Server) readCreds(
	w http.ResponseWriter, r *http.Request,
) (c credentials, ok bool) {
	if !s.readJSON(w, r, &c) {
		return c, false
	}
	c.Username = strings.ToLower(strings.TrimSpace(c.Username))
	return c, true
}

// startSession issues a new session cookie for u.
func (s *Server) startSession(
	w http.ResponseWriter, r *http.Request, u store.User, status int,
) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		fail(w, err)
		return
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	expires := s.now().Add(sessionTTL)
	err := s.Auth.CreateSession(
		r.Context(), u.ID, hashToken(token), expires)
	if err != nil {
		fail(w, err)
		return
	}
	http.SetCookie(w, s.cookie(token, expires))
	writeJSON(w, status, bodyOf(u))
}

func (s *Server) cookie(value string, exp time.Time) *http.Cookie {
	c := &http.Cookie{
		Name: cookieName, Value: value, Path: "/",
		HttpOnly: true, Secure: s.SecureCookie,
		SameSite: http.SameSiteLaxMode,
	}
	if value == "" {
		c.MaxAge = -1
		return c
	}
	c.Expires = exp
	c.MaxAge = int(sessionTTL.Seconds())
	return c
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	c, ok := s.readCreds(w, r)
	if !ok {
		return
	}
	if msg := c.check(); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(c.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(w, err)
		return
	}
	u, err := s.Auth.CreateUser(r.Context(), c.Username, string(hash))
	if errors.Is(err, store.ErrUserExists) {
		writeError(w, http.StatusConflict, "username sudah dipakai")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	s.startSession(w, r, u, http.StatusCreated)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	c, ok := s.readCreds(w, r)
	if !ok {
		return
	}
	u, err := s.Auth.UserByName(r.Context(), c.Username)
	hash := []byte(u.PasswordHash)
	if errors.Is(err, store.ErrNoUser) {
		hash = dummyHash
	} else if err != nil {
		fail(w, err)
		return
	}
	bad := bcrypt.CompareHashAndPassword(hash, []byte(c.Password))
	if bad != nil || err != nil {
		writeError(w, http.StatusUnauthorized,
			"username atau password salah")
		return
	}
	s.startSession(w, r, u, http.StatusOK)
}

// userOf returns the logged-in user, or store.ErrNoSession.
func (s *Server) userOf(r *http.Request) (store.User, error) {
	c, err := r.Cookie(cookieName)
	if err != nil || c.Value == "" {
		return store.User{}, store.ErrNoSession
	}
	return s.Auth.SessionUser(
		r.Context(), hashToken(c.Value), s.now())
}

// require returns the logged-in user. When nobody is, it has
// already answered and ok is false.
func (s *Server) require(
	w http.ResponseWriter, r *http.Request,
) (u store.User, ok bool) {
	u, err := s.userOf(r)
	if errors.Is(err, store.ErrNoSession) {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return u, false
	}
	if err != nil {
		fail(w, err)
		return u, false
	}
	return u, true
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	if u, ok := s.require(w, r); ok {
		writeJSON(w, http.StatusOK, bodyOf(u))
	}
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil && c.Value != "" {
		err := s.Auth.DeleteSession(r.Context(), hashToken(c.Value))
		if err != nil {
			fail(w, err)
			return
		}
	}
	http.SetCookie(w, s.cookie("", time.Time{}))
	w.WriteHeader(http.StatusNoContent)
}

// protect lets only logged-in users with a permanent password
// through.
func (s *Server) protect(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.require(w, r)
		if !ok {
			return
		}
		if u.MustChange {
			writeError(w, http.StatusForbidden, "ganti password dulu")
			return
		}
		next(w, r)
	}
}
