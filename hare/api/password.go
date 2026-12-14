package api

import (
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

type passwordChange struct {
	Old string `json:"old_password"`
	New string `json:"new_password"`
}

// reject answers why the change is refused and reports true, or
// returns false when it is acceptable.
func (p passwordChange) reject(
	w http.ResponseWriter, hash string,
) bool {
	switch {
	case bcrypt.CompareHashAndPassword(
		[]byte(hash), []byte(p.Old)) != nil:
		writeError(w, http.StatusForbidden, "password lama salah")
	case len(p.New) < minPass || len(p.New) > maxPass:
		writeError(w, http.StatusBadRequest,
			"password harus 8-72 karakter")
	case p.New == p.Old:
		writeError(w, http.StatusBadRequest,
			"password baru harus berbeda")
	default:
		return false
	}
	return true
}

// password changes the caller's own password. Other sessions end and
// the caller gets a new one.
func (s *Server) password(w http.ResponseWriter, r *http.Request) {
	u, ok := s.require(w, r)
	if !ok {
		return
	}
	var p passwordChange
	if !s.readJSON(w, r, &p) || p.reject(w, u.PasswordHash) {
		return
	}
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(p.New), bcrypt.DefaultCost)
	if err != nil {
		fail(w, err)
		return
	}
	err = s.Auth.SetPassword(r.Context(), u.ID, string(hash), false)
	if err != nil {
		fail(w, err)
		return
	}
	u.MustChange = false
	s.startSession(w, r, u, http.StatusOK)
}
