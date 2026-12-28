package server

import (
	"cmp"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"serverus/internal/auth"
	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/mesh"
)

const gameCloneHero = "clone-hero"

// nodeSetup is what creating and joining a network have in common.
type nodeSetup struct {
	SongsDir      string `json:"songs_dir"`
	NodeName      string `json:"node_name"` // empty: the hostname
	SyncMode      string `json:"sync_mode"`
	AdminUsername string `json:"admin_username"`
	AdminPassword string `json:"admin_password"`
}

// meshSetupOpen guards the setup endpoints: this machine only, while unconfigured.
// It writes the error response, and on success the caller must unlock setupMu.
func (s *server) meshSetupOpen(w http.ResponseWriter, r *http.Request) bool {
	if isLoopback(r) && !requireJSON(w, r) {
		return false
	}
	return s.lockSetup(w, r)
}

// lockSetup is meshSetupOpen for requests without a body.
func (s *server) lockSetup(w http.ResponseWriter, r *http.Request) bool {
	if !isLoopback(r) {
		writeError(w, http.StatusForbidden, "setup is only allowed from the host machine")
		return false
	}
	s.setupMu.Lock()
	switch {
	case s.mode() != config.ModeUnconfigured:
		writeError(w, http.StatusConflict, "setup already completed")
	case s.configPath == "":
		writeError(w, http.StatusServiceUnavailable, "setup unavailable")
	default:
		return true
	}
	s.setupMu.Unlock()
	return false
}

// newNodeConfig validates req and returns the config file updated with it.
func (s *server) newNodeConfig(w http.ResponseWriter, req *nodeSetup) (*config.Config, bool) {
	dir := strings.TrimSpace(req.SongsDir)
	if info, err := os.Stat(dir); !filepath.IsAbs(dir) || err != nil || !info.IsDir() {
		writeError(w, http.StatusBadRequest, "songs_dir must be the absolute path of an existing folder")
		return nil, false
	}
	req.SyncMode = cmp.Or(req.SyncMode, config.SyncReadWrite)
	if !config.ValidSyncMode(req.SyncMode) {
		writeError(w, http.StatusBadRequest, "sync_mode must be read_write or read_only")
		return nil, false
	}
	host, _ := os.Hostname()
	name, ok := validName(w, "node_name", cmp.Or(strings.TrimSpace(req.NodeName), host))
	if !ok {
		return nil, false
	}
	cfg, err := config.Load(s.configPath)
	if err != nil {
		internalError(w, err)
		return nil, false
	}
	if cfg.Server == nil {
		cfg.Server = config.Default().Server
	}
	cfg.Server.Host = config.Default().Server.Host
	cfg.Server.SongsDirs = map[string]string{gameCloneHero: dir}
	cfg.Mode, cfg.NodeID, cfg.NodeName, cfg.SyncMode = config.ModeNode, mesh.NewUUID(), name, req.SyncMode
	cfg.Peers = nil
	return cfg, true
}

// createAdmin makes the node's first admin, such as (*db.DB).CreateFallbackAdmin.
type createAdmin func(ctx context.Context, username, passwordHash string) (db.User, error)

// finishSetup saves cfg, creates the admin if a password hash is given, signs in
// with the request's credentials if they are right, and reloads the node.
func (s *server) finishSetup(w http.ResponseWriter, r *http.Request, cfg *config.Config,
	req nodeSetup, hash string, create createAdmin, body map[string]any) {
	ctx := context.WithoutCancel(r.Context())
	// Saved before the admin is created: if that fails, setup stays open.
	if err := config.Save(s.configPath, *cfg); err != nil {
		internalError(w, err)
		return
	}
	if hash != "" {
		if _, err := create(ctx, req.AdminUsername, hash); err != nil {
			internalError(w, err)
			return
		}
	}
	u, found, err := s.store.GetUserByUsername(ctx, req.AdminUsername)
	if err != nil {
		internalError(w, err)
		return
	}
	if found && u.Active && auth.VerifyPassword(req.AdminPassword, u.PasswordHash) {
		token, err := s.startSession(w, r, u.ID)
		if err != nil {
			internalError(w, err)
			return
		}
		body["user"], body["token"] = viewUser(u), token
	}
	body["node_id"], body["network_id"], body["network_name"] = cfg.NodeID, cfg.NetworkID, cfg.NetworkName
	body["sync_mode"] = cfg.SyncMode
	s.reloading.Store(s.reload != nil)
	s.savedMode.Store(&cfg.Mode)
	writeJSON(w, http.StatusOK, body)
	if s.reload != nil {
		s.reload()
	}
}

func (s *server) createNetwork(w http.ResponseWriter, r *http.Request) {
	if !s.meshSetupOpen(w, r) {
		return
	}
	defer s.setupMu.Unlock()
	var req struct {
		nodeSetup
		NetworkName string `json:"network_name"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	req.AdminUsername = strings.TrimSpace(req.AdminUsername)
	network, ok := validName(w, "network_name", req.NetworkName)
	if !ok || !validCredentials(w, req.AdminUsername, req.AdminPassword) {
		return
	}
	cfg, ok := s.newNodeConfig(w, &req.nodeSetup)
	if !ok {
		return
	}
	cfg.NetworkID, cfg.NetworkName, cfg.NetworkKey = mesh.NewUUID(), network, mesh.NewNetworkKey()
	_, taken, err := s.store.GetUserByUsername(r.Context(), req.AdminUsername)
	if err != nil {
		internalError(w, err)
		return
	}
	if taken {
		writeError(w, http.StatusConflict, db.ErrUsernameTaken.Error())
		return
	}
	hash, err := auth.HashPassword(req.AdminPassword)
	if err != nil {
		internalError(w, err)
		return
	}
	code := mesh.JoinCode{NetworkID: cfg.NetworkID, NetworkName: network, NetworkKey: cfg.NetworkKey}
	create := func(ctx context.Context, username, passwordHash string) (db.User, error) {
		return s.store.CreateUser(ctx, username, passwordHash, db.RoleAdmin)
	}
	s.finishSetup(w, r, cfg, req.nodeSetup, hash, create, map[string]any{"join_code": code.Encode()})
}
