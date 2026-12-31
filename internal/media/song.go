package media

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"serverus/internal/sng"
	"serverus/internal/sngmeta"
)

// Asset is one audio or image file of a song.
type Asset struct {
	Name    string
	Size    int64
	ModTime time.Time
	r       io.ReaderAt
}

// Open returns the content, reading it from disk as it is asked for.
func (a Asset) Open() io.ReadSeeker {
	return io.NewSectionReader(&buffered{r: a.r, size: a.Size}, 0, a.Size)
}

// Song is what can be played and shown of a song on disk.
type Song struct {
	Audio          []Asset // empty if there is nothing to play
	Clip           bool    // Audio is a short preview rather than the song
	Art            *Asset  // nil without album art
	PreviewStartMS int     // where the charter put the preview; 0 if unset
}

// Load looks into the song folder or .sng at path. Only regular files directly
// inside a folder count, so nothing outside the song can be reached.
func Load(path string, isFolder bool) (Song, error) {
	if isFolder {
		return loadFolder(path)
	}
	return loadSng(path)
}

func pick(assets []Asset, previewStart string) Song {
	names := make([]string, len(assets))
	for i, a := range assets {
		names[i] = a.Name
	}
	var s Song
	picked, clip := Audio(names)
	for _, i := range picked {
		s.Audio = append(s.Audio, assets[i])
	}
	s.Clip = clip
	if i := Art(names); i >= 0 {
		s.Art = &assets[i]
	}
	if ms, err := strconv.Atoi(strings.TrimSpace(previewStart)); err == nil && ms > 0 {
		s.PreviewStartMS = ms
	}
	return s
}

func loadFolder(dir string) (Song, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Song{}, err
	}
	var assets []Asset
	var previewStart string
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return Song{}, err
		}
		path := filepath.Join(dir, e.Name())
		if strings.EqualFold(e.Name(), "song.ini") {
			previewStart = iniValue(path, "preview_start_time")
			continue
		}
		assets = append(assets, Asset{e.Name(), info.Size(), info.ModTime(), file{path, info.Size(), info.ModTime()}})
	}
	return pick(assets, previewStart), nil
}

// iniValue is a setting of a song.ini, or "" if it cannot be read.
func iniValue(path, key string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 64<<10))
	if err != nil {
		return ""
	}
	for line := range strings.Lines(string(data)) {
		if k, v, ok := strings.Cut(line, "="); ok && strings.EqualFold(strings.TrimSpace(k), key) {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func loadSng(path string) (Song, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Song{}, err
	}
	f := file{path, info.Size(), info.ModTime()}
	pkg, err := sng.Open(f, info.Size())
	if err != nil {
		return Song{}, err
	}
	assets := make([]Asset, len(pkg.Entries))
	for i, e := range pkg.Entries {
		assets[i] = Asset{e.Name, e.Size, info.ModTime(), pkg.File(f, e)}
	}
	meta, err := sngmeta.Read(f)
	if err != nil {
		return Song{}, err
	}
	return pick(assets, meta["preview_start_time"]), nil
}
