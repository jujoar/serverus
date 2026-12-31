package server

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strconv"
	"time"

	"serverus/internal/auth"
	"serverus/internal/db"
	"serverus/internal/media"
	"serverus/internal/recycle"
	"serverus/internal/scanner"
)

// writeRecycleError reports a song that stayed on disk because it could not go
// to the Recycle Bin.
func writeRecycleError(w http.ResponseWriter, err error) {
	code := "recycle_failed"
	if errors.Is(err, recycle.ErrUnavailable) {
		code = "recycle_unavailable"
	}
	writeErrorCode(w, http.StatusConflict, code, err.Error())
}

// deleteSong removes a song from disk, then from the catalog. Play history
// stays. The files go to the Recycle Bin unless this node deletes for good.
func (s *server) deleteSong(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.queueGame(w, r); !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("songId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid song id")
		return
	}
	defer scanner.Lock()() // or a running scan could restore the song

	gameID, root, songs, ok := s.gameSongs(w, r)
	if !ok {
		return
	}
	i := slices.IndexFunc(songs, func(song db.Song) bool { return song.ID == id })
	if i < 0 {
		writeError(w, http.StatusNotFound, "song not found")
		return
	}
	song := songs[i]

	// An unmounted drive must not look like an already deleted song.
	if _, err := os.Stat(root); err != nil {
		internalError(w, fmt.Errorf("songs dir unavailable: %w", err))
		return
	}
	full, info, err := resolve(root, song.FilePath)
	switch {
	case errors.Is(err, errUnsafePath):
		writeError(w, http.StatusBadRequest, "unsafe song path")
		return
	case errors.Is(err, fs.ErrNotExist): // already gone
	case err != nil:
		internalError(w, err)
		return
	case info.IsDir() != (song.FileType == "folder"):
		writeError(w, http.StatusConflict, "song changed on disk, rescan first")
		return
	default:
		// Peers need the hash to delete copies stored under another name.
		if song.KnownHash() == "" {
			scanned, err := scanner.ScanOne(gameID, os.DirFS(root), song.FilePath, info.IsDir())
			if err != nil {
				internalError(w, err)
				return
			}
			song.FileHash = scanned.FileHash
		}
		// Waits for a player reading the song, which Windows would not delete.
		release := media.Exclusive()
		err := recycle.Remove(full, s.permanentDelete())
		release()
		switch {
		case errors.Is(err, recycle.ErrUnavailable) || errors.Is(err, recycle.ErrFailed):
			writeRecycleError(w, err)
			return
		case err != nil && !errors.Is(err, fs.ErrNotExist):
			internalError(w, fmt.Errorf("remove song: %w", err))
			return
		}
	}
	if _, _, err := s.store.DeleteSong(context.WithoutCancel(r.Context()), gameID, id); err != nil {
		internalError(w, err)
		return
	}
	if err := s.store.RecordSongDeletion(context.WithoutCancel(r.Context()), song, time.Now()); err != nil {
		internalError(w, err)
		return
	}
	user, _ := auth.UserFromContext(r.Context())
	s.logger.Info("song deleted", "user", user.Username, "game_id", gameID, "song_id", id, "file_path", song.FilePath)
	writeJSON(w, http.StatusOK, map[string]any{"game_id": gameID, "song_id": id, "file_path": song.FilePath})
}

func (s *server) scanStatus(w http.ResponseWriter, r *http.Request) {
	if gameID, ok := s.queueGame(w, r); ok {
		writeJSON(w, http.StatusOK, scanner.Progress(gameID))
	}
}

func (s *server) rescan(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	// A scan cut short by a disconnect would only waste the work.
	n, err := scanner.ScanAndSync(context.WithoutCancel(r.Context()), s.store, gameID, s.cfg.Server.SongsDirs[gameID])
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"game_id": gameID, "synced": n})
}
