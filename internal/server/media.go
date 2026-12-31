package server

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"time"

	"serverus/internal/media"
	"serverus/internal/providers"
)

// audioInfo is what a player needs before it asks for the streams.
type audioInfo struct {
	Tracks  []string `json:"tracks"`   // the content type of each, the leading one first
	Clip    bool     `json:"clip"`     // a short preview rather than the whole song
	StartMS int      `json:"start_ms"` // where the charter put the preview of a whole song
}

// localSong loads what can be played and shown of {songId}, writing the error
// response on failure.
func (s *server) localSong(w http.ResponseWriter, r *http.Request) (media.Song, bool) {
	var none media.Song
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return none, false
	}
	id, err := strconv.ParseInt(r.PathValue("songId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid song id")
		return none, false
	}
	song, found, err := s.store.GetSong(r.Context(), id)
	if err != nil {
		internalError(w, err)
		return none, false
	}
	if !found || song.GameID != gameID {
		writeError(w, http.StatusNotFound, "song not found")
		return none, false
	}
	full, info, err := resolve(s.songsDirs()[gameID], song.FilePath)
	if err == nil && info.IsDir() != (song.FileType == "folder") {
		err = fs.ErrNotExist
	}
	var loaded media.Song
	if err == nil {
		loaded, err = media.Load(full, info.IsDir())
	}
	switch {
	case errors.Is(err, errUnsafePath):
		writeError(w, http.StatusBadRequest, "unsafe song path")
	case errors.Is(err, fs.ErrNotExist):
		writeError(w, http.StatusNotFound, "song file not found")
	case isFileError(err):
		internalError(w, err)
	case err != nil:
		writeError(w, http.StatusUnprocessableEntity, "the song cannot be read")
	default:
		return loaded, true
	}
	return none, false
}

// serveMedia streams content with Range support.
func serveMedia(w http.ResponseWriter, r *http.Request, contentType, cache, etag string, modified time.Time, content io.ReadSeeker) {
	h := w.Header()
	h.Set("Content-Type", contentType)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", cache)
	if etag != "" {
		h.Set("ETag", etag)
	}
	http.ServeContent(w, r, "", modified, content)
}

func assetTag(a media.Asset) string {
	return fmt.Sprintf(`"%x-%x"`, a.ModTime.UnixNano(), a.Size)
}

func (s *server) songArt(w http.ResponseWriter, r *http.Request) {
	song, ok := s.localSong(w, r)
	if !ok {
		return
	}
	if song.Art == nil {
		writeError(w, http.StatusNotFound, "no album art")
		return
	}
	a := *song.Art
	serveMedia(w, r, media.ContentType(a.Name), "private, max-age=3600", assetTag(a), a.ModTime, a.Open())
}

func (s *server) songAudio(w http.ResponseWriter, r *http.Request) {
	song, ok := s.localSong(w, r)
	if !ok {
		return
	}
	info := audioInfo{Clip: song.Clip, StartMS: song.PreviewStartMS}
	for _, a := range song.Audio {
		info.Tracks = append(info.Tracks, media.ContentType(a.Name))
	}
	writeAudioInfo(w, info)
}

func writeAudioInfo(w http.ResponseWriter, info audioInfo) {
	if len(info.Tracks) == 0 {
		writeError(w, http.StatusNotFound, "this song has no audio")
		return
	}
	writeJSON(w, http.StatusOK, info)
}

// trackIndex reads {track} against the number of tracks there are.
func trackIndex(w http.ResponseWriter, r *http.Request, count int) (int, bool) {
	i, err := strconv.Atoi(r.PathValue("track"))
	if err != nil || i < 0 || i >= count {
		writeError(w, http.StatusNotFound, "track not found")
		return 0, false
	}
	return i, true
}

func (s *server) songTrack(w http.ResponseWriter, r *http.Request) {
	song, ok := s.localSong(w, r)
	if !ok {
		return
	}
	i, ok := trackIndex(w, r, len(song.Audio))
	if !ok {
		return
	}
	a := song.Audio[i]
	serveMedia(w, r, media.ContentType(a.Name), "private, no-cache", assetTag(a), a.ModTime, a.Open())
}

// preview asks the provider for the audio of {songId}, writing the error
// response on failure.
func (s *server) preview(w http.ResponseWriter, r *http.Request) (providers.Preview, bool) {
	var none providers.Preview
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return none, false
	}
	p, ok := s.provider(w, gameID, r.URL.Query().Get("provider"))
	if !ok {
		return none, false
	}
	previewer, ok := p.(providers.Previewer)
	if !ok {
		writeError(w, http.StatusNotFound, "this provider has no previews")
		return none, false
	}
	preview, err := previewer.Preview(r.Context(), r.PathValue("songId"))
	switch {
	case errors.Is(err, providers.ErrNoSong):
		writeError(w, http.StatusNotFound, "song not found")
	case err != nil:
		s.logger.Warn("preview failed", "provider_id", p.ProviderID(), "err", err)
		writeError(w, http.StatusBadGateway, "the preview could not be loaded")
	default:
		return preview, true
	}
	return none, false
}

func (s *server) previewAudio(w http.ResponseWriter, r *http.Request) {
	preview, ok := s.preview(w, r)
	if !ok {
		return
	}
	info := audioInfo{Clip: preview.Clip}
	for _, track := range preview.Tracks {
		info.Tracks = append(info.Tracks, track.Type)
	}
	writeAudioInfo(w, info)
}

func (s *server) previewTrack(w http.ResponseWriter, r *http.Request) {
	preview, ok := s.preview(w, r)
	if !ok {
		return
	}
	i, ok := trackIndex(w, r, len(preview.Tracks))
	if !ok {
		return
	}
	stream := preview.Tracks[i].Open(r.Context())
	defer stream.Close()
	// The ID is a hash of the content, so a stream never changes.
	etag := fmt.Sprintf(`"%s-%d"`, r.PathValue("songId"), i)
	serveMedia(w, r, preview.Tracks[i].Type, "private, max-age=86400", etag, time.Time{}, stream)
}
