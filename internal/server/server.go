// Package server exposes the Serverus HTTP API.
package server

import (
	"encoding/json"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/providers"
)

type server struct {
	cfg      *config.Config
	store    *db.DB
	registry *providers.Registry // nil if unavailable
	worker   *downloader.Worker  // nil if unavailable
	logger   *slog.Logger

	configPath string // "" disables /api/setup
	setupMu    sync.Mutex
	savedMode  atomic.Pointer[config.Mode] // set by /api/setup, pending a restart
}

type manifestSong struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Album    string `json:"album"`
	Genre    string `json:"genre"`
	Year     string `json:"year"`
	Charter  string `json:"charter"`
	FileType string `json:"file_type"`
	FilePath string `json:"file_path"`
	FileHash string `json:"file_hash"`
	FileSize int64  `json:"file_size"` // uncompressed bytes on disk, not the archive size
}

// Option adds an optional dependency to the server.
type Option func(*server)

// WithDownloads enables provider search and the download queue. Either may be nil.
func WithDownloads(registry *providers.Registry, worker *downloader.Worker) Option {
	return func(s *server) { s.registry, s.worker = registry, worker }
}

// WithLogger sets the request and error logger; nil keeps slog.Default().
func WithLogger(logger *slog.Logger) Option {
	return func(s *server) {
		if logger != nil {
			s.logger = logger
		}
	}
}

// WithConfigPath enables /api/setup, which writes the config file at path.
func WithConfigPath(path string) Option {
	return func(s *server) { s.configPath = path }
}

// New returns the API handler. A game exists when it has a songs directory in cfg.Server.
func New(cfg *config.Config, store *db.DB, opts ...Option) http.Handler {
	s := &server{cfg: cfg, store: store, logger: slog.Default()}
	for _, opt := range opts {
		opt(s)
	}
	mux := http.NewServeMux()

	// The method-less pattern catches other methods so the 405 is JSON.
	notAllowed := func(pattern, allow string) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Allow", allow)
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		})
	}
	get := func(pattern string, h http.HandlerFunc) {
		mux.HandleFunc("GET "+pattern, h)
		notAllowed(pattern, "GET, HEAD")
	}
	get("/api/health", s.health)
	get("/api/config/status", s.configStatus)
	post := func(pattern string, h http.HandlerFunc) {
		mux.HandleFunc("POST "+pattern, h)
		notAllowed(pattern, "POST")
	}
	post("/api/setup", s.setup)
	post("/api/auth/login", s.login)
	post("/api/auth/logout", s.logout)
	get("/api/auth/me", s.RequireAuth(s.me))
	mux.HandleFunc("GET /api/users", s.RequireAdmin(s.listUsers))
	mux.HandleFunc("POST /api/users", s.RequireAdmin(s.createUser))
	notAllowed("/api/users", "GET, HEAD, POST")
	mux.HandleFunc("PATCH /api/users/{userId}", s.RequireAdmin(s.updateUser))
	notAllowed("/api/users/{userId}", "PATCH")

	get("/api/games/{gameId}/manifest", s.RequireAuth(s.manifest))
	get("/api/games/{gameId}/songs/{songId}/download", s.RequireAuth(s.download))
	get("/api/games/{gameId}/search", s.RequireAuth(s.search))
	get("/api/games/{gameId}/downloads/{downloadId}", s.RequireAuth(s.getDownload))
	mux.HandleFunc("GET /api/games/{gameId}/downloads", s.RequireAuth(s.listDownloads))
	mux.HandleFunc("POST /api/games/{gameId}/downloads", s.RequireAdmin(s.enqueueDownload))
	notAllowed("/api/games/{gameId}/downloads", "GET, HEAD, POST")
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	return logRequests(s.logger, recoverPanics(s.logger, mux))
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// configStatus reports the mode and game IDs; local directory paths are not exposed.
func (s *server) configStatus(w http.ResponseWriter, r *http.Request) {
	games := []string{}
	if s.cfg.Server != nil {
		games = append(games, slices.Sorted(maps.Keys(s.cfg.Server.SongsDirs))...)
	}
	users, err := s.store.CountUsers(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	status := map[string]any{
		"mode":       s.mode(),
		"configured": s.mode() != config.ModeUnconfigured,
		"games":      games,
		"has_admin":  users > 0, // the first user is an admin, who cannot deactivate themselves
	}
	if s.savedMode.Load() != nil {
		status["restart_required"] = true
	}
	writeJSON(w, http.StatusOK, status)
}

func (s *server) manifest(w http.ResponseWriter, r *http.Request) {
	gameID, _, songs, ok := s.gameSongs(w, r)
	if !ok {
		return
	}
	out := make([]manifestSong, 0, len(songs))
	for _, song := range songs {
		out = append(out, manifestSong{
			ID: song.ID, Title: song.Title, Artist: song.Artist, Album: song.Album,
			Genre: song.Genre, Year: song.Year, Charter: song.Charter, FileType: song.FileType,
			FilePath: song.FilePath, FileHash: song.FileHash, FileSize: song.FileSize,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"game_id": gameID, "songs": out})
}

// gameSongs resolves {gameId} and loads its songs, writing the error response on failure.
func (s *server) gameSongs(w http.ResponseWriter, r *http.Request) (gameID, dir string, songs []db.Song, ok bool) {
	gameID = r.PathValue("gameId")
	if s.cfg.Server != nil {
		dir = s.cfg.Server.SongsDirs[gameID]
	}
	if dir == "" {
		writeError(w, http.StatusNotFound, "unknown game")
		return
	}
	songs, err := s.store.ListSongsByGame(r.Context(), gameID)
	if err != nil {
		internalError(w, err)
		return
	}
	return gameID, dir, songs, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("write response", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// internalError hides the cause from the client and adds it to the request log.
func internalError(w http.ResponseWriter, err error) {
	if rec, ok := w.(*recorder); ok {
		rec.err = err
	} else {
		slog.Error("internal error", "err", err)
	}
	writeError(w, http.StatusInternalServerError, "internal server error")
}
