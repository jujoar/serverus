package syncer

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"serverus/internal/db"
	"serverus/internal/diskspace"
)

// wanted picks the songs of a peer that this node lacks or has an older copy of.
// From a seed, only lacking ones: it never changes a song this node has.
func (s *Syncer) wanted(ctx context.Context, remote []Song) ([]Song, error) {
	blocked, err := s.blocked(ctx)
	if err != nil {
		return nil, err
	}
	stored, err := s.store.ListTombstones(ctx, zeroTime)
	if err != nil {
		return nil, err
	}
	deleted := indexTombs(stored)

	byPath := map[string]db.Song{} // by song key
	hashes := map[string]bool{}    // by hash key
	unhashed := map[Song]bool{}    // game and size of songs still being indexed
	for _, gameID := range slices.Sorted(maps.Keys(s.dirs())) {
		songs, err := s.store.ListSongsByGame(ctx, gameID)
		if err != nil {
			return nil, err
		}
		for _, song := range songs {
			byPath[db.SongKey(gameID, song.FilePath)] = song
			hashes[db.SongKey(gameID, song.FileHash)] = true
			if song.FileHash == "" {
				unhashed[Song{GameID: gameID, Size: song.FileSize}] = true
			}
		}
	}

	var list []Song
	for _, r := range remote {
		root := s.dirs()[r.GameID]
		if root == "" || !available(root) || r.Size < 0 ||
			(!r.IsFolder && !strings.EqualFold(path.Ext(r.Path), ".sng")) ||
			blocked[tombKey(db.EntitySong, r.GameID, r.Path)] || blocked[tombKey(db.EntitySongHash, r.GameID, r.Hash)] ||
			len(deleted.covering(r.GameID, r.Path, r.Hash, r.ModifiedAt)) > 0 {
			continue
		}
		local, ok := byPath[db.SongKey(r.GameID, r.Path)]
		switch {
		case ok && r.seed:
		case ok && local.FileHash == "": // wait until it is hashed
		case !ok && unhashed[Song{GameID: r.GameID, Size: r.Size}]: // may be this song
		case ok && local.FileHash == r.Hash:
			// Adopted, so that a copy an admin chose to keep is kept here too.
			if r.ModifiedAt.After(local.ModifiedAt) {
				if err := s.store.SetSongModified(ctx, local.ID, r.ModifiedAt); err != nil {
					return nil, err
				}
			}
		case ok && !r.ModifiedAt.After(local.ModifiedAt):
		case !ok && hashes[db.SongKey(r.GameID, r.Hash)]: // the same song under another name
		default:
			list = append(list, r)
			hashes[db.SongKey(r.GameID, r.Hash)] = true
		}
	}
	return list, nil
}

// downloadSongs fetches the wanted songs. A full disk ends the cycle's downloads.
func (s *Syncer) downloadSongs(ctx context.Context, p db.Peer, remote []Song, full *bool) error {
	if *full {
		return nil
	}
	list, err := s.wanted(ctx, remote)
	if err != nil {
		return err
	}
	s.setPhase(PhaseDownloading)
	s.addWork(len(list))
	var errs []error
	for _, song := range list {
		err := s.fetchSong(ctx, p, song)
		s.workDone()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil {
			continue
		}
		errs = append(errs, fmt.Errorf("download %q: %w", song.Path, err))
		if diskspace.IsDiskFull(err) {
			*full = true
			errs = append(errs, s.reportFull(ctx, err))
			break
		}
	}
	return errors.Join(errs...)
}

// reportFull tells the admins that a full drive stopped the sync: once, not on
// every cycle.
func (s *Syncer) reportFull(ctx context.Context, cause error) error {
	if s.wasFull {
		return nil
	}
	return s.store.CreateNotification(ctx, db.Notification{TargetRole: db.RoleAdmin,
		Kind: db.KindDiskFull, Title: "Sync paused: disk full",
		Body: "Free up space on the drive Serverus writes to. " + cause.Error()})
}
