package server

import (
	"net/http"
	"slices"
	"strconv"
	"strings"

	"serverus/internal/db"
	"serverus/internal/visuals"
)

type manifestSong struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Album    string `json:"album"`
	Genre    string `json:"genre"`
	Year     string `json:"year"`
	Charter  string `json:"charter"`
	FileType string `json:"file_type"`
	FilePath string `json:"file_path"`
	FileHash string `json:"file_hash"`
	FileSize int64  `json:"file_size"` // uncompressed bytes on disk, not the archive size
	// DurationMS is the song_length, 0 if the song does not tell.
	DurationMS int64 `json:"duration_ms,omitempty"`
	// Instruments is null until the chart has been read.
	Instruments []chartInstrument `json:"instruments"`
	// NeedsDownchart: difficulties are missing that this node can generate.
	NeedsDownchart bool `json:"needs_downchart"`
	// Video is the background video of a folder song that has one.
	Video *visuals.SongVideo `json:"video,omitempty"`
}

func listedSong(song db.Song) manifestSong {
	return manifestSong{
		ID: song.ID, Title: song.Title, Artist: song.Artist, Album: song.Album,
		Genre: song.Genre, Year: song.Year, Charter: song.Charter, FileType: song.FileType,
		FilePath: song.FilePath, FileHash: song.FileHash, FileSize: song.FileSize, DurationMS: song.DurationMS,
	}
}

// The page sizes of the library; the middle one is the default.
var pageSizes = []int{10, 20, 25}

const defaultPageSize = 20

// manifest lists the library: all of it, or with page or page_size one page. q
// keeps the songs whose title, artist or charter contains it, scored=1 those
// Clone Hero or YARG has a record of, and missing=1 those the downcharter can add
// difficulties to.
func (s *server) manifest(w http.ResponseWriter, r *http.Request) {
	gameID, root, songs, ok := s.gameSongs(w, r)
	if !ok {
		return
	}
	params := r.URL.Query()
	total := len(songs)
	body := map[string]any{"game_id": gameID, "library_total": total}
	if params.Get("scored") == "1" {
		scored, states, pending, err := s.scoredSongs(r.Context(), gameID, root, songs)
		if err != nil {
			internalError(w, err)
			return
		}
		songs, body["score_status"], body["yarg_status"], body["pending"] = scored, states.cloneHero, states.yarg, pending
	}
	plainSongs(songs)
	if needle := strings.ToLower(strings.TrimSpace(params.Get("q"))); needle != "" {
		songs = slices.DeleteFunc(songs, func(song db.Song) bool {
			return !slices.ContainsFunc([]string{song.Title, song.Artist, song.Charter}, func(v string) bool {
				return strings.Contains(strings.ToLower(v), needle)
			})
		})
	}
	chartsPending := 0
	if params.Get("missing") == "1" {
		missing, pending, err := s.missingDifficulties(r.Context(), root, songs)
		if err != nil {
			internalError(w, err)
			return
		}
		songs, chartsPending = missing, pending
	}
	body["total"] = len(songs)
	if params.Has("page") || params.Has("page_size") {
		size, err := strconv.Atoi(params.Get("page_size"))
		if err != nil || !slices.Contains(pageSizes, size) {
			size = defaultPageSize
		}
		pages := max((len(songs)+size-1)/size, 1)
		page, _ := strconv.Atoi(params.Get("page"))
		// Past the end, as after deleting the last song of the last page, is the last page.
		page = min(max(page, 1), pages)
		songs = songs[min((page-1)*size, len(songs)):min(page*size, len(songs))]
		body["page"], body["page_size"], body["total_pages"] = page, size, pages
	}
	out := make([]manifestSong, len(songs))
	listed := make([]*manifestSong, len(songs))
	for i, song := range songs {
		out[i] = listedSong(song)
		listed[i] = &out[i]
	}
	pending, err := s.describeCharts(r.Context(), root, songs, listed)
	if err != nil {
		internalError(w, err)
		return
	}
	body["songs"], body["charts_pending"] = out, max(chartsPending, pending)
	writeJSON(w, http.StatusOK, body)
}
