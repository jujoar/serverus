package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"serverus/internal/auth"
	"serverus/internal/db"
)

// accountView is the public form of db.AccountRequest; it never carries the hash.
type accountView struct {
	ID            string    `json:"id"`
	Username      string    `json:"username"`
	RequestedRole string    `json:"requested_role"`
	AssignedRole  string    `json:"assigned_role,omitempty"`
	Status        string    `json:"status"`
	ReviewedBy    *int64    `json:"reviewed_by,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func viewAccount(a db.AccountRequest) accountView {
	return accountView{ID: a.ID, Username: a.Username, RequestedRole: a.RequestedRole,
		AssignedRole: a.AssignedRole, Status: a.Status, ReviewedBy: a.ReviewedBy,
		CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt}
}

func validRole(role string) bool { return role == db.RoleAdmin || role == db.RoleUser }

// accountError maps the errors of creating or reviewing a request.
func accountError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeError(w, http.StatusNotFound, "account request not found")
	case errors.Is(err, db.ErrUsernameTaken):
		writeError(w, http.StatusConflict, db.ErrUsernameTaken.Error())
	case errors.Is(err, db.ErrAccountReviewed):
		writeError(w, http.StatusConflict, db.ErrAccountReviewed.Error())
	case errors.Is(err, db.ErrNoPassword), errors.Is(err, db.ErrNotApproved), errors.Is(err, db.ErrRevokeSelf),
		errors.Is(err, db.ErrRevokeAdmin), errors.Is(err, db.ErrLastAdmin):
		writeError(w, http.StatusConflict, errors.Unwrap(err).Error())
	case errors.Is(err, db.ErrTooManyRequests):
		writeError(w, http.StatusTooManyRequests, db.ErrTooManyRequests.Error())
	default:
		internalError(w, err)
	}
}

func (s *server) register(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) || !s.ready(w, r) {
		return
	}
	var req struct {
		Username      string `json:"username"`
		Password      string `json:"password"`
		RequestedRole string `json:"requested_role"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if !validRole(req.RequestedRole) {
		writeError(w, http.StatusBadRequest, "requested_role must be admin or user")
		return
	}
	if !validCredentials(w, req.Username, req.Password) {
		return
	}
	// Checked here too so that a full queue costs no password hashing.
	pending, err := s.store.CountPendingAccountRequests(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	if pending >= db.MaxPendingAccountRequests {
		accountError(w, db.ErrTooManyRequests)
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		internalError(w, err)
		return
	}
	a, err := s.store.CreateAccountRequest(r.Context(), req.Username, hash, req.RequestedRole)
	if err != nil {
		accountError(w, err)
		return
	}
	s.notify(r.Context(), db.Notification{TargetRole: db.RoleAdmin, Kind: db.KindAccessRequest,
		Title: "New access request", Body: a.Username + " asks for access (role: " + a.RequestedRole + ").",
		LinkTab: "admin:access", RefID: a.ID})
	writeJSON(w, http.StatusCreated, viewAccount(a))
}

func (s *server) listAccountRequests(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	switch status {
	case "", db.AccountPending, db.AccountApproved, db.AccountDenied:
	default:
		writeError(w, http.StatusBadRequest, "status must be pending, approved or denied")
		return
	}
	limit, ok := queryLimit(w, r)
	if !ok {
		return
	}
	list, err := s.store.ListAccountRequests(r.Context(), status, limit)
	if err != nil {
		internalError(w, err)
		return
	}
	out := make([]accountView, 0, len(list))
	for _, a := range list {
		out = append(out, viewAccount(a))
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": out})
}

func (s *server) approveAccountRequest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Role string `json:"role"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBody))
	if err != nil || (len(body) > 0 && json.Unmarshal(body, &req) != nil) {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	id := r.PathValue("requestId")
	if req.Role == "" {
		pending, found, err := s.store.GetAccountRequest(r.Context(), id)
		if err != nil {
			internalError(w, err)
			return
		}
		if !found {
			accountError(w, sql.ErrNoRows)
			return
		}
		req.Role = pending.RequestedRole
	}
	if !validRole(req.Role) {
		writeError(w, http.StatusBadRequest, "role must be admin or user")
		return
	}
	reviewer, _ := auth.UserFromContext(r.Context())
	a, u, err := s.store.ApproveAccountRequest(r.Context(), id, req.Role, reviewer.ID)
	if err != nil {
		accountError(w, err)
		return
	}
	slog.Info("account request approved", "request_id", a.ID, "user_id", u.ID, "role", u.Role, "reviewer_id", reviewer.ID)
	writeJSON(w, http.StatusOK, map[string]any{"request": viewAccount(a), "user": viewUser(u)})
}

func (s *server) denyAccountRequest(w http.ResponseWriter, r *http.Request) {
	reviewer, _ := auth.UserFromContext(r.Context())
	a, err := s.store.DenyAccountRequest(r.Context(), r.PathValue("requestId"), reviewer.ID)
	if err != nil {
		accountError(w, err)
		return
	}
	slog.Info("account request denied", "request_id", a.ID, "reviewer_id", reviewer.ID)
	writeJSON(w, http.StatusOK, map[string]any{"request": viewAccount(a)})
}

// revokeAccountRequest undoes an approval: the account it created is deleted.
func (s *server) revokeAccountRequest(w http.ResponseWriter, r *http.Request) {
	reviewer, _ := auth.UserFromContext(r.Context())
	a, err := s.store.RevokeAccountRequest(r.Context(), r.PathValue("requestId"), reviewer.ID)
	if err != nil {
		accountError(w, err)
		return
	}
	slog.Info("account request revoked", "request_id", a.ID, "reviewer_id", reviewer.ID)
	writeJSON(w, http.StatusOK, map[string]any{"request": viewAccount(a)})
}
