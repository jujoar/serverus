package visuals

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"serverus/internal/providers"
	"serverus/internal/songini"
)

// Names finds the songs that the folders and files of a shared folder are of.
// Community folders name them by the title alone, as a rule.
type Names struct {
	l       library
	byTitle map[string][]int
}

// NewNames indexes the folder songs of the library.
func NewNames(songs []LibrarySong) Names {
	n := Names{l: index(songs), byTitle: map[string][]int{}}
	for i, s := range songs {
		title := providers.Fold(s.Title)
		n.byTitle[title] = append(n.byTitle[title], i)
	}
	return n
}

// Find returns the songs of a name: a song folder's name, "Artist - Title", or
// a title that only one artist of the library has a song of. Several results are
// copies of one song; songs that cannot be told apart are none.
func (n Names) Find(name string) []LibrarySong {
	found := n.l.find(name, packSong{})
	if len(found) == 0 {
		found = n.byTitle[providers.Fold(name)]
		if len(found) == 0 {
			return nil
		}
		artist := providers.Fold(n.l.songs[found[0]].Artist)
		if slices.ContainsFunc(found, func(i int) bool { return providers.Fold(n.l.songs[i].Artist) != artist }) {
			return nil
		}
	}
	songs := make([]LibrarySong, len(found))
	for i, at := range found {
		songs[i] = n.l.songs[at]
	}
	return songs
}

// StartOf reads video_start_time out of a song.ini; nil if it has none.
func StartOf(ini []byte) *int {
	if ms, ok := ParseStartMS(songini.Parse(ini).Values()[startKey]); ok {
		return &ms
	}
	return nil
}

// Has reports whether a category holds a file of this name, so that a folder
// downloaded again adds nothing twice.
func Has(root string, c Category, filename string) bool {
	name := CleanName(filename)
	file := filepath.Join(root, folders[c], name)
	if c == Highways && Kind(name) == KindVideo {
		extension := path.Ext(name)
		file = filepath.Join(root, videoHighways, strings.TrimSuffix(name, extension), highwayStem+strings.ToLower(extension))
	}
	info, err := os.Lstat(file)
	return err == nil && info.Mode().IsRegular()
}

// FolderName is the name a file of a shared folder is saved under: a video
// highway goes by its folder, or by title where the folder has no name.
func FolderName(highway bool, folder, title, name string) string {
	extension := path.Ext(name)
	if !highway || !strings.EqualFold(strings.TrimSuffix(name, extension), highwayStem) {
		return name
	}
	if folder == "" {
		folder = title
	}
	return folder + extension
}
