package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"sync/atomic"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/discovery"
	"serverus/internal/downloader"
	"serverus/internal/osk"
	"serverus/internal/providers"
	"serverus/internal/scorewatch"
	"serverus/internal/server"
	"serverus/internal/setlists"
	"serverus/internal/syncer"
	"serverus/internal/updater"
	"serverus/internal/visuals/ytdlp"
	"serverus/internal/yarg"
	"serverus/web"
)

// app is what outlives a reload of the node.
type app struct {
	configPath string
	store      *db.DB
	logger     *slog.Logger
	registry   *providers.Registry
	browse     func(string)     // cleared once used, so a reload opens no new tab
	updater    *updater.Service // nil if unavailable
	tools      *ytdlp.Manager   // yt-dlp and its runtime; nil if unavailable
	hotkey     *globalHotkey    // nil without a window of its own
	restart    func()           // nil if Serverus cannot start itself again
	// rhythmverse signs its song IDs with the network's key; see SetSecret.
	rhythmverse *providers.RhythmVerseProvider
}

// runNode serves cfg until ctx is canceled, or until setup asks for a reload of
// the new settings. It returns once everything it started has stopped.
func (a *app) runNode(ctx context.Context, cfg *config.Config) (reload bool, err error) {
	// Bind first so that a busy port fails at once.
	ln, err := net.Listen("tcp", net.JoinHostPort(cfg.Server.Host, strconv.Itoa(cfg.Server.Port)))
	if err != nil {
		return false, fmt.Errorf("listen: %w", err)
	}
	defer ln.Close()

	slog.Info("starting", "mode", cfg.Mode)
	nodeCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	var reloading atomic.Bool
	requestReload := func() {
		reloading.Store(true)
		cancel() // the server still finishes the response that asked for it
	}

	// Created before the scan, which needs to know whether deletions are published.
	var sy *syncer.Syncer
	if cfg.Mode.IsActiveNode() {
		sy = syncer.New(cfg, a.store, a.logger)
	}

	port := ln.Addr().(*net.TCPAddr).Port
	lan, stopDiscovery := startDiscovery(nodeCtx, cfg, port, sy)
	defer stopDiscovery()
	defer startMDNS(nodeCtx, cfg)()
	port80, stopRedirect := server.StartRedirect(cfg.Server.Host, port)
	defer stopRedirect()

	// Scanned in the background so the UI opens at once with the cached catalog.
	scanned, stopScan := startScan(nodeCtx, a.store, cfg.Server.SongsDirs)
	defer stopScan()

	// Read-only, so it runs on mirrors too.
	tracker := scorewatch.New(a.store)
	defer startScoreWatch(nodeCtx, tracker, cfg)()

	// Before the worker, which reads queued song IDs with it.
	if a.rhythmverse != nil {
		a.rhythmverse.SetSecret(cfg.NetworkKey)
	}

	var worker *downloader.Worker
	var lists *setlists.Manager
	if cfg.Mode.IsActiveNode() {
		worker = downloader.New(a.store, a.registry, cfg.Server.SongsDirs)
		worker.Logger = a.logger
		worker.Writable = func() bool { return cfg.Live().SyncMode != config.SyncReadOnly }
		defer startLocalPlay(nodeCtx, a.store, cfg.Server.LocalPlay, cfg.NodeID)()
		// Written at startup and after each sync, so that a mirror gets its
		// files without anyone opening the app.
		lists = setlists.NewManager(a.store, a.logger, func() string { return cfg.Live().SetlistsDir },
			setlists.DefaultDir, func() bool { return cfg.Live().SyncMode == config.SyncReadOnly })
		lists.SetYARG(func() string {
			live := cfg.Live()
			return yarg.PlaylistsDir(yarg.Base(), live.YargPlaylistsDir, live.YargChannel)
		})
		if cfg.Server.SongsDirs[setlists.GameID] != "" {
			lists.Refresh(nodeCtx)
			sy.SetAfterSync(lists.Refresh)
		}
		defer startSync(nodeCtx, sy, scanned)()
		if a.updater != nil {
			go a.updater.Run(nodeCtx, func() bool { return !cfg.Live().DisableUpdateCheck })
		}
	}

	slog.Info("listening", "url", displayURL(cfg.Server.Host, ln.Addr()))
	// The listener is already bound, so the browser can connect right away.
	if a.browse != nil {
		a.browse(displayURL(cfg.Server.Host, ln.Addr()))
		a.browse = nil
	}
	var hotkey server.Hotkey // left nil rather than holding a nil pointer
	if a.hotkey != nil {
		hotkey = a.hotkey
	}
	handler := server.New(cfg, a.store,
		server.WithDownloads(a.registry, worker), server.WithLogger(a.logger),
		server.WithConfigPath(a.configPath), server.WithSyncer(sy),
		server.WithDiscovery(lan), server.WithReload(requestReload),
		server.WithAccess(port, port80), server.WithUI(web.Dist()), server.WithUpdater(a.updater),
		server.WithScoreTracker(tracker), server.WithSetlists(lists), server.WithHotkey(hotkey),
		server.WithRestart(a.restart), server.WithProgramWatch(nodeCtx),
		server.WithKeyboard(osk.New(osk.Native(), a.logger)), server.WithTools(a.tools))
	// After New, which tells the worker how to run the catalog downloads.
	if worker != nil {
		defer startWorker(nodeCtx, worker)()
	}
	err = serve(nodeCtx, ln, handler)
	return reloading.Load() && ctx.Err() == nil, err
}

