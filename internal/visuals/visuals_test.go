package visuals

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func ids(items []Item) []string {
	out := []string{}
	for _, i := range items {
		out = append(out, i.ID)
	}
	return out
}

func TestList(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "Highways", "neon.png"), "p")
	write(t, filepath.Join(root, "Highways", "old.mp4"), "v")
	write(t, filepath.Join(root, "Highways", "notes.txt"), "x")
	write(t, filepath.Join(root, "Highways", ".serverus-upload-1"), "x")
	write(t, filepath.Join(root, "Highways", "folder.png", "inner.png"), "x")
	write(t, filepath.Join(root, "Video Highways", "Fire", "highway.webm"), "v")
	write(t, filepath.Join(root, "Video Highways", "Fire", "config.ini"), "x")
	write(t, filepath.Join(root, "Video Highways", "Other", "clip.webm"), "v")
	// The game plays no .mov or .mkv, so neither is listed.
	for _, name := range []string{"city.MPEG", "town.avi", "no.mov", "no.mkv"} {
		write(t, filepath.Join(root, "Video Backgrounds", name), "v")
	}

	highways, err := List(root, Highways)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"Fire|highway.webm", "neon.png", "old.mp4"}; !slices.Equal(ids(highways), want) {
		t.Fatalf("highways: got %v, want %v", ids(highways), want)
	}
	// Only a .webm in a folder of its own is a highway to the game.
	if highways[0].Ignored || highways[0].Name != "Fire" || highways[1].Ignored || !highways[2].Ignored {
		t.Errorf("wrong flags: %+v", highways)
	}
	videos, err := List(root, VideoBackgrounds)
	if err != nil || !slices.Equal(ids(videos), []string{"city.MPEG", "town.avi"}) || videos[0].Kind != KindVideo {
		t.Errorf("video backgrounds: %+v %v", videos, err)
	}
	images, err := List(root, ImageBackgrounds)
	if err != nil || images == nil || len(images) != 0 {
		t.Errorf("a missing folder lists as empty: %+v %v", images, err)
	}
}

func TestResolveRejects(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "Image Backgrounds", "ok.png"), "p")
	write(t, filepath.Join(root, "secret.png"), "p")
	write(t, filepath.Join(root, "Video Highways", "Fire", "highway.webm"), "v")

	if _, _, err := Resolve(root, ImageBackgrounds, "ok.png"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"..", "../secret.png", `..\secret.png`, "/secret.png", "C:secret.png", ".hidden.png",
		"ok.exe", "ok.png:stream", "ok.png.", "CON.png ", "", "Fire|highway.webm"} {
		if _, _, err := Resolve(root, ImageBackgrounds, id); !errors.Is(err, ErrUnsafe) {
			t.Errorf("%q: got %v, want ErrUnsafe", id, err)
		}
	}
	for _, id := range []string{"..|highway.webm", "Fire|config.ini", `Fire|..\..\secret.png`, "Fire|highway.png", ".|highway.webm"} {
		if _, _, err := Resolve(root, Highways, id); !errors.Is(err, ErrUnsafe) {
			t.Errorf("%q: got %v, want ErrUnsafe", id, err)
		}
	}
	if _, _, err := Resolve(root, ImageBackgrounds, "gone.png"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got %v, want not exist", err)
	}
}

func TestSave(t *testing.T) {
	root := t.TempDir()
	save := func(c Category, name, content string) string {
		t.Helper()
		id, err := Save(root, c, name, strings.NewReader(content))
		if err != nil {
			t.Fatalf("%q: %v", name, err)
		}
		return id
	}
	// Folders are made as needed, and nothing is ever replaced.
	if id := save(ImageBackgrounds, "a.png", "first"); id != "a.png" {
		t.Errorf("id %q", id)
	}
	if id := save(ImageBackgrounds, "a.png", "second"); id != "a (2).png" {
		t.Errorf("id %q", id)
	}
	if got := read(t, filepath.Join(root, "Image Backgrounds", "a.png")); got != "first" {
		t.Errorf("replaced: %q", got)
	}
	// A path in the name does not lead anywhere.
	if id := save(ImageBackgrounds, `..\..\..\b?.png`, "x"); id != "b_.png" {
		t.Errorf("id %q", id)
	}
	// Video highways go where the game reads them.
	if id := save(Highways, "Fire.webm", "v"); id != "Fire|highway.webm" {
		t.Errorf("id %q", id)
	}
	if id := save(Highways, "Fire.webm", "v"); id != "Fire (2)|highway.webm" {
		t.Errorf("id %q", id)
	}
	if read(t, filepath.Join(root, "Video Highways", "Fire", "highway.webm")) != "v" {
		t.Error("highway not written")
	}
	for name, want := range map[string]error{"x.exe": ErrType, "x.mp4": ErrType, "empty.png": ErrEmpty} {
		if _, err := Save(root, ImageBackgrounds, name, strings.NewReader("")); !errors.Is(err, want) {
			t.Errorf("%q: got %v, want %v", name, err, want)
		}
	}
	left, _ := filepath.Glob(filepath.Join(root, "*", ".serverus-*"))
	if len(left) != 0 {
		t.Errorf("temporary files left: %v", left)
	}
}

func TestDoomed(t *testing.T) {
	root := t.TempDir()
	alone := filepath.Join(root, "Video Highways", "Alone", "highway.webm")
	write(t, alone, "v")
	write(t, filepath.Join(filepath.Dir(alone), "config.ini"), "x")
	shared := filepath.Join(root, "Video Highways", "Shared", "highway.webm")
	write(t, shared, "v")
	write(t, filepath.Join(filepath.Dir(shared), "mine.txt"), "x")

	if got := Doomed("Alone|highway.webm", alone); got != filepath.Dir(alone) {
		t.Errorf("got %q, want the folder", got)
	}
	if got := Doomed("Shared|highway.webm", shared); got != shared {
		t.Errorf("got %q, want the file alone", got)
	}
}

func TestDirs(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	songs := filepath.Join(root, "game", "Songs")
	documents := filepath.Join(home, "Documents", "Clone Hero", "Custom")
	if got := DefaultDir(songs, home); got != documents {
		t.Errorf("got %q, want %q", got, documents)
	}
	beside := filepath.Join(root, "game", "Custom")
	write(t, filepath.Join(beside, "x"), "")
	if got := DefaultDir(songs, home); got != beside {
		t.Errorf("got %q, want %q", got, beside)
	}
	if got := DefaultDir("", ""); got != "" {
		t.Errorf("got %q", got)
	}
	for path, want := range map[string]string{
		"Custom": "custom_path_relative", filepath.Join(root, "game"): "custom_path_name",
		filepath.Join(root, "no", "Custom"): "custom_path_missing", beside: "",
	} {
		if got := CheckDir(path); got != want {
			t.Errorf("%q: got %q, want %q", path, got, want)
		}
	}
}
