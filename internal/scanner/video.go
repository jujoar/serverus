package scanner

import (
	"io/fs"
	"path"
	"slices"
	"strings"
)

// A song folder's background video is not part of its chart: it is left out of
// the song's hash and size, and peers copy it on its own, if they ask for it.

// SongVideoExts are the background videos Clone Hero takes from a song folder,
// named video.<ext>, the preferred one first.
var SongVideoExts = []string{".mp4", ".webm", ".ogv", ".avi"}

const songVideoStem = "video"

// IsSongVideo reports whether name is that of a song's background video.
func IsSongVideo(name string) bool {
	ext := path.Ext(name)
	return strings.EqualFold(strings.TrimSuffix(name, ext), songVideoStem) &&
		slices.Contains(SongVideoExts, strings.ToLower(ext))
}

func isVideoOf(dir, p string) bool { return path.Dir(p) == dir && IsSongVideo(path.Base(p)) }

// Fingerprint is what a scan records of the song folder dir: the size of its
// chart files and the newest mtime of them and of its directories.
func Fingerprint(fsys fs.FS, dir string) (size, modTime int64, err error) {
	_, size, modTime, err = folderFiles(fsys, dir, false)
	return size, modTime, err
}

// FullHash is the hash of every file of the folder, videos included: what nodes
// up to v1.6 call a song's hash.
func FullHash(fsys fs.FS, dir string) (string, error) {
	return hashFolder(fsys, dir, true)
}

// onlyAlgorithmChanged reports whether previous is the hash of what is on disk
// now as v1.6 computed it, so that a different hash does not mean a change.
func onlyAlgorithmChanged(fsys fs.FS, c candidate, previous string) bool {
	if c.ini == "" || previous == "" {
		return false
	}
	entries, err := fs.ReadDir(fsys, c.path)
	if err != nil || !slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return !e.IsDir() && IsSongVideo(e.Name()) }) {
		return false
	}
	full, err := FullHash(fsys, c.path)
	return err == nil && full == previous
}
