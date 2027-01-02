package server

import (
	"net/http"

	"serverus/internal/config"
)

type mediaSyncView struct {
	VisualImages bool `json:"sync_visuals_images"`
	VisualVideos bool `json:"sync_visuals_videos"`
	SongVideos   bool `json:"sync_song_videos"`
}

func (s *server) mediaSyncView() mediaSyncView {
	m := s.cfg.Live().MediaSync
	return mediaSyncView{m.VisualImages, m.VisualVideos, m.SongVideos}
}

// getMediaSync tells what this node copies from its peers beyond charts.
func (s *server) getMediaSync(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.mediaSyncView())
}

// setMediaSync changes the toggles that are sent.
func (s *server) setMediaSync(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) {
		return
	}
	var req struct {
		VisualImages *bool `json:"sync_visuals_images"`
		VisualVideos *bool `json:"sync_visuals_videos"`
		SongVideos   *bool `json:"sync_song_videos"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	change := func(m *config.MediaSync) {
		for _, field := range []struct{ to, from *bool }{
			{&m.VisualImages, req.VisualImages}, {&m.VisualVideos, req.VisualVideos}, {&m.SongVideos, req.SongVideos},
		} {
			if field.from != nil {
				*field.to = *field.from
			}
		}
	}
	if s.saveSetting(w, func(c *config.Config) { change(&c.MediaSync) },
		func(l *config.Live) { change(&l.MediaSync) }) {
		s.triggerSync()
		writeJSON(w, http.StatusOK, s.mediaSyncView())
	}
}
