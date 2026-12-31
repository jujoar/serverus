package spotify

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const id = "37i9dQZF1DXcBWIGoYBM5M"

func TestPlaylistID(t *testing.T) {
	for _, ok := range []string{
		"https://open.spotify.com/playlist/" + id, "http://open.spotify.com/playlist/" + id + "/",
		" https://OPEN.SPOTIFY.COM/intl-es/playlist/" + id + "?si=abc ", "https://open.spotify.com/embed/playlist/" + id,
	} {
		if got, err := PlaylistID(ok); err != nil || got != id {
			t.Errorf("%q: %q %v", ok, got, err)
		}
	}
	for _, bad := range []string{
		"", id, "open.spotify.com/playlist/" + id, "spotify:playlist:" + id, "ftp://open.spotify.com/playlist/" + id,
		"https://spotify.com/playlist/" + id, "https://open.spotify.com.evil.example/playlist/" + id,
		"https://evil.example/open.spotify.com/playlist/" + id, "https://open.spotify.com@evil.example/playlist/" + id,
		"https://user@open.spotify.com/playlist/" + id, "https://open.spotify.com:8443/playlist/" + id,
		"https://open.spotify.com./playlist/" + id, "http://127.0.0.1/playlist/" + id, "http://[::1]/playlist/" + id,
		"https://spotify.link/abc", "https://open.spotify.com/album/" + id, "https://open.spotify.com/playlist/short",
		"https://open.spotify.com/playlist/" + id + "/../../x", "https://open.spotify.com/playlist/%2e%2e%2fadmin00000000",
	} {
		if got, err := PlaylistID(bad); !errors.Is(err, ErrURL) {
			t.Errorf("%q was accepted as %q", bad, got)
		}
	}
}

func embed(props string) string {
	return `<html><body><script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":` + props + `}}</script></body></html>`
}

func playlistPage(tracks ...string) string {
	return embed(`{"state":{"data":{"entity":{"type":"playlist","name":"Mix","trackList":[` + strings.Join(tracks, ",") + `]}}}}`)
}

func client(t *testing.T, serve http.HandlerFunc) *Client {
	t.Helper()
	ts := httptest.NewServer(serve)
	t.Cleanup(ts.Close)
	c := NewClient()
	c.BaseURL = ts.URL
	return c
}

func body(page string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, page) }
}

func TestPlaylist(t *testing.T) {
	var path string
	page := playlistPage(
		"{\"title\":\"One\",\"subtitle\":\"Tyler, The Creator,\\u00a0Kali Uchis\",\"duration\":225834,\"entityType\":\"track\"}",
		`{"title":"An episode","subtitle":"Show","entityType":"episode"}`,
		`{"title":" ","subtitle":"x","entityType":"track"}`,
		`{"title":"Two","subtitle":"Band","entityType":"track"}`)
	c := client(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		fmt.Fprint(w, page)
	})
	got, err := c.Playlist(t.Context(), id)
	if err != nil || path != "/embed/playlist/"+id || got.Title != "Mix" || len(got.Tracks) != 2 {
		t.Fatalf("%q: %+v %v", path, got, err)
	}
	first := got.Tracks[0]
	if first.Title != "One" || !slices.Equal(first.Artists, []string{"Tyler, The Creator", "Kali Uchis"}) ||
		first.Artist != "Tyler, The Creator, Kali Uchis" || first.DurationMS != 225834 {
		t.Errorf("track: %+v", first)
	}

	long := slices.Repeat([]string{`{"title":"T","subtitle":"A"}`}, MaxTracks+20)
	if got, err := client(t, body(playlistPage(long...))).Playlist(t.Context(), id); err != nil || len(got.Tracks) != MaxTracks {
		t.Errorf("cap: %d %v", len(got.Tracks), err)
	}
}

func TestPlaylistFailures(t *testing.T) {
	status := func(code int) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }
	}
	for name, c := range map[string]struct {
		serve http.HandlerFunc
		want  error
	}{
		// The live site answers 200 with a status inside for what it will not show.
		"private":    {body(embed(`{"status":404,"title":"Page not found"}`)), ErrUnavailable},
		"404":        {status(404), ErrUnavailable},
		"busy":       {status(429), ErrBusy},
		"no data":    {body("<html><body>Hello</body></html>"), ErrFormat},
		"bad JSON":   {body(`<script id="__NEXT_DATA__" type="application/json">{"props":</script>`), ErrFormat},
		"new layout": {body(embed(`{"state":{}}`)), ErrFormat},
		"not a list": {body(embed(`{"state":{"data":{"entity":{"type":"album","trackList":[]}}}}`)), ErrFormat},
		"empty":      {body(playlistPage()), ErrEmpty},
		"too large":  {body(strings.Repeat("x", maxPage+1)), ErrFormat},
	} {
		if _, err := client(t, c.serve).Playlist(t.Context(), id); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	// A redirect is not followed, wherever it leads.
	followed := false
	other := client(t, func(http.ResponseWriter, *http.Request) { followed = true })
	moved := client(t, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, other.BaseURL, http.StatusFound) })
	if _, err := moved.Playlist(t.Context(), id); err == nil || followed {
		t.Errorf("redirect: %v, followed %v", err, followed)
	}
}
