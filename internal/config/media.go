package config

// MediaSync is what this computer copies from its peers beyond charts. All are
// off unless an admin turns them on, so that no device gets files it did not ask
// for.
type MediaSync struct {
	// VisualImages are highway and image background pictures.
	VisualImages bool `json:"sync_visuals_images,omitempty"`
	// VisualVideos are video backgrounds and video highways.
	VisualVideos bool `json:"sync_visuals_videos,omitempty"`
	// SongVideos are the video.* of song folders this computer already has.
	SongVideos bool `json:"sync_song_videos,omitempty"`
}

// Any reports whether anything is to be copied.
func (m MediaSync) Any() bool { return m.VisualImages || m.VisualVideos || m.SongVideos }
