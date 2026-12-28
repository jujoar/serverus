// Command serverus runs the Serverus server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/logging"
	"serverus/internal/providers"
	"serverus/internal/server"
	"serverus/internal/syncer"
)

const shutdownTimeout = 10 * time.Second

func main() {
	configPath := flag.String("config", "config.json", "path to the config file")
	dbPath := flag.String("db", "serverus.db", "path to the SQLite database")
	reset := flag.Bool("reset-password", false, "set a new password for -user, then exit")
	username := flag.String("user", "", "username for -reset-password")
	flag.Parse()

	var err error
	if *reset {
		err = resetPassword(context.Background(), *dbPath, *username, os.Stdin, os.Stdout)
	} else {
		err = run(*configPath, *dbPath)
	}
	if err != nil {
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

	// Bind first so that a busy port fails at once.
	ln, err := net.Listen("tcp", net.JoinHostPort(cfg.Server.Host, strconv.Itoa(cfg.Server.Port)))
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer ln.Close()

	slog.Info("starting", "mode", cfg.Mode)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop) // a second Ctrl+C forces the exit

	registry := providers.NewRegistry()
	registry.Register(providers.NewEnchorProvider())

	// Created before the scan, which needs to know whether deletions are published.
	var sy *syncer.Syncer
	if cfg.Mode.IsActiveNode() {
		sy = syncer.New(cfg, store, logger)
	}

	// Scanned in the background so the UI opens at once with the cached catalog.
	// Deferred after store.Close, so the scan exits before the database closes.
	scanned, stopScan := startScan(ctx, store, cfg.Server.SongsDirs)
	defer stopScan()

	var worker *downloader.Worker
	if cfg.Mode.IsActiveNode() {
		worker = downloader.New(store, registry, cfg.Server.SongsDirs)
		worker.Logger = logger
		// Deferred after store.Close, so the worker exits before the database closes.
		defer startWorker(ctx, worker)()
		defer startLocalPlay(ctx, store, cfg.Server.LocalPlay)()
		defer startSync(ctx, sy, scanned)()
	}

	slog.Info("listening", "url", displayURL(cfg.Server.Host, ln.Addr()))
	return serve(ctx, ln, server.New(cfg, store,
		server.WithDownloads(registry, worker), server.WithLogger(logger),
		server.WithConfigPath(configPath), server.WithSyncer(sy)))
}

// loadConfig returns the config with cfg.Server always set. Songs directories are
// kept only in server and node modes, so no library is exposed in any other mode.
func loadConfig(path string) (*config.Config, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	switch cfg.Mode {
	case config.ModeUnconfigured, config.ModeServer, config.ModeNode, config.ModeClient:
	default:
		return nil, fmt.Errorf("unknown mode %q in %s", cfg.Mode, path)
	}
	if cfg.Server == nil {
		cfg.Server = config.Default().Server
	}
	cfg.EnvOverride()
	if !cfg.Mode.IsActiveNode() {
		cfg.Server.SongsDirs = nil
	}
	return cfg, nil
}

// warnConfig is separate from loadConfig because the logger depends on the config.
func warnConfig(cfg *config.Config) {
	if cfg.Mode == config.ModeClient {
		slog.Warn("client mode is not implemented yet; only the status endpoints are useful")
	}
	if cfg.Mode.IsActiveNode() && len(cfg.Server.SongsDirs) == 0 {
		slog.Warn("server mode without any songs_dirs")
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
