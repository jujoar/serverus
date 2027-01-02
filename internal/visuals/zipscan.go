package visuals

import (
	"archive/zip"
	"cmp"
	"errors"
	"io"
	"path"
	"slices"
	"strings"

	"serverus/internal/songini"
)

var (
	// ErrZipUnsafe means an archive with paths that lead out of it.
	ErrZipUnsafe = errors.New("the archive has unsafe paths")
	// ErrZipTooBig means more entries, or a larger video, than is believable.
	ErrZipTooBig = errors.New("the archive is too large")
)

const (
	maxEntries  = 100_000
	maxVideo    = 8 << 30
	maxZipIni   = 64 << 10
	macMetadata = "__MACOSX"
)

// packSong is a folder of a video pack: its video, and what its song.ini says.
type packSong struct {
	folder                 string // "" at the root of the archive
	video                  *zip.File
	title, artist, charter string
	startMS                *int
}

// entryPath is the slash path of an entry, or an error if it could escape.
func entryPath(name string) (string, error) {
	name = strings.ReplaceAll(name, `\`, "/")
	parts := strings.Split(name, "/")
	if strings.HasPrefix(name, "/") || slices.Contains(parts, "..") || (len(parts[0]) == 2 && parts[0][1] == ':') {
		return "", ErrZipUnsafe
	}
	return path.Clean(name), nil
}

// scanZip lists the folders of a pack that hold a video. Nothing is extracted;
// only their song.ini files are read.
func scanZip(zr *zip.Reader) ([]packSong, error) {
	if len(zr.File) > maxEntries {
		return nil, ErrZipTooBig
	}
	found := map[string]*packSong{}
	inis := map[string]*zip.File{}
	for _, f := range zr.File {
		p, err := entryPath(f.Name)
		if err != nil {
			return nil, err
		}
		folder, name := path.Split(p)
		folder = strings.TrimSuffix(folder, "/")
		if !f.Mode().IsRegular() || slices.Contains(strings.Split(folder, "/"), macMetadata) {
			continue
		}
		switch {
		case strings.EqualFold(name, "song.ini"):
			inis[folder] = f
		case IsSongVideo(name):
			if f.UncompressedSize64 > maxVideo {
				return nil, ErrZipTooBig
			}
			old := found[folder]
			// One video a folder, the preferred kind.
			if old == nil || slices.Index(songVideoExts, ext(name)) < slices.Index(songVideoExts, ext(old.video.Name)) {
				found[folder] = &packSong{folder: folder, video: f}
			}
		}
	}
	songs := make([]packSong, 0, len(found))
	for folder, song := range found {
		if ini := inis[folder]; ini != nil {
			readPackIni(ini, song)
		}
		songs = append(songs, *song)
	}
	slices.SortFunc(songs, func(a, b packSong) int { return cmp.Compare(a.folder, b.folder) })
	return songs, nil
}

// readPackIni takes what helps matching from a pack's song.ini. One that cannot
// be read leaves the folder name to go by.
func readPackIni(f *zip.File, song *packSong) {
	r, err := f.Open()
	if err != nil {
		return
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, maxZipIni))
	if err != nil {
		return
	}
	values := songini.Parse(data).Values()
	song.title, song.artist = values["name"], values["artist"]
	song.charter = cmp.Or(values["charter"], values["frets"])
	if ms, ok := ParseStartMS(values[startKey]); ok {
		song.startMS = &ms
	}
}
