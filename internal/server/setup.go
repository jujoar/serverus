package server

import (
	"mime"
	"net/http"
	"strings"

	"serverus/internal/auth"
	"serverus/internal/config"
	"serverus/internal/db"
)

type setupRequest struct {
	Mode          config.Mode          `json:"mode"`
	Server        *config.ServerConfig `json:"server"`
	Client        *config.ClientConfig `json:"client"`
	AdminUsername string               `json:"admin_username"`
	AdminPassword string               `json:"admin_password"`
}

// mode is the saved mode if /api/setup has run, else the running one.
func (s *server) mode() config.Mode {
	if saved := s.savedMode.Load(); saved != nil {
		return *saved
	}
	return s.cfg.Mode
}

// setup writes the config file and, in server mode, creates the first admin.
//
// The running config is deliberately left untouched: library scanning and the
// download worker are wired at startup, so the new settings apply after a
// restart. The response says so with restart_required.
func (s *server) setup(w http.ResponseWriter, r *http.Request) {
	// Requiring JSON forces a CORS preflight, so other web pages cannot run setup.
	if t, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || t != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return
	}
	s.setupMu.Lock()
	defer s.setupMu.Unlock()

	users, err := s.store.CountUsers(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	if s.mode() != config.ModeUnconfigured && users > 0 {
		writeError(w, http.StatusConflict, "setup already completed")
		return
	}
	if s.configPath == "" {
		writeError(w, http.StatusServiceUnavailable, "setup unavailable")
		return
	}
	var req setupRequest
	if !readJSON(w, r, &req) {
		return
	}
	// Start from the file, not the running config, which has env overrides applied.
	cfg, err := config.Load(s.configPath)
	if err != nil {
		internalError(w, err)
		return
	}
	cfg.Mode = req.Mode

	var hash string
	switch req.Mode {
	case config.ModeServer:
		req.AdminUsername = strings.TrimSpace(req.AdminUsername)
		if !validCredentials(w, req.AdminUsername, req.AdminPassword) {
			return
		}
		if req.Server != nil {
			cfg.Server = req.Server
		}
		if cfg.Server == nil {
			cfg.Server = &config.ServerConfig{}
		}
		if cfg.Server.Port < 0 || cfg.Server.Port > 65535 {
			writeError(w, http.StatusBadRequest, "invalid port")
			return
		}
		defaults := config.Default().Server
		if cfg.Server.Port == 0 {
			cfg.Server.Port = defaults.Port
		}
		if cfg.Server.Host == "" {
			cfg.Server.Host = defaults.Host
		}
		// Checked before saving, so that a conflict leaves the file unchanged.
		_, taken, err := s.store.GetUserByUsername(r.Context(), req.AdminUsername)
		if err != nil {
			internalError(w, err)
			return
		}
		if taken {
			writeError(w, http.StatusConflict, db.ErrUsernameTaken.Error())
			return
		}
		if hash, err = auth.HashPassword(req.AdminPassword); err != nil {
			internalError(w, err)
			return
		}
	case config.ModeClient:
		if req.Client != nil {
			cfg.Client = req.Client
		}
	default:
		writeError(w, http.StatusBadRequest, "mode must be server or client")
		return
	}

	// Saved before the admin is created: if that fails, setup stays open (no users).
	if err := config.Save(s.configPath, *cfg); err != nil {
		internalError(w, err)
		return
	}
	body := map[string]any{"mode": req.Mode, "restart_required": true}
	if req.Mode == config.ModeServer {
		u, err := s.store.CreateUser(r.Context(), req.AdminUsername, hash, db.RoleAdmin)
		if err != nil {
			internalError(w, err)
			return
		}
		token, err := s.startSession(w, r, u.ID)
		if err != nil {
			internalError(w, err)
			return
		}
		body["user"], body["token"] = viewUser(u), token
	}
	s.savedMode.Store(&req.Mode)
	writeJSON(w, http.StatusOK, body)
}
