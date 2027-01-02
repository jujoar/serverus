package visuals

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"serverus/internal/media"
	"serverus/internal/scanner"
	"serverus/internal/songini"
)

// The background videos Clone Hero takes from a song folder, named video.<ext>.
var songVideoExts = scanner.SongVideoExts

const (
	startKey = "video_start_time"
	// MaxStartMS bounds video_start_time either way.
	MaxStartMS = 24 * 60 * 60 * 1000
	maxIniSize = 1 << 20
)

// IsSongVideo reports whether name is that of a song's background video.
func IsSongVideo(name string) bool { return scanner.IsSongVideo(name) }

// SongVideoName is the name a video of this file name gets in a song folder.
func SongVideoName(filename string) (string, error) {
	if !slices.Contains(songVideoExts, ext(filename)) {
		return "", ErrType
	}
	return "video" + ext(filename), nil
}

// SongVideo is the background video of a song folder.
type SongVideo struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	StartMS int    `json:"start_ms"` // video_start_time
}

// videos lists the video.* files directly in dir, the preferred one first.
func videos(dir string) ([]fs.FileInfo, error) {
	found, err := files(dir)
	found = slices.DeleteFunc(found, func(f fs.FileInfo) bool { return !IsSongVideo(f.Name()) })
	slices.SortStableFunc(found, func(a, b fs.FileInfo) int {
		return slices.Index(songVideoExts, ext(a.Name())) - slices.Index(songVideoExts, ext(b.Name()))
	})
	return found, err
}

// VideoFile is the background video of a song folder, if it has one.
func VideoFile(dir string) (fs.FileInfo, bool, error) {
	found, err := videos(dir)
	if err != nil || len(found) == 0 {
		return nil, false, err
	}
	return found[0], true, nil
}

// FindSongVideo is VideoFile with the video_start_time of the folder.
func FindSongVideo(dir string) (SongVideo, bool, error) {
	file, found, err := VideoFile(dir)
	if !found {
		return SongVideo{}, false, err
	}
	return SongVideo{Name: file.Name(), Size: file.Size(), StartMS: StartMS(dir)}, true, nil
}

// ParseStartMS reads a video_start_time; false if it is not a usable number.
func ParseStartMS(value string) (int, bool) {
	ms, err := strconv.Atoi(strings.TrimSpace(value))
	return ms, err == nil && ms >= -MaxStartMS && ms <= MaxStartMS
}

var errNoIni = errors.New("the song has no song.ini")

// readIni loads the song.ini directly in dir, and returns its path.
func readIni(dir string) (string, *songini.File, error) {
	found, err := files(dir)
	if err != nil {
		return "", nil, err
	}
	for _, info := range found {
		if !strings.EqualFold(info.Name(), "song.ini") {
			continue
		}
		if info.Size() > maxIniSize {
			return "", nil, fmt.Errorf("song.ini of %s is too large", dir)
		}
		f, err := os.Open(filepath.Join(dir, info.Name()))
		if err != nil {
			return "", nil, err
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		return f.Name(), songini.Parse(data), err
	}
	return "", nil, errNoIni
}

// StartMS is the video_start_time of a song folder; 0 if it says none.
func StartMS(dir string) int {
	// Windows would refuse to replace a song.ini that is open.
	defer media.Shared()()
	if _, file, err := readIni(dir); err == nil {
		if ms, ok := ParseStartMS(file.Values()[startKey]); ok {
			return ms
		}
	}
	return 0
}

// SetStartMS writes the video_start_time of a song folder, leaving the rest of
// song.ini as it was; 0, the game's default, removes the setting. It reports
// whether the file changed.
func SetStartMS(dir string, ms int) (bool, error) {
	path, file, err := readIni(dir)
	if err != nil {
		return false, err
	}
	value := ""
	if ms != 0 {
		value = strconv.Itoa(ms)
	}
	if file.Values()[startKey] == value {
		return false, nil
	}
	file.Set(startKey, value)
	defer media.Exclusive()() // waits for reads of the file
	return true, songini.WriteFile(path, scanner.TempPrefix, file.Bytes())
}

// RemoveSongVideos discards every video.* of dir, and reports how many.
func RemoveSongVideos(dir string, discard func(string) error) (int, error) {
	found, err := videos(dir)
	if err != nil {
		return 0, err
	}
	for i, info := range found {
		if err := discard(filepath.Join(dir, info.Name())); err != nil {
			return i, err
		}
	}
	return len(found), nil
}

// InstallSongVideo makes the file at tmp the background video of dir, which must
// exist. Videos already there are discarded first, so that one remains.
func InstallSongVideo(tmp, dir, name string, discard func(string) error) error {
	if _, err := RemoveSongVideos(dir, discard); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, name))
}
