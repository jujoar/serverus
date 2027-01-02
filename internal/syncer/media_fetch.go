package syncer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"serverus/internal/db"
	"serverus/internal/diskspace"
	"serverus/internal/mediasync"
	"serverus/internal/scanner"
	"serverus/internal/visuals"
)

// mediaTemp names the temporary files of media being copied; scans skip them.
const mediaTemp = "sync"

// incoming counts a download as it arrives and gives up on a stalled one.
type incoming struct {
	r       io.Reader
	s       *Syncer
	idle    *time.Timer
	dir     string
	size    int64
	read    int64
	checked int64
}

func (in *incoming) Read(p []byte) (int, error) {
	n, err := in.r.Read(p)
	in.idle.Reset(idleTimeout)
	in.read += int64(n)
	in.s.mediaRead(int64(n))
	if in.read-in.checked >= recheckBytes {
		in.checked = in.read
		if serr := diskspace.CheckSpace(in.dir, uint64(max(in.size-in.read, 0))); serr != nil {
			return n, serr
		}
	}
	return n, err
}

// receive streams a file of a peer into a temporary file of dir, and returns it
// only if it is exactly the one announced. Nothing is left of any other.
func (s *Syncer) receive(ctx context.Context, p db.Peer, query url.Values, dir, sha string, size int64) (string, error) {
	if err := diskspace.CheckSpace(dir, uint64(size)); err != nil {
		return "", err
	}
	visuals.Sweep(dir, mediaTemp)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	idle := time.AfterFunc(idleTimeout, cancel)
	defer idle.Stop()
	resp, _, err := s.get(ctx, p, "/api/mesh/media/file", query)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	h := sha256.New()
	body := &incoming{r: io.LimitReader(resp.Body, size+1), s: s, idle: idle, dir: dir, size: size}
	tmp, n, err := visuals.WriteTemp(dir, mediaTemp, io.TeeReader(body, h))
	if err != nil {
		return "", err
	}
	if n != size || hex.EncodeToString(h.Sum(nil)) != sha {
		os.Remove(tmp)
		return "", errors.New("SHA-256 mismatch")
	}
	return tmp, nil
}

// remember records a file just copied, so that it is neither read again nor, if
// deleted, copied again.
func (s *Syncer) remember(ctx context.Context, path, sha string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	return s.store.SetMediaHash(context.WithoutCancel(ctx), path, sha, info.Size(), info.ModTime().UnixNano())
}

// fetchVisual copies one highway or background to target, which must be free.
func (s *Syncer) fetchVisual(ctx context.Context, p db.Peer, v mediasync.Visual, target string) error {
	dir := filepath.Dir(target)
	_, statErr := os.Stat(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if errors.Is(statErr, fs.ErrNotExist) {
		defer os.Remove(dir) // only if left empty
	}
	tmp, err := s.receive(ctx, p, url.Values{"category": {string(v.Category)}, "id": {v.ID}}, dir, v.SHA256, v.Size)
	if err != nil {
		return err
	}
	defer os.Remove(tmp) // gone already after the rename
	switch err := visuals.Place(tmp, target); {
	case errors.Is(err, fs.ErrExist): // it appeared meanwhile
		return nil
	case err != nil:
		return err
	}
	return s.remember(ctx, target, v.SHA256)
}

// fetchSongVideo copies a video into the folder of song, a song of this node.
func (s *Syncer) fetchSongVideo(ctx context.Context, p db.Peer, v mediasync.SongVideo, song db.Song, name string) error {
	root := s.dirs()[song.GameID]
	// Written beside the songs, not in the song folder: an open file there would
	// keep the song from being moved or deleted for as long as it takes.
	tmp, err := s.receive(ctx, p, url.Values{"game_id": {v.GameID}, "rel_path": {v.Path}}, root, v.SHA256, v.Size)
	if err != nil {
		return err
	}
	defer os.Remove(tmp) // gone already after the rename

	defer scanner.Lock()()
	// The song may have gone, moved or got a video while this arrived.
	if !scanner.IsSong(root, song.FilePath) {
		return nil
	}
	dir, err := safePath(root, song.FilePath)
	if err != nil {
		return err
	}
	if _, found, err := visuals.VideoFile(dir); found || err != nil {
		return err
	}
	target := filepath.Join(dir, name)
	switch err := visuals.Place(tmp, target); {
	case errors.Is(err, fs.ErrExist):
		return nil
	case err != nil:
		return err
	}
	s.logger.Info("song video copied", "game_id", song.GameID, "file_path", song.FilePath)
	return s.remember(ctx, target, v.SHA256)
}
