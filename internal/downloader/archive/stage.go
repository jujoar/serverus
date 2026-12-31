package archive

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"serverus/internal/sng"
	"serverus/internal/sngmeta"
)

// tempPrefix starts with scanner.TempPrefix, so that scans and peers ignore what
// is still being checked.
const tempPrefix = ".serverus-import-"

// Song is one chart of a staged file.
type Song struct {
	Path   string // slash-separated, below the songs folder
	Folder bool
}

// Staged is a checked chart file, unpacked inside the songs folder but not yet
// part of the library. Commit or Discard it.
type Staged struct {
	songsDir, temp string
	name, ext      string // of its one entry in temp
	songs          []Song
}

// Songs are what Commit would add.
func (s *Staged) Songs() []Song { return slices.Clone(s.songs) }

// Drop leaves a song out, such as one the library has.
func (s *Staged) Drop(song Song) error {
	s.songs = slices.DeleteFunc(s.songs, func(other Song) bool { return other == song })
	return os.RemoveAll(filepath.Join(s.songsDir, filepath.FromSlash(song.Path)))
}

// Commit moves the songs into the library folder and returns what was added: one
// folder or .sng file.
func (s *Staged) Commit() (string, error) {
	return Place(filepath.Join(s.temp, s.name+s.ext), s.songsDir, s.name, s.ext)
}

// Discard removes what was not committed.
func (s *Staged) Discard() { _ = os.RemoveAll(s.temp) }

// add records a song at rel below the staged entry.
func (s *Staged) add(rel string, folder bool) {
	s.songs = append(s.songs, Song{path.Join(filepath.Base(s.temp), s.name+s.ext, rel), folder})
}

// Stage checks and unpacks file, which was called original. It takes file over if
// it is a .sng; the caller removes it in any case.
func Stage(ctx context.Context, file, original, songsDir string) (*Staged, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	head := make([]byte, 8)
	n, _ := io.ReadFull(f, head)
	f.Close()
	kind, err := sniff(head[:n], original)
	if err != nil {
		return nil, err
	}
	temp, err := os.MkdirTemp(songsDir, tempPrefix+"*")
	if err != nil {
		return nil, err
	}
	s := &Staged{songsDir: songsDir, temp: temp}
	base := strings.TrimSuffix(filepath.Base(original), filepath.Ext(original))
	if kind == formatSng {
		err = s.sng(file, SafeName(base, "song"))
	} else {
		err = s.zip(ctx, file, SafeName(base, "import"))
	}
	if err != nil {
		s.Discard()
		return nil, err
	}
	return s, nil
}

func (s *Staged) sng(file, fallback string) error {
	meta, err := checkSng(file)
	if err != nil {
		return err
	}
	s.name, s.ext = SongName(meta, fallback), ".sng"
	s.add("", false)
	return os.Rename(file, filepath.Join(s.temp, s.name+s.ext))
}

// checkSng returns the metadata of a .sng that holds a chart.
func checkSng(file string) (map[string]string, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	pkg, err := sng.Open(f, info.Size())
	if err != nil {
		return nil, &Error{CodeCorrupt, err}
	}
	if !slices.ContainsFunc(pkg.Entries, func(e sng.Entry) bool {
		return strings.EqualFold(e.Name, "notes.chart") || strings.EqualFold(e.Name, "notes.mid")
	}) {
		return nil, fail(CodeNoChart, "the .sng holds no notes.chart or notes.mid")
	}
	meta, err := sngmeta.Read(f)
	if err != nil {
		return nil, &Error{CodeCorrupt, err}
	}
	return meta, nil
}

// Sweep removes what a crash left behind in songsDir.
func Sweep(songsDir string) {
	entries, err := os.ReadDir(songsDir)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	for _, e := range entries {
		if info, err := e.Info(); err == nil && strings.HasPrefix(e.Name(), tempPrefix) && time.Since(info.ModTime()) > 24*time.Hour {
			_ = os.RemoveAll(filepath.Join(songsDir, e.Name()))
		}
	}
}
