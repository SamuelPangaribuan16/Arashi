package api

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/crypto/bcrypt"

	"go.bfi.io/bfitech/hare/store"
)

// UserItem is one account in the admin list.
type UserItem struct {
	ID         int       `json:"id"`
	Username   string    `json:"username"`
	Role       string    `json:"role"`
	MustChange bool      `json:"must_change"`
	CreatedAt  time.Time `json:"created_at"`
}

// admin lets only administrators through.
func (s *Server) admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.require(w, r)
		if !ok {
			return
		}
		if u.Role != store.RoleAdmin || u.MustChange {
			writeError(w, http.StatusForbidden, "khusus admin")
			return
		}
		next(w, r)
	}
}

func (s *Server) users(w http.ResponseWriter, r *http.Request) {
	us, err := s.Auth.ListUsers(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	items := make([]UserItem, 0, len(us))
	for _, u := range us {
		items = append(items, UserItem{
			u.ID, u.Username, u.Role, u.MustChange,
			u.CreatedAt.UTC(),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

// target reads the {id} of another account. On failure it has
// already answered, and ok is false.
func (s *Server) target(
	w http.ResponseWriter, r *http.Request,
) (id int, ok bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "pengguna tidak ada")
		return 0, false
	}
	me, ok := s.require(w, r)
	if !ok {
		return 0, false
	}
	if me.ID == id {
		writeError(w, http.StatusBadRequest,
			"tidak bisa untuk akun sendiri")
		return 0, false
	}
	return id, true
}

// done reports the outcome of changing an account.
func done(w http.ResponseWriter, err error) bool {
	if errors.Is(err, store.ErrNoUser) {
		writeError(w, http.StatusNotFound, "pengguna tidak ada")
		return false
	}
	if err != nil {
		fail(w, err)
		return false
	}
	return true
}

// resetPassword gives an account a temporary password, shown once.
func (s *Server) resetPassword(
	w http.ResponseWriter, r *http.Request,
) {
	// JSON forces a CORS preflight, so other origins cannot post.
	if !isJSON(w, r) {
		return
	}
	id, ok := s.target(w, r)
	if !ok {
		return
	}
	raw := make([]byte, 12)
	if _, err := rand.Read(raw); err != nil {
		fail(w, err)
		return
	}
	temp := base64.RawURLEncoding.EncodeToString(raw)
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(temp), bcrypt.DefaultCost)
	if err != nil {
		fail(w, err)
		return
	}
	err = s.Auth.SetPassword(r.Context(), id, string(hash), true)
	if done(w, err) {
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK,
			map[string]string{"password": temp})
	}
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := s.target(w, r)
	if !ok {
		return
	}
	if done(w, s.Auth.DeleteUser(r.Context(), id)) {
		w.WriteHeader(http.StatusNoContent)
	}
}
