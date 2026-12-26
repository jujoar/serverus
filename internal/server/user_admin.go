package server

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"serverus/internal/auth"
	"serverus/internal/db"
)

func userID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("userId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return 0, false
	}
	return id, true
}

// userError maps the errors of changing or deleting a user.
func userError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeError(w, http.StatusNotFound, "user not found")
	case errors.Is(err, db.ErrLastAdmin):
		writeError(w, http.StatusBadRequest, db.ErrLastAdmin.Error())
	default:
		internalError(w, err)
	}
}

func (s *server) updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(w, r)
	if !ok {
		return
	}
	var req struct {
		Active *bool   `json:"active"`
		Role   *string `json:"role"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Active == nil && req.Role == nil {
		writeError(w, http.StatusBadRequest, "active or role is required")
		return
	}
	if req.Role != nil && !validRole(*req.Role) {
		writeError(w, http.StatusBadRequest, "role must be admin or user")
		return
	}
	if self, _ := auth.UserFromContext(r.Context()); self.ID == id {
		if req.Active != nil && !*req.Active {
			writeError(w, http.StatusBadRequest, "you cannot deactivate your own account")
			return
		}
		if req.Role != nil && *req.Role != db.RoleAdmin {
			writeError(w, http.StatusBadRequest, "you cannot demote your own account")
			return
		}
	}
	// Role first: once demoted, a deactivation cannot hit the last-admin guard.
	if req.Role != nil {
		if err := s.store.UpdateUserRole(r.Context(), id, *req.Role); err != nil {
			userError(w, err)
			return
		}
	}
	if req.Active != nil {
		if err := s.store.SetUserActive(r.Context(), id, *req.Active); err != nil {
			userError(w, err)
			return
		}
	}
	u, _, err := s.store.GetUserByID(r.Context(), id)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, viewUser(u))
}

func (s *server) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(w, r)
	if !ok {
		return
	}
	self, _ := auth.UserFromContext(r.Context())
	if self.ID == id {
		writeError(w, http.StatusBadRequest, "you cannot delete your own account")
		return
	}
	if err := s.store.DeleteUser(r.Context(), id); err != nil {
		userError(w, err)
		return
	}
	slog.Info("user deleted", "user_id", id, "by", self.ID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