// startMDNS answers for serverus.local and this node's own .local name. It
// stops like startWorker.
func startMDNS(ctx context.Context, cfg *config.Config) (stop func()) {
	mdnsCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		discovery.RunMDNS(mdnsCtx, cfg.Server.Host, func() string { return cfg.Live().NodeName })
	}()
	return func() {
		cancel()
		<-done
	}
}

// startDiscovery announces a network member and listens for others. Discovery is
// optional: if it cannot start, the returned service is nil.
func startDiscovery(ctx context.Context, cfg *config.Config, httpPort int,
	sy *syncer.Syncer) (*discovery.Service, func()) {
	ip := net.ParseIP(cfg.Server.Host)
	reachable := cfg.Server.Host != "localhost" && (ip == nil || !ip.IsLoopback())
	opts := discovery.Options{SelfID: cfg.NodeID, Announce: func() (discovery.Beacon, bool) {
		if !reachable || !cfg.HasNetwork() || !cfg.Mode.IsActiveNode() || cfg.NodeID == "" {
			return discovery.Beacon{}, false
		}
		live := cfg.Live()
		return discovery.Beacon{NodeID: cfg.NodeID, NodeName: live.NodeName, NetworkID: cfg.NetworkID,
			NetworkName: cfg.NetworkName, HTTPPort: httpPort, SyncMode: live.SyncMode}, true
	}}
	if cfg.DiscoveryPort > 0 {
		opts.Addr = ":" + strconv.Itoa(cfg.DiscoveryPort)
	}
	if sy != nil {
		opts.OnNew = func(n discovery.Node) {
			if n.NetworkID == cfg.NetworkID {
				sy.Trigger()
			}
		}
	}
	lan, err := discovery.Listen(opts)
	if err != nil {
		slog.Warn("LAN discovery unavailable", "err", err)
		return nil, func() {}
	}
	if sy != nil {
		sy.SetDiscover(func() (addresses []string) {
			for _, n := range lan.Nodes() {
				// Anyone on the LAN can send a beacon, so the number tried is capped.
				if n.NetworkID == cfg.NetworkID && len(addresses) < 32 {
					addresses = append(addresses, n.URL)
				}
			}
			return addresses
		})
	}
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		lan.Run(runCtx)
	}()
	return lan, func() {
		cancel()
		<-done
	}
}
