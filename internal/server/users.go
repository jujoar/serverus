package server

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"serverus/internal/auth"
	"serverus/internal/db"
)

// Upper bounds keep anonymous input, and the hashing of it, small.
const (
	maxUsernameRunes = 32
	minPasswordBytes = 8
	maxPasswordBytes = 128
)

// userView is the public form of db.User; it never carries the password hash.
type userView struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

func viewUser(u db.User) userView {
	return userView{ID: u.ID, Username: u.Username, Role: u.Role, Active: u.Active, CreatedAt: u.CreatedAt}
}

// validCredentials writes a 400 and returns false for an unacceptable new
// account. The username must already be trimmed.
func validCredentials(w http.ResponseWriter, username, password string) bool {
	switch {
	case username == "":
		writeError(w, http.StatusBadRequest, "username is required")
	case utf8.RuneCountInString(username) > maxUsernameRunes:
		writeError(w, http.StatusBadRequest, "username must have at most 32 characters")
	case strings.ContainsFunc(username, unicode.IsControl):
		writeError(w, http.StatusBadRequest, "username must not contain control characters")
	case len(password) < minPasswordBytes:
		writeError(w, http.StatusBadRequest, "password must have at least 8 bytes")
	case len(password) > maxPasswordBytes:
		writeError(w, http.StatusBadRequest, "password must have at most 128 bytes")
	default:
		return true
	}
	return false
}

func (s *server) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.store.ListUsers(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	out := make([]userView, 0, len(users))
	for _, u := range users {
		out = append(out, viewUser(u))
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": out})
}

func (s *server) createUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if !validRole(req.Role) {
		writeError(w, http.StatusBadRequest, "role must be admin or user")
		return
	}
	if !validCredentials(w, req.Username, req.Password) {
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		internalError(w, err)
		return
	}
	u, err := s.store.CreateUser(r.Context(), req.Username, hash, req.Role)
	switch {
	case errors.Is(err, db.ErrUsernameTaken):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		internalError(w, err)
	default:
		writeJSON(w, http.StatusCreated, viewUser(u))
	}
}
