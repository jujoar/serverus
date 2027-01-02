// Package syncer keeps this node's library and records in step with its peers.
package syncer

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/scanner"
)

// DefaultInterval is the time between background sync cycles.
const DefaultInterval = time.Minute

// Syncer pulls from every known peer. Peers pull from this node the same way.
type Syncer struct {
	cfg    *config.Config
	store  *db.DB
	logger *slog.Logger
	client *http.Client
	// patient waits for an answer as long as its context does.
	patient *http.Client

	trigger chan struct{}
	cycle   sync.Mutex // one sync cycle at a time
	wasFull bool       // the last cycle already reported a full disk
	// toldNoBin means a kept song has been reported; guarded by scanner.Lock.
	toldNoBin bool

	mu       sync.Mutex // guards progress
	progress Progress
	ping     pinger

	discover func() []string       // LAN peer addresses; nil: none
	after    func(context.Context) // runs after each cycle; nil: nothing
}

// SetAfterSync has after run at the end of each cycle, to act on what came in.
// Call it before Run.
func (s *Syncer) SetAfterSync(after func(context.Context)) { s.after = after }

// SetDiscover adds peers found on the LAN. Call it before Run.
func (s *Syncer) SetDiscover(addresses func() []string) { s.discover = addresses }

// New returns a Syncer. On a read-write member of a network it also makes the
// store publish local song deletions, so call it before the first scan.
func New(cfg *config.Config, store *db.DB, logger *slog.Logger) *Syncer {
	if cfg.HasNetwork() && cfg.EffectiveSyncMode() == config.SyncReadWrite {
		store.SetPublisher(cfg.NodeID)
	}
	return newSyncer(cfg, store, logger)
}

func newSyncer(cfg *config.Config, store *db.DB, logger *slog.Logger) *Syncer {
	if logger == nil {
		logger = slog.Default()
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil     // peers are on the LAN or the VPN
	slow := transport.Clone() // a peer may have large videos to hash before it answers
	transport.ResponseHeaderTimeout = 30 * time.Second
	client := func(t *http.Transport) *http.Client {
		return &http.Client{Transport: t, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}}
	}
	return &Syncer{cfg: cfg, store: store, logger: logger, trigger: make(chan struct{}, 1),
		client: client(transport), patient: client(slow), progress: Progress{Phase: PhaseIdle}}
}

// Run syncs now, every interval and on Trigger, until ctx is canceled. It
// measures the latency of peers as often.
func (s *Syncer) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	// On its own clock, so that a long transfer does not hold it up.
	go func() {
		pings := time.NewTicker(interval)
		defer pings.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-pings.C:
				s.Ping()
			}
		}
	}()
	for {
		if err := s.SyncNow(ctx); err != nil && ctx.Err() == nil {
			s.logger.Warn("sync failed", "err", err)
		}
		if ctx.Err() == nil {
			s.Ping() // peers found by this cycle are measured at once
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-s.trigger:
		}
	}
}

// Trigger asks Run for another cycle without waiting for it.
func (s *Syncer) Trigger() {
	select {
	case s.trigger <- struct{}{}:
	default: // one is already queued
	}
}

// SyncNow runs one cycle. It does nothing outside a network. A peer that fails
// does not stop the others; the errors are joined.
func (s *Syncer) SyncNow(ctx context.Context) error {
	s.cycle.Lock()
	defer s.cycle.Unlock()
	if !s.cfg.HasNetwork() || s.cfg.NodeID == "" {
		return nil
	}
	s.begin()
	err := s.rescanIfChanged(ctx)
	peers, listErr := s.peers(ctx)
	errs := []error{err, listErr}
	full := false
	for i, p := range peers {
		s.startPeer(i, len(peers), p)
		if err := s.syncPeer(ctx, p, &full); err != nil {
			errs = append(errs, fmt.Errorf("peer %s: %w", p.Address, err))
		}
		if ctx.Err() != nil {
			break
		}
	}
	s.wasFull = full
	if s.after != nil && ctx.Err() == nil {
		s.after(ctx)
	}
	err = errors.Join(errs...)
	s.end(err)
	return err
}

// dirs are the songs directories by game ID.
func (s *Syncer) dirs() map[string]string {
	if s.cfg.Server == nil {
		return nil
	}
	return s.cfg.Server.SongsDirs
}

// available reports whether a songs directory can be read: an unmounted drive
// must look neither like deleted songs nor like an empty library to fill.
func available(root string) bool {
	info, err := os.Stat(root)
	return err == nil && info.IsDir()
}

// rescanIfChanged notices songs deleted by hand since the last scan, and deleted
// ones that were put back.
func (s *Syncer) rescanIfChanged(ctx context.Context) error {
	s.setPhase(PhaseScanning)
	var errs []error
	for _, gameID := range slices.Sorted(maps.Keys(s.dirs())) {
		root := s.dirs()[gameID]
		if !available(root) {
			continue
		}
		songs, err := s.store.ListSongsByGame(ctx, gameID)
		if err != nil {
			return err
		}
		gone := slices.ContainsFunc(songs, func(song db.Song) bool {
			_, err := os.Lstat(filepath.Join(root, filepath.FromSlash(song.FilePath)))
			return errors.Is(err, fs.ErrNotExist)
		})
		back, err := s.reappeared(ctx, gameID, root, songs)
		if err != nil {
			return err
		}
		if gone || back {
			_, err := scanner.ScanAndSync(ctx, s.store, gameID, root)
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
