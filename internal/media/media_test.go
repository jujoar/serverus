package media

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"serverus/internal/sng/sngtest"
)

func TestAudio(t *testing.T) {
	for _, tc := range []struct {
		names []string
		want  []string
		clip  bool
	}{
		{names: []string{"notes.chart", "Guitar.ogg", "crowd.ogg", "song.opus", "drums_2.mp3", "other.ogg"},
			want: []string{"song.opus", "Guitar.ogg", "drums_2.mp3"}},
		{names: []string{"song.ogg", "preview.ogg", "guitar.ogg"}, want: []string{"preview.ogg"}, clip: true},
		{names: []string{"song.mp3", "song.opus"}, want: []string{"song.opus"}}, // one file per stem
		{names: []string{"crowd.ogg", "album.png", "song.flac"}},
	} {
		picked, clip := Audio(tc.names)
		var got []string
		for _, i := range picked {
			got = append(got, tc.names[i])
		}
		if !slices.Equal(got, tc.want) || clip != tc.clip {
			t.Errorf("%v: got %v, clip %v", tc.names, got, clip)
		}
	}
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func content(t *testing.T, a Asset) string {
	t.Helper()
	b, err := io.ReadAll(a.Open())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestLoadFolder(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "song.ini"), []byte("[song]\nname=x\nPreview_Start_Time = 42000\n"))
	write(t, filepath.Join(dir, "guitar.ogg"), []byte("guitar"))
	write(t, filepath.Join(dir, "crowd.ogg"), []byte("crowd"))
	write(t, filepath.Join(dir, "album.jpg"), []byte("art"))
	if err := os.Mkdir(filepath.Join(dir, "song.ogg"), 0o755); err != nil { // not a file
		t.Fatal(err)
	}
	s, err := Load(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Audio) != 1 || content(t, s.Audio[0]) != "guitar" || s.Art == nil || content(t, *s.Art) != "art" ||
		s.PreviewStartMS != 42000 || s.Clip {
		t.Errorf("song %+v", s)
	}
}

// A link out of the song folder must not be followed.
func TestLoadFolderIgnoresLinks(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "secret")
	write(t, outside, []byte("secret"))
	dir := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "album.png")); err != nil {
		t.Skip("cannot create symlinks here:", err)
	}
	s, err := Load(dir, true)
	if err != nil || s.Art != nil {
		t.Errorf("art %+v, %v", s.Art, err)
	}
}

func TestLoadSng(t *testing.T) {
	audio := bytes.Repeat([]byte("stem"), 200<<10) // over two read-ahead chunks
	path := filepath.Join(t.TempDir(), "song.sng")
	write(t, path, sngtest.Build([]string{"preview_start_time", "-1"},
		sngtest.File{Name: "song.opus", Data: audio},
		sngtest.File{Name: "crowd.opus", Data: []byte("crowd")},
		sngtest.File{Name: "album.png", Data: []byte("art")}))
	s, err := Load(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Audio) != 1 || content(t, s.Audio[0]) != string(audio) || s.Art == nil || content(t, *s.Art) != "art" || s.PreviewStartMS != 0 {
		t.Fatalf("tracks %d, art %v", len(s.Audio), s.Art)
	}
	r := s.Audio[0].Open()
	if _, err := r.Seek(int64(len(audio)-4), io.SeekStart); err != nil {
		t.Fatal(err)
	}
	if tail, err := io.ReadAll(r); err != nil || string(tail) != "stem" {
		t.Errorf("tail %q, %v", tail, err)
	}
}

// No handle is held between reads, so that Windows lets the song be removed.
func TestRemoveWhileOpen(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Song")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "song.ogg"), bytes.Repeat([]byte{1}, 2*chunkSize))
	s, err := Load(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	r := s.Audio[0].Open()
	if _, err := r.Read(make([]byte, 10)); err != nil {
		t.Fatal(err)
	}
	release := Exclusive()
	err = os.RemoveAll(dir)
	release()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadAll(r); err == nil {
		t.Error("read on after the song was removed")
	}
}

func TestChangedFileIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "song.ogg")
	write(t, path, []byte("first"))
	s, err := Load(filepath.Dir(path), true)
	if err != nil {
		t.Fatal(err)
	}
	write(t, path, []byte("replaced"))
	if _, err := io.ReadAll(s.Audio[0].Open()); err == nil {
		t.Error("mixed two versions of a file")
	}
}
