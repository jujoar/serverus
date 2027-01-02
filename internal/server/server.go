// Package server exposes the Serverus HTTP API.
package server

import (
	"context"
	"encoding/json"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/downloader"
	filehost "serverus/internal/downloader/resolve"
	"serverus/internal/launcher"
	"serverus/internal/mesh"
	"serverus/internal/providers"
	"serverus/internal/scores"
	"serverus/internal/scorewatch"
	"serverus/internal/setlists"
	"serverus/internal/spotify"
	"serverus/internal/updater"
	"serverus/internal/visuals/mega"
	"serverus/internal/visuals/sheets"
	"serverus/internal/visuals/ytdlp"
	"serverus/internal/yarg"
)

// A variable so that tests never read the scores of whoever runs them.
var defaultScorePath = scores.DefaultPath

type server struct {
	cfg      *config.Config
	store    *db.DB
	registry *providers.Registry // nil if unavailable
	worker   *downloader.Worker  // nil if unavailable
	logger   *slog.Logger

	configPath  string       // "" disables /api/setup
	pickFolder  folderPicker // nil if this OS has no folder dialog
	installDirs func() []string
	setupMu     sync.Mutex
	reviewMu    sync.Mutex                  // one song request review at a time
	savedMode   atomic.Pointer[config.Mode] // set by /api/setup, pending a restart
	peerNonces  mesh.ReplayCache
	syncer      meshSyncer       // nil if unavailable
	discovery   lanDiscovery     // nil if unavailable
	reload      func()           // nil: new settings need a restart
	reloading   atomic.Bool      // reload has been asked for
	joins       *joinStore       // devices asking to join this node's network
	outbound    *outboundJoin    // this node's own request to join; guarded by setupMu
	port        int              // listening port; 0: as configured
	port80      bool             // port 80 leads to this server
	ui          fs.FS            // the built web app; nil serves the API only
	updater     *updater.Service // nil if unavailable
	sending     atomic.Int32     // songs being sent to peers
	importing   atomic.Int32     // uploads being added to the library
	importMu    sync.Mutex       // held while an upload is checked and added
	spotify     *spotify.Client  // reads playlists to import
	matchTurn   chan struct{}    // held by the one match search at a time
	lastMatch   time.Time        // when the last one ended

	tracker      *scorewatch.Tracker // Clone Hero's scoredata.bin
	scoreDefault func() string       // where that is unless configured
	unhashable   sync.Map            // songs whose charts could not be read
	unreadCharts sync.Map            // the same, of the chart survey

	yargScores yarg.ScoreReader // YARG's scores.db

	publishMu     sync.Mutex   // held while score plays go into the history
	published     publishState // guarded by publishMu
	publishedYARG yargState    // guarded by publishMu

	setlists    *setlists.Manager // the setlist files of this computer
	gameRunning func() bool       // whether Clone Hero is running here
	yargRunning func() bool       // the same of YARG
	yargBase    func() string     // where YARG keeps its data

	launcher *launcher.Launcher // starts the games of this computer
	watch    context.Context    // while running games are looked for; nil: never
	hotkey   Hotkey             // nil without a window of its own
	keyboard Keyboard           // nil: no on-screen keyboard to show

	restart    func()      // nil: Serverus cannot restart itself
	restarting atomic.Bool // a restart has been asked for
	seen       seenCharts  // what searches told of their charts
	merges     merges      // video packs being merged into the library

	tools       *ytdlp.Manager   // yt-dlp; nil if unavailable
	sheetClient *http.Client     // downloads community sheets
	files       *filehost.Client // downloads what the catalog links
	mega        *mega.Client     // downloads MEGA links
	catalogMu   sync.Mutex       // one sheet is read at a time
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

// WithScoreTracker shares the tracker that watches Clone Hero's scores.
func WithScoreTracker(tracker *scorewatch.Tracker) Option {
	return func(s *server) { s.tracker = tracker }
}

// New returns the API handler. A game exists when it has a songs directory in cfg.Server.
func New(cfg *config.Config, store *db.DB, opts ...Option) http.Handler {
	s := &server{cfg: cfg, store: store, logger: slog.Default(), pickFolder: nativeFolderPicker,
		installDirs: cloneHeroInstallDirs, joins: newJoinStore(),
		spotify: spotify.NewClient(), matchTurn: make(chan struct{}, 1), scoreDefault: defaultScorePath,
		gameRunning: setlists.GameRunning, yargRunning: setlists.YargRunning, yargBase: defaultYargBase,
		launcher: defaultLauncher(), sheetClient: sheets.NewClient(), files: catalogClient(),
		mega: mega.NewClient()}
	for _, opt := range opts {
		opt(s)
	}
	if s.tracker == nil {
		s.tracker = scorewatch.New(store)
	}
	if s.setlists == nil { // no folder, so no file is touched
		none := func() string { return "" }
		s.setlists = setlists.NewManager(store, s.logger, none, none, s.readOnly)
	}
	if s.worker != nil {
		s.worker.Handle(catalogProvider, s.runCatalogJob)
	}
	// So that setlists keep naming their songs as charts are hashed and rewritten.
	s.setlists.SetLibrary(s.setlistCharts, cfg.NodeID)
	// So that peers get this machine's scores without anyone opening Recent.
	s.tracker.AfterCheck(s.publishInBackground)
	if s.watch != nil {
		go s.watchPrograms(s.watch)
	}
	return logRequests(s.logger, recoverPanics(s.logger, s.routes()))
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
		"is_local":   isLoopback(r),
	}
	if s.readOnly() {
		status["read_only"] = true
	}
	if s.savedMode.Load() != nil && !s.reloading.Load() {
		status["restart_required"] = true
	}
	writeJSON(w, http.StatusOK, status)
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

// writeErrorCode adds a code, for errors the UI says in the user's language.
func writeErrorCode(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"error": message, "code": code})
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
