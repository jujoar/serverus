package server

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"strconv"

	"serverus/internal/db"
	"serverus/internal/diskspace"
	"serverus/internal/recycle"
	"serverus/internal/scanner"
	"serverus/internal/visuals"
)

const maxVideoUpload = 8 << 30

// videoSong loads the folder song {id} whose video is to be changed, writing the
// error response on failure.
func (s *server) videoSong(w http.ResponseWriter, r *http.Request) (db.Song, string, bool) {
	var none db.Song
	if s.readOnly() {
		writeErrorCode(w, http.StatusForbidden, "read_only_node", "this node is read-only: edit songs on a read-write node")
		return none, "", false
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid song id")
		return none, "", false
	}
	song, found, err := s.store.GetSong(r.Context(), id)
	if err != nil {
		internalError(w, err)
		return none, "", false
	}
	root := s.songsDirs()[song.GameID]
	switch {
	case !found || root == "" || !s.cfg.Mode.IsActiveNode():
		writeError(w, http.StatusNotFound, "song not found")
	case song.FileType != "folder":
		writeErrorCode(w, http.StatusConflict, "video_sng", ".sng packages cannot take a video file")
	default:
		return song, root, true
	}
	return none, "", false
}

// songFolder is where a folder song is on disk. The caller holds scanner.Lock.
func songFolder(root, path string) (string, error) {
	full, info, err := resolve(root, path)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && (!info.IsDir() || !scanner.IsSong(root, path))) {
		err = errSongChanged
	}
	return full, err
}

// finishVideo re-indexes a song whose files changed and answers with its video.
// Peers fetch the song again only if its chart changed, as with a new
// video_start_time, and the video only if they ask for song videos.
func (s *server) finishVideo(w http.ResponseWriter, r *http.Request, root, full string, song db.Song, changed bool) {
	if changed {
		updated, err := scanner.ScanOne(song.GameID, os.DirFS(root), song.FilePath, true)
		if err == nil {
			err = s.store.UpsertSong(context.WithoutCancel(r.Context()), updated)
		}
		if err != nil {
			internalError(w, err)
			return
		}
		s.logger.Info("song video changed", "game_id", song.GameID, "file_path", song.FilePath)
		s.triggerSync()
	}
	video, found, err := visuals.FindSongVideo(full)
	if err != nil {
		internalError(w, err)
		return
	}
	body := map[string]any{"song_id": song.ID, "video": nil}
	if found {
		body["video"] = video
	}
	writeJSON(w, http.StatusOK, body)
}

// writeVideoError reports a song folder that could not be changed.
func (s *server) writeVideoError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errUnsafePath):
		writeError(w, http.StatusBadRequest, "unsafe song path")
	case errors.Is(err, errSongChanged):
		writeErrorCode(w, http.StatusConflict, "song_changed", err.Error())
	case errors.Is(err, recycle.ErrUnavailable) || errors.Is(err, recycle.ErrFailed):
		writeRecycleError(w, err)
	case diskspace.IsDiskFull(err):
		writeErrorCode(w, http.StatusInsufficientStorage, "visual_disk_full", err.Error())
	default:
		s.logger.Warn("song video could not be changed", "err", err)
		writeErrorCode(w, http.StatusConflict, "song_in_use", songInUse)
	}
}

// describeVideos fills in the background video of each listed folder song.
func describeVideos(root string, byID map[int64]db.Song, listed []*manifestSong) {
	for _, l := range listed {
		song := byID[l.ID]
		if song.FileType != "folder" {
			continue
		}
		full, info, err := resolve(root, song.FilePath)
		if err != nil || !info.IsDir() {
			continue
		}
		if video, found, err := visuals.FindSongVideo(full); err == nil && found {
			l.Video = &video
		}
	}
}
