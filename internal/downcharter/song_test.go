package downcharter

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func apply(t *testing.T, path string) {
	t.Helper()
	r, err := Generate(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	s, err := r.Stage("")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Commit(); err != nil {
		t.Fatal(err)
	}
}

func names(t *testing.T, dir string) (out []string) {
	t.Helper()
	err := fs.WalkDir(os.DirFS(dir), ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			out = append(out, p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestSng(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "song.sng")
	audio := bytes.Repeat([]byte{1, 2, 3}, 5000)
	files := []string{"album.png", "notes.mid", "song.opus"}
	write(t, path, sngData(map[string]string{"name": "x", "artist": "y"}, files,
		[][]byte{[]byte("png"), midiFixture(true), audio}))
	original, _ := os.ReadFile(path)

	r, err := Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	g := r.Files[0].Instruments[Guitar]
	if r.Kind != KindSng || !slices.Equal(g.Authored, []Level{Expert}) || !slices.Equal(g.Missing, []Level{Hard, Medium, Easy}) {
		t.Fatalf("report %+v", g)
	}
	apply(t, path)

	out, _ := os.ReadFile(path)
	a, _ := openSng(bytes.NewReader(original), int64(len(original)))
	b, err := openSng(bytes.NewReader(out), int64(len(out)))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(original[:a.IndexStart], out[:b.IndexStart]) {
		t.Error("header or metadata changed")
	}
	for i, e := range a.Entries {
		old := original[e.Offset : e.Offset+e.Size]
		now := out[b.Entries[i].Offset : b.Entries[i].Offset+b.Entries[i].Size]
		if (e.Name == "notes.mid") == bytes.Equal(old, now) {
			t.Errorf("%s: unexpected stored bytes", e.Name)
		}
	}
	notes, _ := b.readFile(b.Entries[1])
	if !bytes.Equal(notes, mustRewrite(t, "notes.mid", midiFixture(true), nil)) {
		t.Error("packed notes differ from the direct rewrite")
	}
	if again, err := Generate(path, nil); err != nil || len(again.Changes) != 0 {
		t.Fatalf("second run: %v", err)
	}
	if got := names(t, root); !slices.Equal(got, []string{"song.sng"}) {
		t.Errorf("leftovers: %v", got)
	}
}

func TestFolder(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "Song")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	ini := []byte("[song]\r\nname = x\r\n")
	write(t, filepath.Join(dir, "song.ini"), ini)
	write(t, filepath.Join(dir, "notes.chart"), chartFixture())
	write(t, filepath.Join(dir, "notes.mid"), midiFixture(true))

	// Generating and staging must not touch the song folder.
	r, err := Generate(dir, nil)
	if err != nil || len(r.Changes) != 2 {
		t.Fatalf("%v", err)
	}
	s, err := r.Stage("")
	if err != nil {
		t.Fatal(err)
	}
	if got := names(t, dir); len(got) != 3 {
		t.Errorf("staging wrote into the song folder: %v", got)
	}
	s.Discard()
	if got := names(t, root); len(got) != 3 {
		t.Errorf("discard left %v", got)
	}

	// A failed second rename restores the first file.
	if s, err = r.Stage(""); err != nil {
		t.Fatal(err)
	}
	os.Remove(s.files[1].temp)
	if err := s.Commit(); err == nil {
		t.Fatal("expected a failed commit")
	}
	for name, want := range map[string][]byte{"notes.chart": chartFixture(), "notes.mid": midiFixture(true)} {
		if got, _ := os.ReadFile(filepath.Join(dir, name)); !bytes.Equal(got, want) {
			t.Errorf("%s not restored", name)
		}
	}

	apply(t, dir)
	if got, _ := os.ReadFile(filepath.Join(dir, "song.ini")); !bytes.Equal(got, ini) {
		t.Error("song.ini changed")
	}
	if got := names(t, root); len(got) != 3 {
		t.Errorf("leftovers: %v", got)
	}
}

func TestBadInput(t *testing.T) {
	dir := t.TempDir()
	if _, err := Inspect(dir); err == nil {
		t.Error("folder without notes: expected an error")
	}
	bad := []byte("[ExpertSingle]\n{\n  x = N 0 0\n}\n")
	write(t, filepath.Join(dir, "notes.chart"), bad)
	if _, err := Generate(dir, nil); err == nil {
		t.Error("bad chart: expected an error")
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "notes.chart")); !bytes.Equal(got, bad) {
		t.Error("input changed")
	}
}
