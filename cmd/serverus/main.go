// Command serverus runs the Serverus server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/logging"
	"serverus/internal/providers"
	"serverus/internal/updater"
	"serverus/internal/visuals/ytdlp"
)

func main() {
	configPath := flag.String("config", "config.json", "path to the config file")
	dbPath := flag.String("db", "serverus.db", "path to the SQLite database")
	reset := flag.Bool("reset-password", false, "set a new password for -user, then exit")
	username := flag.String("user", "", "username for -reset-password")
	var launch launchFlags
	launch.register(flag.CommandLine)
	logStderr := flag.Bool("log-stderr", runtime.GOOS != "windows", "also log to stderr")
	afterUpdate := flag.Bool(strings.TrimPrefix(updater.AfterUpdateFlag, "-"), false,
		"set by an update: do not open another window at startup")
	reopen := flag.String(strings.TrimPrefix(reopenFlag, "-"), "",
		"set by an update: open the window it closed again (app or kiosk)")
	flag.CommandLine.SetOutput(consoleWriter{})
	flag.Parse()

	if *logStderr {
		useParentConsole(&os.Stderr)
	}
	fail := func(err error) {
		fmt.Fprintf(os.Stderr, "serverus: %v\n", err)
		if !*logStderr {
			showError("Serverus stopped: " + err.Error())
		}
		os.Exit(1)
	}
	// Paths given on the command line stay relative to where it was typed.
	var pathErr error
	var launchGiven bool // -app or -kiosk, which win over the saved launch mode
	flag.Visit(func(f *flag.Flag) {
		launchGiven = launchGiven || f.Name == "app" || f.Name == "kiosk"
		if f.Name == "config" || f.Name == "db" {
			abs, err := filepath.Abs(f.Value.String())
			pathErr = errors.Join(pathErr, err, f.Value.Set(abs))
		}
	})
	if err := errors.Join(pathErr, useDataDir()); err != nil {
		fail(err)
	}

	if *reset {
		os.Exit(recoverPassword(*dbPath, *username))
	}
	o := options{configPath: *configPath, dbPath: *dbPath, tray: true, note: launch.note()}
	win, openAs := o.useWindow(launch, launchGiven)
	// After an update the UI that asked for it is still open, and reloads itself.
	if launch.noBrowser || *afterUpdate {
		o.browse = nil
	}
	// Unless it was the window of Serverus, which closed with the old version.
	if *reopen != "" {
		o.browse = openAs(parseWindowMode(*reopen))
	}
	if *logStderr {
		o.console = os.Stderr
	}
	ctx, quit := context.WithCancel(context.Background())
	defer quit()
	o.ctx = ctx
	o.updater, o.exe = newUpdater(ctx, restartArgs(flag.CommandLine), quit, reopenArgs(win.Showing))
	restart := newRestarter(o.exe, savedModeArgs(restartArgs(flag.CommandLine)), quit)
	o.restart = restart.hook()
	err := run(o)
	// Now that the port and the instance lock are free.
	if o.updater != nil {
		err = errors.Join(err, o.updater.Relaunch())
	}
	err = errors.Join(err, restart.Relaunch())
	if err != nil {
		fail(err)
	}
}

// recoverPassword runs -reset-password and returns the exit code.
func recoverPassword(dbPath, username string) (code int) {
	in, out, done := recoveryConsole()
	defer done()
	if err := resetPassword(context.Background(), dbPath, username, in, out); err != nil {
		fmt.Fprintf(out, "\nserverus: %v\n", err)
		return 1
	}
	return 0
}

// run serves until interrupted or quit from the tray.
func run(o options) (err error) {
	cfg, err := loadConfig(o.configPath)
	if err != nil {
		return err
	}
	// Checked first, so a second launch leaves the log and database alone.
	second := o.browse
	if second != nil && o.outside != nil {
		second = o.outside
	}
	running, release := alreadyRunning(cfg.Server.Host, cfg.Server.Port, second, o.handOver, os.Stdout)
	if running {
		return nil
	}
	defer release()
	url := displayURL(cfg.Server.Host, &net.TCPAddr{Port: cfg.Server.Port})
	if o.listen != nil { // before anything slow, so that a second launch finds it
		defer o.listen(cfg.Server.Port, url)()
	}

	logger, logFile, err := logging.NewWithConsole(cfg.LogLevel, cfg.LogFilePath(), logging.DefaultMaxBytes, o.console)
	if err != nil {
		return fmt.Errorf("init logging: %w", err)
	}
	defer logFile.Close() // deferred first, so it closes after everything that logs
	slog.SetDefault(logger)
	captureCrashes(cfg.LogFilePath())
	defer func() {
		if err != nil {
			slog.Error("serverus failed", "err", err)
		}
	}()
	warnConfig(cfg)
	if o.note != "" {
		slog.Info(o.note)
	}

	cleanupUpdate(o.exe)
	ctx, stop := signal.NotifyContext(o.ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop) // a second Ctrl+C forces the exit

	if o.tray {
		logPath := cfg.LogFilePath()
		if logPath != "" {
			if logPath, err = filepath.Abs(logPath); err != nil {
				return fmt.Errorf("log path: %w", err)
			}
		}
		// Removed after the database has closed, which the end of the session waits for.
		defer startTray(url, logPath, o.trayOpen, stop)()
	}
	if o.closeWindow != nil {
		// At once, so that the shutdown does not wait for the window's requests;
		// and before the tray icon goes, which the installer waits for.
		context.AfterFunc(ctx, o.closeWindow)
		defer o.closeWindow()
	}

	if o.hotkey != nil {
		o.hotkey.start(url, cfg.LaunchSettings)
	}

	store, err := db.Open(o.dbPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer store.Close()

	registry := providers.NewRegistry()
	registry.Register(providers.NewEnchorProvider())
	rhythmverse := providers.NewRhythmVerseProvider() // off until an admin enables it
	registry.Register(rhythmverse)

	node := &app{configPath: o.configPath, store: store, logger: logger, registry: registry, browse: o.browse,
		rhythmverse: rhythmverse, updater: o.updater, hotkey: o.hotkey, restart: o.restart}
	// In the data folder, which is the working directory by now.
	if dir, err := filepath.Abs("tools"); err == nil {
		node.tools = ytdlp.New(dir)
	}
	for {
		reload, err := node.runNode(ctx, cfg)
		if err != nil || !reload {
			return err
		}
		if cfg, err = loadConfig(o.configPath); err != nil {
			return err
		}
		warnConfig(cfg)
	}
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
