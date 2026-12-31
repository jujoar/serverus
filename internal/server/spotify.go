package server

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"serverus/internal/db"
	"serverus/internal/providers"
	"serverus/internal/spotify"
)

// WithSpotify replaces the client that reads playlists.
func WithSpotify(client *spotify.Client) Option {
	return func(s *server) { s.spotify = client }
}

type spotifyTrack struct {
	spotify.Track
	InLibrary bool `json:"in_library"`
}

// Why a playlist could not be read, each with the status and code it is told by.
var spotifyFailures = []struct {
	err    error
	status int
	code   string
}{
	{spotify.ErrURL, http.StatusBadRequest, "spotify_url"},
	{spotify.ErrUnavailable, http.StatusNotFound, "spotify_unavailable"},
	{spotify.ErrFormat, http.StatusBadGateway, "spotify_format"},
	{spotify.ErrEmpty, http.StatusUnprocessableEntity, "spotify_empty"},
	{spotify.ErrBusy, http.StatusTooManyRequests, "spotify_busy"},
}

func (s *server) spotifyError(w http.ResponseWriter, err error) {
	for _, f := range spotifyFailures {
		if errors.Is(err, f.err) {
			if f.err == spotify.ErrFormat {
				s.logger.Error("spotify page not understood", "err", err)
			}
			writeErrorCode(w, f.status, f.code, f.err.Error())
			return
		}
	}
	s.logger.Warn("spotify unreachable", "err", err)
	writeErrorCode(w, http.StatusBadGateway, "spotify_unreachable", "Spotify could not be reached")
}

// spotifyPlaylist handles POST /api/games/{gameId}/spotify/playlist: the tracks
// of a public playlist, and which the library already has.
func (s *server) spotifyPlaylist(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	id, err := spotify.PlaylistID(req.URL)
	if err != nil {
		s.spotifyError(w, err)
		return
	}
	playlist, err := s.spotify.Playlist(r.Context(), id)
	if err != nil {
		s.spotifyError(w, err)
		return
	}
	library, err := s.libraryIndex(r.Context(), gameID)
	if err != nil {
		internalError(w, err)
		return
	}
	tracks := make([]spotifyTrack, len(playlist.Tracks))
	for i, t := range playlist.Tracks {
		tracks[i] = spotifyTrack{t, library.has(t.Title, t.Artists)}
	}
	writeJSON(w, http.StatusOK, map[string]any{"title": playlist.Title, "tracks": tracks, "max_tracks": spotify.MaxTracks})
}

// libraryIndex holds the artists of each library song, by its folded title.
type libraryIndex map[string][]string

func (s *server) libraryIndex(ctx context.Context, gameID string) (libraryIndex, error) {
	songs, err := s.store.ListSongsByGame(ctx, gameID)
	if err != nil {
		return nil, err
	}
	index := libraryIndex{}
	for _, song := range songs {
		index.add(song)
	}
	return index, nil
}

func (index libraryIndex) add(song db.Song) {
	title := providers.Fold(providers.CleanTitle(song.Title))
	index[title] = append(index[title], song.Artist)
}

func (index libraryIndex) has(title string, artists []string) bool {
	return slices.ContainsFunc(index[providers.Fold(providers.CleanTitle(title))], func(artist string) bool {
		return sameArtist(artist, artists)
	})
}

// sameArtist reports whether a chart's artist is one of a track's, all of them,
// or names the first among others, as in "Artist ft. Another".
func sameArtist(artist string, artists []string) bool {
	if len(artists) == 0 {
		return false
	}
	found := providers.Fold(artist)
	if found == providers.Fold(strings.Join(artists, " ")) ||
		slices.ContainsFunc(artists, func(a string) bool { return found == providers.Fold(a) }) {
		return true
	}
	return strings.Contains(" "+found+" ", " "+providers.Fold(artists[0])+" ")
}

// sameSong reports whether a chart is of the track's song.
func sameSong(r providers.SearchResult, title string, artists []string) bool {
	return providers.Fold(providers.CleanTitle(r.Title)) == providers.Fold(providers.CleanTitle(title)) &&
		sameArtist(r.Artist, artists)
}
