package server

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"serverus/internal/auth"
	"serverus/internal/config"
	"serverus/internal/db"
)

const (
	sessionCookie = "serverus_session"
	sessionTTL    = 7 * 24 * time.Hour
)

// dummyHash is verified for unknown users so that login timing does not reveal them.
var dummyHash = sync.OnceValue(func() string {
	h, _ := auth.HashPassword("dummy password")
	return h
})

// sessionToken reads the bearer header, or else the session cookie.
func sessionToken(r *http.Request) string {
	if header := r.Header.Get("Authorization"); header != "" {
		scheme, token, _ := strings.Cut(header, " ")
		if !strings.EqualFold(scheme, "Bearer") {
			return ""
		}
		return strings.TrimSpace(token)
	}
	if c, err := r.Cookie(sessionCookie); err == nil {
		return c.Value
	}
	return ""
}

// RequireAuth answers 401 unless the request has a live session of an active user.
func (s *server) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var user db.User
		ok := false
		if token := sessionToken(r); token != "" {
			session, found, err := s.store.GetSessionByTokenHash(r.Context(), auth.HashToken(token))
			if err == nil && found {
				user, ok, err = s.store.GetUserByID(r.Context(), session.UserID)
			}
			if err != nil {
				internalError(w, err)
				return
			}
		}
		if !ok || !user.Active {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		next(w, r.WithContext(auth.WithUser(r.Context(), user)))
	}
}

// RequireAdmin is RequireAuth plus a 403 for non-admins.
func (s *server) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return s.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		if u, _ := auth.UserFromContext(r.Context()); u.Role != db.RoleAdmin {
			writeError(w, http.StatusForbidden, "admin role required")
			return
		}
		next(w, r)
	})
}

// readJSON decodes the request body into v, writing the error response on failure.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBody))
	if err != nil || json.Unmarshal(body, v) != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func newCookie(r *http.Request, value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: sessionCookie, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil,
	}
}

// startSession stores a new session, sets its cookie and returns the token.
func (s *server) startSession(w http.ResponseWriter, r *http.Request, userID int64) (string, error) {
	token := auth.GenerateSessionToken()
	err := s.store.CreateSession(r.Context(), db.Session{
		TokenHash: auth.HashToken(token), UserID: userID, ExpiresAt: time.Now().Add(sessionTTL),
	})
	if err != nil {
		return "", err
	}
	http.SetCookie(w, newCookie(r, token, int(sessionTTL.Seconds())))
	w.Header().Set("Cache-Control", "no-store")
	return token, nil
}

// ready answers 503 unless this is a set-up server with an active admin.
func (s *server) ready(w http.ResponseWriter, r *http.Request) bool {
	mode := s.mode()
	if mode == config.ModeClient {
		writeError(w, http.StatusServiceUnavailable, "server is running in client mode")
		return false
	}
	admins, err := s.store.CountActiveAdmins(r.Context())
	if err != nil {
		internalError(w, err)
		return false
	}
	if !mode.IsActiveNode() || admins == 0 {
		writeError(w, http.StatusServiceUnavailable, "server setup is not complete")
		return false
	}
	return true
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	if !s.ready(w, r) {
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	user, found, err := s.store.GetUserByUsername(r.Context(), strings.TrimSpace(req.Username))
	if err != nil {
		internalError(w, err)
		return
	}
	hash := user.PasswordHash
	if !found {
		hash = dummyHash()
	}
	if !auth.VerifyPassword(req.Password, hash) || !found || !user.Active {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	token, err := s.startSession(w, r, user.ID)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": viewSessionUser(user), "token": token})
}

// logout succeeds without a session too, so that a stale cookie is always cleared.
func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	if token := sessionToken(r); token != "" {
		if err := s.store.DeleteSession(r.Context(), auth.HashToken(token)); err != nil {
			internalError(w, err)
			return
		}
	}
	http.SetCookie(w, newCookie(r, "", -1))
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) me(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	writeJSON(w, http.StatusOK, viewSessionUser(u))
}
