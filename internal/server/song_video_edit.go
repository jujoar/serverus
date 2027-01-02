package server

import (
	"errors"
	"io"
	"net/http"
	"os"

	"serverus/internal/scanner"
	"serverus/internal/visuals"
)

// putSongVideo streams an upload into the song folder as video.<ext>, in place
// of any video there. A video_start_time field sets the offset too.
func (s *server) putSongVideo(w http.ResponseWriter, r *http.Request) {
	song, root, ok := s.videoSong(w, r)
	if !ok {
		return
	}
	parts, ok := uploadReader(w, r, maxVideoUpload)
	if !ok || !roomFor(w, r, root) {
		return
	}
	s.importing.Add(1) // an update must not restart the server now
	defer s.importing.Add(-1)
	visuals.Sweep(root, "video")

	var tmp, name string
	var start *int
	for {
		part, err := parts.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			s.writeUploadError(w, err)
			return
		}
		if part.FileName() == "" {
			if part.FormName() != "video_start_time" {
				continue
			}
			value, _ := io.ReadAll(io.LimitReader(part, 32))
			ms, ok := visuals.ParseStartMS(string(value))
			if !ok {
				writeErrorCode(w, http.StatusBadRequest, "invalid_value", "invalid video_start_time")
				return
			}
			start = &ms
		} else if tmp == "" {
			if name, err = visuals.SongVideoName(part.FileName()); err != nil {
				writeErrorCode(w, http.StatusBadRequest, "video_type", err.Error())
				return
			}
			// In the songs folder: the same drive, and scans ignore it.
			if tmp, _, err = visuals.WriteTemp(root, "video", part); err != nil {
				s.writeUploadError(w, err)
				return
			}
			defer os.Remove(tmp) // gone already after the rename
		}
	}
	if tmp == "" {
		writeError(w, http.StatusBadRequest, "no file in the upload")
		return
	}

	defer scanner.Lock()()
	full, err := songFolder(root, song.FilePath)
	if err == nil {
		err = visuals.InstallSongVideo(tmp, full, name, s.discard)
	}
	if err == nil && start != nil {
		_, err = visuals.SetStartMS(full, *start)
	}
	if err != nil {
		s.writeVideoError(w, err)
		return
	}
	s.finishVideo(w, r, root, full, song, true)
}

// setVideoOffset changes video_start_time in song.ini; 0 removes it.
func (s *server) setVideoOffset(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) {
		return
	}
	var req struct {
		Start *int `json:"video_start_time"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Start == nil || *req.Start < -visuals.MaxStartMS || *req.Start > visuals.MaxStartMS {
		writeErrorCode(w, http.StatusBadRequest, "invalid_value", "invalid video_start_time")
		return
	}
	defer scanner.Lock()()
	song, root, ok := s.videoSong(w, r)
	if !ok {
		return
	}
	full, err := songFolder(root, song.FilePath)
	changed := false
	if err == nil {
		changed, err = visuals.SetStartMS(full, *req.Start)
	}
	if err != nil {
		s.writeVideoError(w, err)
		return
	}
	s.finishVideo(w, r, root, full, song, changed)
}

// deleteSongVideo removes the song's video and the offset that was of it.
func (s *server) deleteSongVideo(w http.ResponseWriter, r *http.Request) {
	defer scanner.Lock()()
	song, root, ok := s.videoSong(w, r)
	if !ok {
		return
	}
	full, err := songFolder(root, song.FilePath)
	removed := 0
	if err == nil {
		removed, err = visuals.RemoveSongVideos(full, s.discard)
	}
	if err != nil {
		s.writeVideoError(w, err)
		return
	}
	if removed > 0 {
		if _, err := visuals.SetStartMS(full, 0); err != nil {
			s.writeVideoError(w, err)
			return
		}
	}
	s.finishVideo(w, r, root, full, song, removed > 0)
}
