package syncer

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"serverus/internal/db"
	"serverus/internal/scanner"
)

// ErrNoBatch means there is no pending bulk delete with that ID.
var ErrNoBatch = errors.New("no pending bulk delete")

// Resolve confirms or cancels a paused deletion batch. Confirming applies it.
// Cancelling a local batch lets peers restore the songs; cancelling a peer's
// marks the local copies as newer, so they stay and go back to that peer.
func (s *Syncer) Resolve(ctx context.Context, batchID int64, confirm bool) error {
	defer scanner.Lock()() // scans and syncs must not change songs meanwhile
	batch, ok, err := s.store.GetPendingBulkDelete(ctx, batchID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNoBatch
	}
	for _, item := range batch.Songs {
		if err := s.resolveItem(ctx, batch, item, confirm); err != nil {
			return fmt.Errorf("resolve %q: %w", item.Path, err)
		}
	}
	status := db.BatchCancelled
	if confirm {
		status = db.BatchConfirmed
	}
	if err := s.store.CloseBulkDelete(ctx, batchID, status); err != nil {
		return err
	}
	s.Trigger()
	return nil
}

func (s *Syncer) resolveItem(ctx context.Context, batch db.BulkDelete, item db.BulkItem, confirm bool) error {
	songs, err := s.store.ListSongsByGame(ctx, item.GameID)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(songs, func(song db.Song) bool { return song.FilePath == item.Path })
	switch {
	case batch.Source == db.SourceLocal:
		// A song put back by hand stays, scanned again or not.
		if !confirm || i >= 0 || scanner.IsSong(s.dirs()[item.GameID], item.Path) {
			return nil
		}
		gone := db.Song{GameID: item.GameID, FilePath: item.Path, FileHash: item.Hash}
		return s.store.RecordSongDeletion(ctx, gone, batch.CreatedAt)
	case !confirm:
		if i < 0 {
			return nil
		}
		return s.store.SetSongModified(ctx, songs[i].ID, time.Now())
	}
	if i >= 0 && len(indexTombs(item.Tombstones).covering(item.GameID, item.Path, songs[i].FileHash, songs[i].ModifiedAt)) > 0 {
		if !available(s.dirs()[item.GameID]) {
			return errors.New("songs dir unavailable")
		}
		if err := s.removeSong(ctx, songs[i]); err != nil {
			return err
		}
	}
	for _, t := range item.Tombstones {
		if err := s.store.UpsertTombstone(ctx, t); err != nil {
			return err
		}
	}
	return nil
}
