package visuals

import (
	"archive/zip"
	"cmp"
	"path"
	"slices"
	"strings"

	"serverus/internal/providers"
)

// LibrarySong is a folder song a video can be merged into.
type LibrarySong struct {
	ID                     int64
	Path                   string // relative to the songs folder, slash-separated
	Title, Artist, Charter string
}

// Match pairs a video of a pack with a song of the library.
type Match struct {
	SongID   int64  `json:"song_id"`
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Path     string `json:"path"`
	Folder   string `json:"zip_folder"`
	HasVideo bool   `json:"has_video"` // the song has one already
	Size     int64  `json:"size"`
	Entry    string `json:"-"` // of the video in the archive
	StartMS  *int   `json:"start_ms,omitempty"`
}

// Plan is what a merge would do. Nothing else of the archive is extracted.
type Plan struct {
	Matches   []Match
	Unmatched []string // folders of the pack with no song of their own here
}

func key(title, artist string) string { return providers.Fold(title) + "\x00" + providers.Fold(artist) }

type library struct {
	songs    []LibrarySong
	byFolder map[string][]int // by lower-cased folder name
	byKey    map[string][]int // by normalized title and artist
}

func index(songs []LibrarySong) library {
	l := library{songs: songs, byFolder: map[string][]int{}, byKey: map[string][]int{}}
	for i, s := range songs {
		folder := strings.ToLower(path.Base(s.Path))
		l.byFolder[folder] = append(l.byFolder[folder], i)
		k := key(s.Title, s.Artist)
		l.byKey[k] = append(l.byKey[k], i)
	}
	return l
}

// find returns the songs a pack folder is of: by folder name, else by artist and
// title. Several are copies of one song; different songs that cannot be told
// apart are none.
func (l library) find(folder string, pack packSong) []int {
	found := l.byFolder[strings.ToLower(folder)]
	if len(found) > 1 && pack.title != "" {
		want := key(pack.title, pack.artist)
		same := slices.DeleteFunc(slices.Clone(found), func(i int) bool {
			return key(l.songs[i].Title, l.songs[i].Artist) != want
		})
		if len(same) > 0 {
			found = same
		}
	}
	if len(found) > 0 {
		first := key(l.songs[found[0]].Title, l.songs[found[0]].Artist)
		if slices.ContainsFunc(found, func(i int) bool { return key(l.songs[i].Title, l.songs[i].Artist) != first }) {
			return nil
		}
		return found
	}
	if pack.title != "" && pack.artist != "" {
		return l.byKey[key(pack.title, pack.artist)]
	}
	return l.byFolderName(folder)
}

// byFolderName reads "Artist - Title", with "(Charter)" after it only if the
// song names that charter: "(Live)" must not pass for one.
func (l library) byFolderName(folder string) []int {
	artist, title, ok := strings.Cut(folder, " - ")
	if !ok {
		return nil
	}
	if found := l.byKey[key(title, artist)]; len(found) > 0 {
		return found
	}
	open := strings.LastIndex(title, " (")
	if open < 0 || !strings.HasSuffix(title, ")") {
		return nil
	}
	charter := providers.Fold(title[open+2 : len(title)-1])
	return slices.DeleteFunc(slices.Clone(l.byKey[key(title[:open], artist)]), func(i int) bool {
		return providers.Fold(l.songs[i].Charter) != charter
	})
}

// PlanZip pairs the videos of a pack with the songs of the library. name is the
// archive's, which a video at its root goes by.
func PlanZip(zr *zip.Reader, name string, songs []LibrarySong, hasVideo func(LibrarySong) bool) (Plan, error) {
	packs, err := scanZip(zr)
	if err != nil {
		return Plan{}, err
	}
	l := index(songs)
	plan := Plan{Matches: []Match{}, Unmatched: []string{}}
	taken := map[int]bool{}
	for _, pack := range packs {
		folder := path.Base(cmp.Or(pack.folder, strings.TrimSuffix(name, path.Ext(name))))
		matched := false
		for _, i := range l.find(folder, pack) {
			if taken[i] { // another folder of the pack has this song
				continue
			}
			taken[i], matched = true, true
			s := l.songs[i]
			plan.Matches = append(plan.Matches, Match{SongID: s.ID, Title: s.Title, Artist: s.Artist, Path: s.Path,
				Folder: folder, HasVideo: hasVideo(s), Size: int64(pack.video.UncompressedSize64),
				Entry: pack.video.Name, StartMS: pack.startMS})
		}
		if !matched {
			plan.Unmatched = append(plan.Unmatched, folder)
		}
	}
	return plan, nil
}

// Bytes is what a merge extracts, with or without the songs that have a video.
func (p Plan) Bytes(overwrite bool) (total int64) {
	for _, m := range p.Matches {
		if overwrite || !m.HasVideo {
			total += m.Size
		}
	}
	return total
}
