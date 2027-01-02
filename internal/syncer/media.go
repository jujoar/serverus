package syncer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/diskspace"
	"serverus/internal/mediasync"
)

// Media are only ever added: a file that is here is never replaced or removed by
// a peer, and one deleted here is not copied again.

// A peer may have large videos to hash before it answers.
const inventoryTimeout = 10 * time.Minute

// mediaItem is one file to copy from a peer.
type mediaItem struct {
	name   string
	size   int64
	wanted func(config.MediaSync) bool // its toggle may be turned off meanwhile
	fetch  func(context.Context) error
}

// syncMedia copies from a peer the visuals and song videos this node asks for.
func (s *Syncer) syncMedia(ctx context.Context, p db.Peer, state State, full *bool) error {
	want := s.cfg.Live().MediaSync
	if *full || !want.Any() || ctx.Err() != nil || !slices.Contains(state.Features, mediasync.Feature) {
		return nil
	}
	s.setPhase(PhaseMedia)
	var inventory mediasync.Inventory
	timed, cancel := context.WithTimeout(ctx, inventoryTimeout)
	defer cancel()
	nodeID, err := s.fetchSealed(timed, s.patient, p, "/api/mesh/media", mediasync.Query(want), &inventory)
	if err == nil && nodeID != state.NodeID {
		err = fmt.Errorf("%w: unexpected node ID", errUntrusted)
	}
	if err != nil {
		return fmt.Errorf("media inventory: %w", err)
	}

	lib := s.library()
	items, errVisuals := s.planVisuals(ctx, p, lib, want, inventory.Visuals)
	videos, errVideos := s.planSongVideos(ctx, p, lib, want, inventory.SongVideos)
	items = append(items, videos...)
	var bytes int64
	for _, item := range items {
		bytes += item.size
	}
	s.addMedia(len(items), bytes)

	errs := []error{errVisuals, errVideos}
	for _, item := range items {
		var err error
		if item.wanted(s.cfg.Live().MediaSync) {
			err = item.fetch(ctx)
		}
		s.mediaDone()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil {
			continue
		}
		errs = append(errs, fmt.Errorf("copy %q: %w", item.name, err))
		if diskspace.IsDiskFull(err) {
			*full = true
			errs = append(errs, s.reportFull(ctx, err))
			break
		}
	}
	return errors.Join(errs...)
}

func (s *Syncer) library() mediasync.Library {
	home, _ := os.UserHomeDir()
	return mediasync.Library{Store: s.store, SongsDirs: s.dirs(),
		CustomDir: mediasync.CustomDir(s.cfg.Live().CustomDir, s.dirs()["clone-hero"], home)}
}
