package server

import (
	"context"
	"encoding/json"
	"strings"
	"sync"

	"serverus/internal/db"
	"serverus/internal/providers"
)

// downloadChart is what a search told of a chart, shown for a download that has
// no library song: one still queued, failed, or deleted since. Its fields are
// named as in manifestSong.
type downloadChart struct {
	Album       string            `json:"album"`
	Genre       string            `json:"genre"`
	Year        string            `json:"year"`
	DurationMS  int64             `json:"duration_ms,omitempty"`
	Instruments []chartInstrument `json:"instruments"` // null if the search did not tell
	AlbumArtURL string            `json:"album_art_url,omitempty"`
}

func chartOf(r providers.SearchResult) downloadChart {
	chart := downloadChart{Album: r.Album, Genre: r.Genre, Year: r.Year,
		DurationMS: int64(r.DurationMS), AlbumArtURL: r.AlbumArtURL}
	plain(&chart.Album, &chart.Genre, &chart.Year)
	for _, in := range r.Instruments {
		instrument := chartInstrument{Name: in.Name, Intensity: in.Intensity, Drums: in.Drums}
		for _, track := range in.Tracks {
			instrument.Tracks = append(instrument.Tracks, chartTrack{track.Difficulty})
		}
		chart.Instruments = append(chart.Instruments, instrument)
	}
	return chart
}

// The most charts remembered; past it, all are forgotten.
const maxSeenCharts = 2000

// seenCharts keeps what recent searches told of their charts, so that a download
// queued from one keeps it. What is queued has its own copy, so a restart only
// forgets what has not been queued.
type seenCharts struct {
	mu     sync.Mutex
	charts map[[2]string]string // JSON of downloadChart by provider and song ID
}

func (c *seenCharts) add(results []providers.SearchResult) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.charts == nil || len(c.charts)+len(results) > maxSeenCharts {
		c.charts = map[[2]string]string{}
	}
	for _, r := range results {
		if raw, err := json.Marshal(chartOf(r)); err == nil {
			c.charts[[2]string{r.ProviderID, r.ProviderSongID}] = string(raw)
		}
	}
}

// get is "" for a chart no search has told of.
func (c *seenCharts) get(providerID, songID string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.charts[[2]string{providerID, songID}]
}

// downloadIndex finds the song each completed download became.
type downloadIndex struct {
	byPath map[string]db.Song
	byName map[string][]db.Song // by songKey
}

func indexSongs(songs []db.Song) downloadIndex {
	index := downloadIndex{byPath: map[string]db.Song{}, byName: map[string][]db.Song{}}
	for _, song := range songs {
		index.byPath[song.FilePath] = song
		key := songKey(song.Title, song.Artist)
		index.byName[key] = append(index.byName[key], song)
	}
	return index
}

// find looks for the song where the download landed, and else, as for one moved
// since or downloaded before that was recorded, by its names. Another charter's
// chart of the song is not it; without a charter only a single match is.
func (l downloadIndex) find(d db.Download) (db.Song, bool) {
	if song, ok := l.byPath[d.FilePath]; ok {
		return song, true
	}
	if strings.TrimSpace(d.Title) == "" {
		return db.Song{}, false
	}
	named := l.byName[songKey(d.Title, d.Artist)]
	if strings.TrimSpace(d.Charter) == "" {
		if len(named) == 1 {
			return named[0], true
		}
		return db.Song{}, false
	}
	charter := providers.Fold(d.Charter)
	for _, song := range named {
		if providers.Fold(song.Charter) == charter {
			return song, true
		}
	}
	return db.Song{}, false
}

// describeDownloads adds to each view, in the order of downloads, what its
// search told and, once completed, its library song.
func (s *server) describeDownloads(ctx context.Context, gameID string, downloads []db.Download, views []downloadView) error {
	completed := false
	for i, d := range downloads {
		var chart downloadChart
		if d.ProviderID != catalogProvider && d.Meta != "" && json.Unmarshal([]byte(d.Meta), &chart) == nil {
			views[i].Chart = &chart
		}
		completed = completed || d.Status == db.StatusCompleted
	}
	if !completed {
		return nil
	}
	songs, err := s.store.ListSongsByGame(ctx, gameID)
	if err != nil {
		return err
	}
	index := indexSongs(songs)
	var listed []*manifestSong
	for i, d := range downloads {
		// A catalog download is of a song only if it says where it put a video.
		if d.Status != db.StatusCompleted || (d.ProviderID == catalogProvider && d.FilePath == "") {
			continue
		}
		if song, ok := index.find(d); ok {
			plain(&song.Title, &song.Artist, &song.Album, &song.Charter)
			row := listedSong(song)
			views[i].Song = &row
			listed = append(listed, &row)
		} else {
			views[i].Gone = d.FilePath != ""
		}
	}
	_, err = s.describeCharts(ctx, s.cfg.Server.SongsDirs[gameID], songs, listed)
	return err
}
