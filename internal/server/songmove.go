package server

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"serverus/internal/diskspace"
	"serverus/internal/media"
	"serverus/internal/scanner"
	"serverus/internal/songpath"
)

func writePathError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, songpath.ErrInvalid):
		writeErrorCode(w, http.StatusBadRequest, "invalid_path", err.Error())
	case errors.Is(err, songpath.ErrTooLong):
		writeErrorCode(w, http.StatusBadRequest, "path_too_long", err.Error())
	case errors.Is(err, songpath.ErrExists):
		writeErrorCode(w, http.StatusConflict, "path_taken", err.Error())
	case errors.Is(err, songpath.ErrInsideSong):
		writeErrorCode(w, http.StatusConflict, "inside_song", err.Error())
	default:
		internalError(w, err)
	}
}

// moveSong renames a song folder or moves it to another subfolder. The catalog
// entry moves with it, and peers are told that the old path is gone, so that
// they move their copy too.
func (s *server) moveSong(w http.ResponseWriter, r *http.Request) {
	if s.readOnly() {
		writeErrorCode(w, http.StatusForbidden, "read_only_node", "this node is read-only: move songs on a read-write node")
		return
	}
	var body struct {
		Folder string `json:"folder"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	defer scanner.Lock()()
	root, song, _, ok := s.librarySong(w, r)
	if !ok {
		return
	}
	if song.FileType != "folder" {
		writeErrorCode(w, http.StatusConflict, "sng_read_only", ".sng packages cannot be moved")
		return
	}
	done := func(path string) {
		writeJSON(w, http.StatusOK, map[string]any{"song_id": song.ID, "file_path": path})
	}
	if strings.TrimSpace(body.Folder) == song.FilePath {
		done(song.FilePath)
		return
	}
	to, err := songpath.Clean(body.Folder)
	if err == nil {
		to, err = songpath.Place(root, song.FilePath, to)
	}
	if err != nil {
		writePathError(w, err)
		return
	}
	if to == song.FilePath {
		done(to)
		return
	}
	// Waits for a player reading the song, whose folder Windows would not rename.
	release := media.Exclusive()
	err = songpath.Move(root, song.FilePath, to)
	release()
	var link *os.LinkError
	switch {
	case diskspace.IsDiskFull(err):
		writeError(w, http.StatusInsufficientStorage, err.Error())
		return
	case errors.As(err, &link):
		s.logger.Warn("song could not be moved", "file_path", song.FilePath, "to", to, "err", err)
		writeErrorCode(w, http.StatusConflict, "song_in_use", songInUse)
		return
	case err != nil:
		internalError(w, err)
		return
	}
	ctx := context.WithoutCancel(r.Context())
	if err := s.store.MoveSong(ctx, song.ID, to); err != nil {
		internalError(w, errors.Join(err, songpath.Move(root, to, song.FilePath)))
		return
	}
	// Only the old path is recorded as deleted: the catalog still has the hash.
	err = s.store.RecordSongDeletion(ctx, song, time.Now())
	if err == nil {
		// A song moved back must outlive the deletion of this path.
		_, err = s.store.ReviveSongs(ctx, song.GameID, []string{to})
	}
	if err != nil {
		internalError(w, err)
		return
	}
	s.logger.Info("song moved", "game_id", song.GameID, "file_path", song.FilePath, "to", to)
	s.triggerSync()
	done(to)
}
