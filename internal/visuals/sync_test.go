package visuals

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestSyncGroups(t *testing.T) {
	for _, item := range []struct {
		category     Category
		id           string
		image, video bool
	}{
		{Highways, "a.png", true, false},
		{ImageBackgrounds, "b.JPG", true, false},
		{VideoBackgrounds, "c.mp4", false, true},
		{Highways, "Neon|highway.webm", false, true},
		{Highways, "Neon|highway.mp4", false, false}, // the game does not play it
		{Highways, "ignored.mp4", false, false},
		{ImageBackgrounds, "c.mp4", false, false},
		{VideoBackgrounds, "a.png", false, false},
	} {
		if image, video := IsSyncImage(item.category, item.id), IsSyncVideo(item.category, item.id); image != item.image || video != item.video {
			t.Errorf("%s %s: image %v video %v", item.category, item.id, image, video)
		}
	}
}

func TestTargetRefusesWhatCouldLeave(t *testing.T) {
	root := t.TempDir()
	good := map[Category]string{Highways: "My Highway.png", VideoBackgrounds: "Ünï (2).webm"}
	for c, id := range good {
		full, err := Target(root, c, id)
		if err != nil || filepath.Dir(filepath.Dir(full)) != root {
			t.Errorf("%s: %s %v", id, full, err)
		}
	}
	if full, err := Target(root, Highways, "Neon|highway.webm"); err != nil || full != filepath.Join(root, videoHighways, "Neon", "highway.webm") {
		t.Error(full, err)
	}
	for _, id := range []string{
		"", "..", "../x.png", `..\x.png`, "a/b.png", `C:\x.png`, "x.png:stream", ".hidden.png", "x.exe", "x.png.exe",
		"x<.png", "x?.png", "x.png ", "x.png.", "a\x00.png", "..|highway.webm", `a\b|highway.webm`,
		"Neon|other.webm", "Neon|..", "Neon|highway.webm|x",
	} {
		if full, err := Target(root, Highways, id); !errors.Is(err, ErrUnsafe) {
			t.Errorf("%q accepted as %q (%v)", id, full, err)
		}
	}
	if _, err := Target(root, Category("songs"), "a.png"); !errors.Is(err, ErrUnsafe) {
		t.Error("unknown category")
	}
	if _, err := Target(root, ImageBackgrounds, "Neon|highway.webm"); !errors.Is(err, ErrUnsafe) {
		t.Error("a highway as a background")
	}
}

func TestPlaceNeverReplaces(t *testing.T) {
	dir := t.TempDir()
	tmp, target := filepath.Join(dir, "tmp"), filepath.Join(dir, "x.png")
	write(t, tmp, "new")
	write(t, target, "old")
	if err := Place(tmp, target); !errors.Is(err, fs.ErrExist) {
		t.Fatal(err)
	}
	if read(t, target) != "old" {
		t.Error("replaced")
	}
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := Place(tmp, target); err != nil || read(t, target) != "new" {
		t.Error(err)
	}
}
