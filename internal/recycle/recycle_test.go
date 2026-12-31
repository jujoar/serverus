package recycle

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveRoutesByMode(t *testing.T) {
	var trashed []string
	saved := Trash
	Trash = func(path string) error { trashed = append(trashed, path); return nil }
	t.Cleanup(func() { Trash = saved })

	dir := filepath.Join(t.TempDir(), "song")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Remove(dir, false); err != nil || len(trashed) != 1 || trashed[0] != dir {
		t.Fatalf("recycle mode: %v, trashed %v", err, trashed)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal("recycle mode must leave removal to the bin:", err)
	}
	if err := Remove(dir, true); err != nil || len(trashed) != 1 {
		t.Fatalf("permanent mode: %v, trashed %v", err, trashed)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("permanent mode left the folder:", err)
	}
}

func TestUNCPaths(t *testing.T) {
	for path, want := range map[string]bool{
		`\\server\share\Songs\x`:   true,
		`//server/share/x`:         true,
		`\\?\UNC\server\share\x`:   true,
		`\\localhost\c$\Songs\x`:   true,
		`\\?\C:\Songs\x`:           false,
		`C:\Songs\x`:               false,
		`D:\a\\b`:                  false,
		`\\?\Volume{1234}\Songs\x`: false,
	} {
		if got := isUNC(path); got != want {
			t.Errorf("isUNC(%q) = %v", path, got)
		}
	}
}

func TestVolumeGuard(t *testing.T) {
	const gib = 1 << 30
	for name, c := range map[string]struct {
		v    volume
		size int64
		ok   bool
	}{
		"fixed drive":        {volume{driveType: driveFixed}, gib, true},
		"fits the bin":       {volume{driveType: driveFixed, capacity: 2 * gib}, gib, true},
		"larger than bin":    {volume{driveType: driveFixed, capacity: gib}, 2 * gib, false},
		"bin turned off":     {volume{driveType: driveFixed, disabled: true}, 1, false},
		"unknown drive":      {volume{}, 1, false},
		"removable drive":    {volume{driveType: 2}, 1, false},
		"network drive":      {volume{driveType: 4}, 1, false},
		"optical or CD":      {volume{driveType: 5}, 1, false},
		"memory (RAM) drive": {volume{driveType: 6}, 1, false},
	} {
		err := c.v.accepts(c.size)
		if (err == nil) != c.ok || (err != nil && !errors.Is(err, ErrUnavailable)) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
