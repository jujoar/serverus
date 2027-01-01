package doctor

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"serverus/internal/media"
	"serverus/internal/scanner"
	"serverus/internal/sngmeta"
	"serverus/internal/songini"
)

const (
	maxIni   = 1 << 20
	maxNotes = 32 << 20
)

var videoTypes = []string{".mp4", ".webm", ".avi", ".mkv", ".ogv", ".mpeg", ".mpg"}

// content is what the files of one song turned out to hold.
type content struct {
	audio []string          // names of the stems that are not empty
	names []string          // of the files of the song itself
	notes map[string][]byte // by lowercased name
}

func (c *content) add(name string, size int64, read func() ([]byte, error)) error {
	c.names = append(c.names, name)
	switch {
	case size == 0: // an empty file plays nothing
	case media.IsStem(name):
		c.audio = append(c.audio, name)
	case isNotes(name):
		data, err := read()
		if err != nil {
			return err
		}
		if !isGameNotes(name) && !ultraStar(data) {
			return nil
		}
		if c.notes == nil {
			c.notes = map[string][]byte{}
		}
		c.notes[strings.ToLower(name)] = data
	}
	return nil
}

// describe fills in what the files and tags of a song tell.
func describe(s *Song, c content, tags map[string]string) {
	s.Stems = len(c.audio)
	s.Art = media.Art(c.names) >= 0
	s.Video = slices.ContainsFunc(c.names, func(n string) bool {
		ext := path.Ext(n)
		return strings.EqualFold(strings.TrimSuffix(n, ext), "video") && slices.Contains(videoTypes, strings.ToLower(ext))
	})
	s.Tracks, s.Lyrics = tracks(c.notes, tags)
	s.Notes = notesID(c.notes)
	tag := func(key string) string { return strings.TrimSpace(sngmeta.StripTags(tags[key])) }
	s.Charter = tag("charter")
	if s.Charter == "" {
		s.Charter = tag("frets")
	}
	title, artist := tag("name"), tag("artist")
	s.nameKey = nameKey(artist, title, path.Base(s.Path))
	s.Artist = artist
	if s.Title = title; title == "" {
		s.Title = path.Base(s.Path)
		if s.Format == "sng" {
			s.Title = strings.TrimSuffix(s.Title, path.Ext(s.Title))
		}
	}
}

// notesID identifies the charts of a song, whatever the song is called.
func notesID(notes map[string][]byte) string {
	if len(notes) == 0 {
		return ""
	}
	h := sha256.New()
	for _, name := range chartNames {
		if data, ok := notes[name]; ok {
			sum := sha256.Sum256(data)
			io.WriteString(h, name+"\x00")
			h.Write(sum[:])
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// need adds the reasons that follow from what a song lacks.
func need(s *Song, c content, tags map[string]string) {
	if strings.TrimSpace(tags["name"]) == "" || strings.TrimSpace(tags["artist"]) == "" {
		if !slices.Contains(s.Reasons, MissingIni) && !slices.Contains(s.Reasons, UnreadableIni) {
			s.Reasons = append(s.Reasons, MissingMetadata)
		}
	}
	if len(c.notes) == 0 {
		s.Reasons = append(s.Reasons, MissingNotes)
	}
	if len(c.audio) == 0 {
		s.Reasons = append(s.Reasons, MissingAudio)
	}
}

func inspect(root string, it item) Song {
	s := Song{Path: it.rel, Format: "folder", Tracks: []Track{}, Reasons: []string{}}
	full := filepath.Join(root, filepath.FromSlash(it.rel))
	if it.sng {
		s.Format = "sng"
		inspectSng(&s, full)
		return s
	}
	s.Title = path.Base(it.rel)
	if it.unreadable {
		s.Reasons, s.Protected = []string{Unreadable}, true
		return s
	}
	inspectFolder(&s, full)
	if it.nested {
		s.Reasons, s.Protected = append(s.Reasons, NestedSongs), true
	}
	return s
}

func readFile(name string, limit int64) ([]byte, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, limit))
}

func inspectFolder(s *Song, dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		s.Reasons = []string{Unreadable}
		return
	}
	var c content
	var ini string
	others := false // anything but the song.ini
	for _, e := range entries {
		name := e.Name()
		switch {
		case strings.HasPrefix(name, scanner.TempPrefix) || !e.Type().IsRegular():
			others = others || e.IsDir()
		case strings.EqualFold(name, "song.ini"):
			ini = name
		default:
			others = true
			info, err := e.Info()
			if err == nil {
				err = c.add(name, info.Size(), func() ([]byte, error) { return readFile(filepath.Join(dir, name), maxNotes) })
			}
			if err != nil {
				s.Reasons = append(s.Reasons, Unreadable)
			}
		}
	}
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				s.Size += info.Size()
			}
		}
		return nil
	})

	var tags map[string]string
	switch {
	case ini != "":
		data, err := readFile(filepath.Join(dir, ini), maxIni)
		if err != nil {
			s.Reasons = append(s.Reasons, UnreadableIni)
		}
		tags = songini.Parse(data).Values()
	default:
		s.Reasons = append(s.Reasons, MissingIni)
	}
	describe(s, c, tags)
	switch {
	case len(entries) == 0:
		s.Reasons = []string{EmptyFolder}
	case ini != "" && !others:
		s.Reasons = []string{IniOnly}
	default:
		need(s, c, tags)
	}
}
