// Command serverus runs the Serverus server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"syscall"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/logging"
	"serverus/internal/providers"
	"serverus/internal/scanner"
	"serverus/internal/server"
)

const shutdownTimeout = 10 * time.Second

func main() {
	configPath := flag.String("config", "config.json", "path to the config file")
	dbPath := flag.String("db", "serverus.db", "path to the SQLite database")
	flag.Parse()

	if err := run(*configPath, *dbPath); err != nil {
		fmt.Fprintf(os.Stderr, "serverus: %v\n", err)
		os.Exit(1)
	}
}

func run(configPath, dbPath string) (err error) {
	cfg, err := loadConfig(configPath)
	if err != nil {
		return err
	}

	logger, logFile, err := logging.New(cfg.LogLevel, cfg.LogFilePath(), logging.DefaultMaxBytes)
	if err != nil {
		return fmt.Errorf("init logging: %w", err)
	}
	defer logFile.Close() // deferred first, so it closes after everything that logs
	slog.SetDefault(logger)
	defer func() {
		if err != nil {
			slog.Error("serverus failed", "err", err)
		}
	}()
	warnConfig(cfg)

	store, err := db.Open(dbPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer store.Close()

	// Bind before scanning so that a busy port fails at once.
	ln, err := net.Listen("tcp", net.JoinHostPort(cfg.Server.Host, strconv.Itoa(cfg.Server.Port)))
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer ln.Close()

	slog.Info("starting", "mode", cfg.Mode)
	syncLibraries(store, cfg.Server.SongsDirs)

	// Registered after the scan, so Ctrl+C during a long scan still kills the process.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop) // a second Ctrl+C forces the exit

	registry := providers.NewRegistry()
	registry.Register(providers.NewEnchorProvider())

	var worker *downloader.Worker
	if cfg.Mode == config.ModeServer {
		worker = downloader.New(store, registry, cfg.Server.SongsDirs)
		worker.Logger = logger
		// Deferred after store.Close, so the worker exits before the database closes.
		defer startWorker(ctx, worker)()
		defer startLocalPlay(ctx, store, cfg.Server.LocalPlay)()
	}

	slog.Info("listening", "url", displayURL(cfg.Server.Host, ln.Addr()))
	return serve(ctx, ln, server.New(cfg, store,
		server.WithDownloads(registry, worker), server.WithLogger(logger),
		server.WithConfigPath(configPath)))
}

// startWorker runs w until ctx is canceled or the returned function is called.
// That function returns once the worker has exited.
func startWorker(ctx context.Context, w *downloader.Worker) (stop func()) {
	workerCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := w.Run(workerCtx); err != nil {
			slog.Error("download worker stopped", "err", err)
		}
	}()
	return func() {
		cancel()
		<-done
	}
}

// loadConfig returns the config with cfg.Server always set. Songs directories are
// kept only in server mode, so no library is exposed in any other mode.
func loadConfig(path string) (*config.Config, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	switch cfg.Mode {
	case config.ModeUnconfigured, config.ModeServer, config.ModeClient:
	default:
		return nil, fmt.Errorf("unknown mode %q in %s", cfg.Mode, path)
	}
	if cfg.Server == nil {
		cfg.Server = config.Default().Server
	}
	cfg.EnvOverride()
	if cfg.Mode != config.ModeServer {
		cfg.Server.SongsDirs = nil
	}
	return cfg, nil
}

// warnConfig is separate from loadConfig because the logger depends on the config.
func warnConfig(cfg *config.Config) {
	if cfg.Mode == config.ModeClient {
		slog.Warn("client mode is not implemented yet; only the status endpoints are useful")
	}
	if cfg.Mode == config.ModeServer && len(cfg.Server.SongsDirs) == 0 {
		slog.Warn("server mode without any songs_dirs")
	}
}

// syncLibraries scans every game directory. A failure is logged and leaves that
// game's previously stored songs untouched.
func syncLibraries(store *db.DB, dirs map[string]string) {
	for _, gameID := range slices.Sorted(maps.Keys(dirs)) {
		slog.Info("scanning library", "game_id", gameID, "dir", dirs[gameID])
		n, err := scanner.ScanAndSync(context.Background(), store, gameID, dirs[gameID])
		if err != nil {
			slog.Error("scan failed", "game_id", gameID, "err", err)
			continue
		}
		slog.Info("library synced", "game_id", gameID, "songs", n)
	}
}

// displayURL is the address to open in a browser on this machine.
func displayURL(host string, addr net.Addr) string {
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "localhost"
	}
	_, port, _ := net.SplitHostPort(addr.String())
	return "http://" + net.JoinHostPort(host, port)
}

// serve handles requests on ln until ctx is canceled, then shuts down gracefully.
func serve(ctx context.Context, ln net.Listener, handler http.Handler) error {
	// No WriteTimeout: large song downloads can take a long time.
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()

	select {
	case err := <-errc:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); errors.Is(err, context.DeadlineExceeded) {
		slog.Warn("shutdown timed out, closing open connections")
		return srv.Close()
	} else if err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
