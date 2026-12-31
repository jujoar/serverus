package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPickDataDir(t *testing.T) {
	portable, installed, cwd := t.TempDir(), t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(installed, installMarker), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	const local = "local"
	user := filepath.Join(local, "Serverus")
	allBut := func(readOnly ...string) func(string) bool {
		return func(dir string) bool {
			for _, r := range readOnly {
				if dir == r {
					return false
				}
			}
			return true
		}
	}
	for _, c := range []struct {
		name, exeDir, local string
		writable            func(string) bool
		want                string
	}{
		{"portable", portable, local, allBut(), cwd},
		{"installed", installed, local, allBut(), user},
		{"read-only exe folder", portable, local, allBut(portable), user},
		{"read-only working folder", portable, local, allBut(cwd), portable},
		{"no LOCALAPPDATA", installed, "", allBut(), cwd},
	} {
		if got := pickDataDir(cwd, c.exeDir, c.local, c.writable); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestWritableDir(t *testing.T) {
	dir := t.TempDir()
	if !writableDir(dir) || writableDir(filepath.Join(dir, "missing")) {
		t.Error("wrong writability")
	}
	if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
		t.Errorf("probe left behind: %v, %v", left, err)
	}
}
