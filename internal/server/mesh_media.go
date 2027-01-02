package server

import (
	"context"
	"io/fs"
	"net/http"
	"path/filepath"
	"slices"
	"time"

	"serverus/internal/db"
	"serverus/internal/media"
	"serverus/internal/mediasync"
	"serverus/internal/visuals"
)

// How long one inventory request may go on hashing files not hashed yet. The
// rest are told at the next cycle.
const mediaHashBudget = 20 * time.Second

// meshMedia sends a peer the inventory it asks about, sealed like the state.
func (s *server) meshMedia(w http.ResponseWriter, r *http.Request) {
	lib := mediasync.Library{Store: s.store, CustomDir: s.customDir(), SongsDirs: s.songsDirs()}
	inventory, err := lib.Inventory(r.Context(), mediasync.FromQuery(r.URL.Query()), time.Now().Add(mediaHashBudget))
	if err != nil {
		internalError(w, err)
		return
	}
	s.writeSealed(w, r, inventory)
}

// songVideoOf is the background video of the folder song at rel.
func (s *server) songVideoOf(ctx context.Context, gameID, rel string) (string, fs.FileInfo, error) {
	root := s.songsDirs()[gameID]
	if root == "" {
		return "", nil, fs.ErrNotExist
	}
	songs, err := s.store.ListSongsByGame(ctx, gameID)
	if err != nil {
		return "", nil, err
	}
	if !slices.ContainsFunc(songs, func(song db.Song) bool { return song.FilePath == rel && song.FileType == "folder" }) {
		return "", nil, fs.ErrNotExist
	}
	dir, info, err := resolve(root, rel)
	if err != nil || !info.IsDir() {
		return "", nil, fs.ErrNotExist
	}
	video, found, err := visuals.VideoFile(dir)
	if err == nil && !found {
		err = fs.ErrNotExist
	}
	if err != nil {
		return "", nil, err
	}
	return filepath.Join(dir, video.Name()), video, nil
}

// meshMediaFile streams one visual or song video. Like a song, it is not signed:
// the peer checks the SHA-256 of the signed inventory.
func (s *server) meshMediaFile(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var full string
	var info fs.FileInfo
	var err error
	if c, id := visuals.Category(q.Get("category")), q.Get("id"); c != "" {
		// Only what is synced: nothing else of the folder is for peers.
		if !visuals.IsSyncImage(c, id) && !visuals.IsSyncVideo(c, id) {
			writeError(w, http.StatusBadRequest, "unsafe file name")
			return
		}
		full, info, err = visuals.Resolve(s.customDir(), c, id)
	} else {
		full, info, err = s.songVideoOf(r.Context(), q.Get("game_id"), q.Get("rel_path"))
	}
	if err != nil {
		writeVisualMissing(w, err)
		return
	}
	s.sending.Add(1) // an update waits for it
	defer s.sending.Add(-1)
	// Open only while being read, so that it can be deleted meanwhile.
	a := media.File(full, info)
	serveMedia(w, r, "application/octet-stream", "no-store", "", a.ModTime, a.Open())
}
