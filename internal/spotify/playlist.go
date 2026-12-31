// Package spotify reads the tracks of a public playlist from the page Spotify
// offers for embedding it. It needs no account or key, and the page is not an
// API: its layout may change without notice.
package spotify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"serverus/internal/version"
)

// Failures that the user can act on.
var (
	ErrURL         = errors.New("not a link to a Spotify playlist")
	ErrUnavailable = errors.New("the playlist is private or does not exist")
	ErrFormat      = errors.New("Spotify's page could not be read")
	ErrEmpty       = errors.New("the playlist has no songs")
	ErrBusy        = errors.New("Spotify is busy")
)

const (
	// MaxTracks is about as many as the embed page lists.
	MaxTracks = 100
	maxPage   = 4 << 20
	host      = "open.spotify.com"
)

// Track is one song of a playlist.
type Track struct {
	Title      string   `json:"title"`
	Artist     string   `json:"artist"` // all of them, as one text
	Artists    []string `json:"artists"`
	DurationMS int      `json:"duration_ms,omitempty"`
}

// Playlist is a public playlist, or its first tracks.
type Playlist struct {
	Title  string
	Tracks []Track
}

var playlistPath = regexp.MustCompile(`^(?:/intl-[a-zA-Z-]{2,10}|/embed)?/playlist/([A-Za-z0-9]{22})/?$`)

// PlaylistID returns the ID in raw, which must be a link to a playlist on
// open.spotify.com and nowhere else.
func PlaylistID(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	// Host, not Hostname: a port or a trailing dot is not the site either.
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || !strings.EqualFold(u.Host, host) {
		return "", ErrURL
	}
	m := playlistPath.FindStringSubmatch(u.Path)
	if m == nil {
		return "", ErrURL
	}
	return m[1], nil
}

// Client fetches playlists.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// NewClient returns a client of the live site.
func NewClient() *Client {
	return &Client{BaseURL: "https://" + host, HTTP: &http.Client{
		Timeout: 15 * time.Second,
		// The page is where it is asked for; nothing else is followed.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// Playlist reads the playlist with an ID from PlaylistID.
func (c *Client) Playlist(ctx context.Context, id string) (Playlist, error) {
	var none Playlist
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/embed/playlist/"+url.PathEscape(id), nil)
	if err != nil {
		return none, err
	}
	req.Header.Set("User-Agent", "Serverus/"+version.Current)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return none, fmt.Errorf("spotify: %w", err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return none, ErrUnavailable
	case http.StatusTooManyRequests:
		return none, ErrBusy
	default:
		return none, fmt.Errorf("spotify: %s", res.Status)
	}
	page, err := io.ReadAll(io.LimitReader(res.Body, maxPage+1))
	if err != nil {
		return none, fmt.Errorf("spotify: %w", err)
	}
	if len(page) > maxPage {
		return none, fmt.Errorf("%w: the page is too large", ErrFormat)
	}
	return parse(page)
}

var nextData = regexp.MustCompile(`(?s)<script id="__NEXT_DATA__"[^>]*>(.*?)</script>`)

// Spotify joins artists with a comma and a no-break space; a plain space is part
// of a name, as in "Tyler, The Creator".
const artistSeparator = ",\u00a0"

func parse(page []byte) (Playlist, error) {
	var none Playlist
	m := nextData.FindSubmatch(page)
	if m == nil {
		return none, ErrFormat
	}
	var data struct {
		Props struct {
			PageProps struct {
				Status int `json:"status"` // of a page that shows an error
				State  struct {
					Data struct {
						Entity struct {
							Type      string `json:"type"`
							Name      string `json:"name"`
							TrackList []struct {
								Title    string  `json:"title"`
								Subtitle string  `json:"subtitle"`
								Duration float64 `json:"duration"` // ms
								Kind     string  `json:"entityType"`
							} `json:"trackList"`
						} `json:"entity"`
					} `json:"data"`
				} `json:"state"`
			} `json:"pageProps"`
		} `json:"props"`
	}
	if err := json.Unmarshal(m[1], &data); err != nil {
		return none, fmt.Errorf("%w: %w", ErrFormat, err)
	}
	props := data.Props.PageProps
	entity := props.State.Data.Entity
	switch {
	case props.Status == http.StatusNotFound || props.Status == http.StatusForbidden:
		return none, ErrUnavailable
	case entity.Type != "playlist" || entity.TrackList == nil:
		return none, ErrFormat
	}
	out := Playlist{Title: entity.Name, Tracks: []Track{}}
	for _, t := range entity.TrackList {
		title := strings.TrimSpace(t.Title)
		// Podcast episodes have no chart.
		if title == "" || (t.Kind != "" && t.Kind != "track") || len(out.Tracks) == MaxTracks {
			continue
		}
		var artists []string
		for _, a := range strings.Split(t.Subtitle, artistSeparator) {
			if a = strings.TrimSpace(a); a != "" {
				artists = append(artists, a)
			}
		}
		out.Tracks = append(out.Tracks, Track{
			Title: title, Artists: artists, Artist: strings.Join(artists, ", "), DurationMS: int(max(t.Duration, 0)),
		})
	}
	if len(out.Tracks) == 0 {
		return none, ErrEmpty
	}
	return out, nil
}
