// Package doctor looks through a songs directory for duplicate and broken songs.
// It only reads. It looks at the disk rather than at the catalog, which lists
// neither folders without a song.ini nor why a song cannot be played.
package doctor

import (
	"context"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"serverus/internal/media"
)

// Why a song is broken.
const (
	MissingIni      = "missing_ini"
	UnreadableIni   = "unreadable_ini"
	MissingMetadata = "missing_metadata"
	MissingNotes    = "missing_notes"
	MissingAudio    = "missing_audio"
	IniOnly         = "ini_only"
	EmptyFolder     = "empty_folder"
	CorruptSng      = "corrupt_sng"
	NestedSongs     = "nested_songs"
	Unreadable      = "unreadable"
)

// Track is an instrument a song has a chart for.
type Track struct {
	Instrument   string   `json:"instrument"`
	Difficulties []string `json:"difficulties"` // easiest last; empty if unknown
}

// Song is what the doctor knows of one song on disk.
type Song struct {
	Path    string   `json:"path"` // slash path below the songs directory
	SongID  int64    `json:"song_id,omitempty"`
	Format  string   `json:"format"` // folder or sng
	Title   string   `json:"title"`
	Artist  string   `json:"artist"`
	Charter string   `json:"charter"`
	Tracks  []Track  `json:"tracks"`
	Stems   int      `json:"stems"`
	Art     bool     `json:"art"`
	Video   bool     `json:"video"`
	Lyrics  bool     `json:"lyrics"`
	Size    int64    `json:"size"`
	Reasons []string `json:"reasons"` // why it is broken; empty if it is not
	// Protected songs hide others inside, so that they must not be deleted.
	Protected   bool   `json:"protected"`
	Recommended bool   `json:"recommended"` // the copy of a group to keep
	Notes       string `json:"notes_id"`    // equal for identical charts

	nameKey string // equal for the same artist and title
}

// Report is the result of Scan.
type Report struct {
	Checked    int     `json:"checked"`
	Duplicates []Group `json:"duplicates"`
	Broken     []Song  `json:"broken"`
}

// Scan inspects every song under root.
func Scan(ctx context.Context, root string) (*Report, error) {
	var found []item
	if _, err := walk(root, ".", &found); err != nil {
		return nil, err
	}
	songs := make([]Song, len(found))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(runtime.NumCPU(), 8, len(found)) {
		wg.Go(func() {
			for ctx.Err() == nil {
				i := int(next.Add(1)) - 1
				if i >= len(found) {
					return
				}
				// A deletion waits for the song being read, which Windows needs.
				release := media.Shared()
				songs[i] = inspect(root, found[i])
				release()
			}
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	slices.SortFunc(songs, func(a, b Song) int { return strings.Compare(a.Path, b.Path) })
	report := &Report{Checked: len(songs), Duplicates: duplicates(songs), Broken: []Song{}}
	for _, s := range songs {
		if len(s.Reasons) > 0 {
			report.Broken = append(report.Broken, s)
		}
	}
	return report, nil
}
