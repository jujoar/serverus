package server

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"serverus/internal/config"
)

func mkdir(t *testing.T, parts ...string) string {
	t.Helper()
	dir := filepath.Join(parts...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestIniSongDirs(t *testing.T) {
	a, b := t.TempDir(), filepath.Join(t.TempDir(), "Canciones ñ")
	ini := "\ufeff[game]\r\npath1=" + t.TempDir() + "\r\n[Directories]\r\n path1 = " + a +
		"\r\nPATH2=\"" + b + "\"\r\npath3=\r\npath4=relative\r\npathx=" + a + "\r\n[other]\r\npath5=" + a + "\r\n"
	if got := iniSongDirs(ini); !slices.Equal(got, []string{a, b}) {
		t.Errorf("got %q, want %q", got, []string{a, b})
	}
}

func TestDetectSongDirs(t *testing.T) {
	home, install := t.TempDir(), t.TempDir()
	missing := filepath.Join(home, "gone")
	custom := mkdir(t, home, "custom")
	standard := mkdir(t, home, "Documents", "Clone Hero", "Songs")
	installed := mkdir(t, install, "Songs")
	ini := "[directories]\npath1=" + missing + "\npath2=" + custom + "\npath3=" + custom + string(filepath.Separator) + "\n"
	if err := os.WriteFile(filepath.Join(home, "Documents", "Clone Hero", "settings.ini"), []byte(ini), 0o644); err != nil {
		t.Fatal(err)
	}
	want := []songDir{
		{missing, "settings.ini", false},
		{custom, "settings.ini", true},
		{installed, "registry", true},
		{standard, "common", true},
	}
	if got := detectSongDirs(home, []string{install}); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestSetupDefaults(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	h, _, _ := folderServer(t, config.Default(), nil)
	type response struct {
		Dir    string    `json:"clone_hero_songs_dir"`
		Exists bool      `json:"exists"`
		Found  []songDir `json:"detected_dirs"`
	}
	get := func() response {
		return decode[response](t, sendFrom(h, "127.0.0.1:5000", "GET", defaultsURL), 200)
	}
	standard := filepath.Join(home, "Documents", "Clone Hero", "Songs")
	if got := get(); got.Dir != standard || got.Exists || got.Found == nil || len(got.Found) != 0 {
		t.Errorf("nothing installed: %+v", got)
	}
	oneDrive := mkdir(t, home, "OneDrive", "Documents", "Clone Hero", "Songs")
	if got := get(); got.Dir != oneDrive || !got.Exists || len(got.Found) != 1 {
		t.Errorf("OneDrive only: %+v", got)
	}
	mkdir(t, standard) // the standard folder outranks OneDrive
	if got := get(); got.Dir != standard || len(got.Found) != 2 {
		t.Errorf("both: %+v", got)
	}
}
