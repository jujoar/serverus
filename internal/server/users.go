package server

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"serverus/internal/auth"
	"serverus/internal/db"
)

const minPasswordLen = 8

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

// validCredentials writes a 400 and returns false for an unacceptable new account.
func validCredentials(w http.ResponseWriter, username, password string) bool {
	switch {
	case username == "":
		writeError(w, http.StatusBadRequest, "username is required")
	case utf8.RuneCountInString(password) < minPasswordLen:
		writeError(w, http.StatusBadRequest, "password must have at least 8 characters")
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
	if req.Role != db.RoleAdmin && req.Role != db.RoleUser {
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

func (s *server) updateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("userId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	var req struct {
		Active *bool `json:"active"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Active == nil {
		writeError(w, http.StatusBadRequest, "active is required")
		return
	}
	if self, _ := auth.UserFromContext(r.Context()); self.ID == id && !*req.Active {
		writeError(w, http.StatusBadRequest, "you cannot deactivate your own account")
		return
	}
	err = s.store.SetUserActive(r.Context(), id, *req.Active)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	u, _, err := s.store.GetUserByID(r.Context(), id)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, viewUser(u))
}
