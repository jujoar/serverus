package server

import (
	"net/http"

	"serverus/internal/auth"
)

// changePassword lets the logged-in user replace their own password. A wrong
// current password is a 400, because clients treat 401 as an expired session.
func (s *server) changePassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	user, _ := auth.UserFromContext(r.Context())
	if !auth.VerifyPassword(req.CurrentPassword, user.PasswordHash) {
		writeError(w, http.StatusBadRequest, "current password is incorrect")
		return
	}
	if err := auth.ValidatePassword(req.NewPassword); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		internalError(w, err)
		return
	}
	if err := s.store.ChangeUserPassword(r.Context(), user.ID, hash, auth.HashToken(sessionToken(r))); err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
