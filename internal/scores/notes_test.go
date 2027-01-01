package scores_test

import (
	"crypto/sha1"
	"encoding/hex"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"serverus/internal/scores"
	"serverus/internal/sng/sngtest"
)

func sha(data []byte) string {
	s := sha1.Sum(data)
	return strings.ToUpper(hex.EncodeToString(s[:]))
}

// One read gives Clone Hero's MD5s, that of notes.mid first, and the SHA-1 of
// the one chart YARG reads: notes.mid, notes.midi, notes.chart, notes.txt.
func TestNotesHashesForBothGames(t *testing.T) {
	mid, midi, chart, txt := []byte("MThd mid"), []byte("MThd midi"), []byte("[Song]"), []byte("#BPM:120\n")
	files := map[string][]byte{"notes.mid": mid, "Notes.MIDI": midi, "notes.chart": chart, "notes.txt": txt}
	for _, c := range []struct {
		name  string
		files []string
		md5s  []string
		sha1  string
	}{
		{"all", []string{"notes.mid", "Notes.MIDI", "notes.chart", "notes.txt"}, []string{sum(mid), sum(chart)}, sha(mid)},
		{"midi", []string{"Notes.MIDI", "notes.chart", "notes.txt"}, []string{sum(chart)}, sha(midi)},
		{"chart", []string{"notes.chart", "notes.txt"}, []string{sum(chart)}, sha(chart)},
		{"txt", []string{"notes.txt"}, []string{}, sha(txt)},
		{"none", nil, []string{}, ""},
	} {
		root := t.TempDir()
		write(t, filepath.Join(root, "Folder", "song.ini"), []byte("name=x"))
		var packed []sngtest.File
		for _, name := range c.files {
			write(t, filepath.Join(root, "Folder", name), files[name])
			packed = append(packed, sngtest.File{Name: name, Data: files[name]})
		}
		// The package masks its files; the hashes are of what is inside.
		write(t, filepath.Join(root, "Packed.sng"), sngtest.Build([]string{"name", "x"}, packed...))
		for path, folder := range map[string]bool{"Folder": true, "Packed.sng": false} {
			got, err := scores.NotesHashes(filepath.Join(root, path), folder)
			if err != nil || !slices.Equal(got.MD5s, c.md5s) || got.SHA1 != c.sha1 {
				t.Errorf("%s %s: %+v, %v, want %v %s", c.name, path, got, err, c.md5s, c.sha1)
			}
		}
	}
}
