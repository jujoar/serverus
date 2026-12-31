package server

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os"

	"serverus/internal/auth"
	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/doctor"
	"serverus/internal/recycle"
	"serverus/internal/scanner"
)

// maxDoctorDelete keeps one request, and the time the library is locked, small.
const maxDoctorDelete = 100

var errNotOneSong = errors.New("not one song: it is a pack or holds other songs")

// doctorScan looks for duplicate and broken songs. It only reads, so it neither
// locks the library nor changes the catalog.
func (s *server) doctorScan(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	report, err := doctor.Scan(r.Context(), s.songsDirs()[gameID])
	switch {
	case errors.Is(err, context.Canceled): // the client has gone
		return
	case err != nil:
		internalError(w, err)
		return
	}
	songs, err := s.store.ListSongsByGame(r.Context(), gameID)
	if err != nil {
		internalError(w, err)
		return
	}
	ids := make(map[string]int64, len(songs))
	for _, song := range songs {
		ids[song.FilePath] = song.ID
	}
	for i := range report.Broken {
		report.Broken[i].SongID = ids[report.Broken[i].Path]
	}
	for _, group := range report.Duplicates {
		for i := range group.Copies {
			group.Copies[i].SongID = ids[group.Copies[i].Path]
		}
	}
	writeJSON(w, http.StatusOK, struct {
		*doctor.Report
		ReadOnly  bool `json:"read_only"`
		InNetwork bool `json:"in_network"`
	}{report, s.readOnly(), s.cfg.HasNetwork()})
}

type removal struct {
	Path   string `json:"path"`
	Status string `json:"status"` // deleted or failed
	Code   string `json:"code,omitempty"`
}

// removalCode says why a song stayed; "" for a failure without words of its own.
func removalCode(err error) string {
	switch {
	case errors.Is(err, errUnsafePath):
		return "unsafe_path"
	case errors.Is(err, errNotOneSong):
		return "holds_songs"
	case errors.Is(err, errSongChanged):
		return "song_changed"
	case errors.Is(err, recycle.ErrUnavailable) || errors.Is(err, recycle.ErrFailed):
		return recycleCode(err)
	}
	return "delete_failed"
}

// doctorDelete removes what a scan listed, by path, as some of it is not in the
// catalog. Each succeeds or fails on its own. mode is what the admin was told
// would happen.
func (s *server) doctorDelete(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	var req struct {
		Paths []string `json:"paths"`
		Mode  string   `json:"mode"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if len(req.Paths) == 0 || len(req.Paths) > maxDoctorDelete {
		writeError(w, http.StatusBadRequest, "between 1 and 100 paths are required")
		return
	}
	// Never destroy files that were meant to be kept.
	if s.permanentDelete() && req.Mode != config.DeletePermanent {
		writeErrorCode(w, http.StatusConflict, "delete_mode_changed", "this node now deletes permanently")
		return
	}
	defer scanner.Lock()()
	_, root, songs, ok := s.gameSongs(w, r)
	if !ok {
		return
	}
	// An unmounted drive must not look like songs already deleted.
	if _, err := os.Stat(root); err != nil {
		internalError(w, err)
		return
	}
	byPath := make(map[string]db.Song, len(songs))
	for _, song := range songs {
		byPath[song.FilePath] = song
	}
	user, _ := auth.UserFromContext(r.Context())
	results, seen := []removal{}, map[string]bool{}
	for _, path := range req.Paths {
		if seen[path] {
			continue
		}
		seen[path] = true
		result := removal{Path: path, Status: "deleted"}
		// One song half deleted is worse than a client kept waiting.
		if err := s.removeEntry(context.WithoutCancel(r.Context()), root, path, byPath); err != nil {
			result.Status, result.Code = "failed", removalCode(err)
			s.logger.Warn("library doctor could not delete", "game_id", gameID, "file_path", path, "err", err)
		} else {
			s.logger.Info("song deleted", "user", user.Username, "game_id", gameID, "file_path", path)
		}
		results = append(results, result)
	}
	s.triggerSync()
	writeJSON(w, http.StatusOK, map[string]any{"results": results})
}

func (s *server) removeEntry(ctx context.Context, root, path string, byPath map[string]db.Song) error {
	song, listed := byPath[path]
	full, _, err := resolve(root, path)
	switch {
	case errors.Is(err, fs.ErrNotExist): // already gone
		if listed {
			return s.removeSong(ctx, root, song)
		}
		return nil
	case err != nil:
		return err
	case !doctor.Removable(root, path):
		return errNotOneSong
	case listed:
		return s.removeSong(ctx, root, song)
	}
	return s.discard(full)
}
