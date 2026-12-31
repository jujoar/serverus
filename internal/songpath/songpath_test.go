package songpath

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClean(t *testing.T) {
	for in, want := range map[string]string{
		"Artist/Title":            "Artist/Title",
		`Artist\Title`:            "Artist/Title",
		"Pack//Song/":             "Pack/Song",
		`AC: DC/What? <"Now"> |*`: "AC- DC/What_ _'Now'_ __",
		"  Spaced . / Song... ":   "Spaced/Song",
		"...And Justice":          "...And Justice",
		"con/LPT1.txt/Com0":       "con_/LPT1.txt_/Com0",
		"tab\there":               "tabhere",
		"Pack/日本語の曲":              "Pack/日本語の曲",
	} {
		if got, err := Clean(in); err != nil || got != want {
			t.Errorf("Clean(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "  ", "/", "..", "../x", "a/../b", "a/./b", "a/ .. /b", `..\x`,
		"/etc/x", `\\server\share`, `C:\Songs`, "c:x", ".serverus-tmp", "a/.serverus-x", "a/\x00", "?. /x/. ."} {
		if got, err := Clean(in); !errors.Is(err, ErrInvalid) {
			t.Errorf("Clean(%q) = %q, %v; want ErrInvalid", in, got, err)
		}
	}
	if _, err := Clean(strings.Repeat("x", 256)); !errors.Is(err, ErrTooLong) {
		t.Errorf("long name: %v", err)
	}
}

func write(t *testing.T, root, rel string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestPlace(t *testing.T) {
	root := t.TempDir()
	write(t, root, "Pack/One/song.ini")
	write(t, root, "Pack/Two/song.ini")
	write(t, root, "Pack/file.txt")
	for to, want := range map[string]error{
		"Pack/Two":                         ErrExists,
		"Pack/TWO/x":                       ErrInsideSong,
		"Pack/One/Deeper":                  ErrInvalid,
		"Pack/Two/Three":                   ErrInsideSong,
		"Pack/file.txt":                    ErrExists,
		"Pack/file.txt/x":                  ErrExists,
		"Pack/" + strings.Repeat("y", 250): ErrTooLong,
	} {
		if _, err := Place(root, "Pack/One", to); !errors.Is(err, want) {
			t.Errorf("Place(%q): %v, want %v", to, err, want)
		}
	}
	if got, err := Place(root, "Pack/One", "Other/New"); err != nil || got != "Other/New" {
		t.Errorf("free path: %q, %v", got, err)
	}
	// Only where the file system ignores case.
	if _, err := os.Stat(filepath.Join(root, "PACK")); err == nil {
		if got, err := Place(root, "Pack/One", "pack/One Again"); err != nil || got != "Pack/One Again" {
			t.Errorf("folders take the case on disk: %q, %v", got, err)
		}
		if got, err := Place(root, "Pack/One", "Pack/ONE"); err != nil || got != "Pack/ONE" {
			t.Errorf("change of case: %q, %v", got, err)
		}
		if _, err := Place(root, "Pack/One", "Pack/two"); !errors.Is(err, ErrExists) {
			t.Errorf("collision by case: %v", err)
		}
	}
}

func TestMove(t *testing.T) {
	root := t.TempDir()
	write(t, root, "A/B/Song/song.ini")
	if err := Move(root, "A/B/Song", "C/D/Song"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "C", "D", "Song", "song.ini")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "A")); !os.IsNotExist(err) {
		t.Errorf("empty folders left: %v", err)
	}
	// A failed move leaves no new folders behind.
	if err := Move(root, "Missing", "E/F/Missing"); err == nil {
		t.Fatal("want an error")
	}
	if _, err := os.Stat(filepath.Join(root, "E")); !os.IsNotExist(err) {
		t.Errorf("folders made for nothing: %v", err)
	}
	// Folders that still hold something stay.
	write(t, root, "C/keep.txt")
	if err := Move(root, "C/D/Song", "Song"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "C", "keep.txt")); err != nil {
		t.Error(err)
	}
}
