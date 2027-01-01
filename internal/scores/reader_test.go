package scores_test

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"serverus/internal/scores"
	"serverus/internal/scores/scorestest"
	"serverus/internal/sng/sngtest"
)

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func wantRead(t *testing.T, r *scores.Reader, path string, status scores.Status, songs int) {
	t.Helper()
	if file, got := r.Read(path); got != status || len(file) != songs {
		t.Errorf("Read: %s with %d songs, want %s with %d", got, len(file), status, songs)
	}
}

func TestReader(t *testing.T) {
	path := filepath.Join(t.TempDir(), scores.FileName)
	var r scores.Reader
	wantRead(t, &r, "", scores.StatusMissing, 0)
	wantRead(t, &r, path, scores.StatusMissing, 0)
	wantRead(t, &r, filepath.Dir(path), scores.StatusUnreadable, 0)

	write(t, path, []byte("garbage, not scores"))
	wantRead(t, &r, path, scores.StatusInvalid, 0)
	write(t, path, scorestest.BuildVersion(20300101))
	wantRead(t, &r, path, scores.StatusUnsupported, 0)
	write(t, path, fixture())
	wantRead(t, &r, path, scores.StatusOK, 2)

	// A save is noticed, and so is the file going away.
	write(t, path, scorestest.Build(scorestest.Song{MD5: md5A}))
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	wantRead(t, &r, path, scores.StatusOK, 1)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	wantRead(t, &r, path, scores.StatusMissing, 0)
}

// Reading must neither change the file nor keep the game from doing so.
func TestReaderLeavesTheFileAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), scores.FileName)
	write(t, path, fixture())
	old := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}

	// A writer that already has the file open does not stop the read.
	game, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	var r scores.Reader
	wantRead(t, &r, path, scores.StatusOK, 2)
	game.Close()

	after, err := os.ReadFile(path)
	info, statErr := os.Stat(path)
	if err != nil || statErr != nil || !bytes.Equal(after, fixture()) || !info.ModTime().Equal(old) {
		t.Errorf("the file changed: %v %v %v", err, statErr, info.ModTime())
	}
	// No handle is left: the file can be replaced.
	if err := os.Rename(path, path+".moved"); err != nil {
		t.Errorf("still open: %v", err)
	}
}

func TestReaderOpensReadOnlyFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), scores.FileName)
	write(t, path, fixture())
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(path, 0o600) }) // or the temp folder stays
	var r scores.Reader
	wantRead(t, &r, path, scores.StatusOK, 2)
}

func sum(data []byte) string {
	s := md5.Sum(data)
	return hex.EncodeToString(s[:])
}

func TestNotesHashes(t *testing.T) {
	chart, mid := []byte("[Song]\n{\n}\n"), bytes.Repeat([]byte("MThd"), 100<<10)
	root := t.TempDir()
	write(t, filepath.Join(root, "Both", "Notes.CHART"), chart)
	write(t, filepath.Join(root, "Both", "notes.mid"), mid)
	write(t, filepath.Join(root, "Both", "song.ogg"), []byte("audio"))
	write(t, filepath.Join(root, "Both", "nested", "notes.chart"), []byte("another song's"))
	write(t, filepath.Join(root, "Packed.sng"), sngtest.Build([]string{"name", "x"},
		sngtest.File{Name: "song.opus", Data: []byte("audio")}, sngtest.File{Name: "notes.mid", Data: mid}))
	write(t, filepath.Join(root, "None", "song.ini"), []byte("name=x"))
	write(t, filepath.Join(root, "Bad.sng"), []byte("not a package"))

	for _, c := range []struct {
		name   string
		folder bool
		want   []string
	}{
		{"Both", true, []string{sum(chart), sum(mid)}},
		{"Packed.sng", false, []string{sum(mid)}},
		{"None", true, []string{}},
	} {
		hashes, err := scores.NotesHashes(filepath.Join(root, c.name), c.folder)
		got := hashes.MD5s
		slices.Sort(got)
		slices.Sort(c.want)
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, %v, want %v", c.name, got, err, c.want)
		}
	}
	if _, err := scores.NotesHashes(filepath.Join(root, "Bad.sng"), false); err == nil {
		t.Error("hashed a damaged .sng")
	}
}
