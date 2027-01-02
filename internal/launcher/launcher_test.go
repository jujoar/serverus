package launcher

// Nothing here starts a program or touches a window.

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const stableID, nightlyID = "2d78800c-1397-496a-83c1-50759607999a", "35dc0e7e-e9b5-49f3-881d-8dbed8678dc7"

func file(t *testing.T, content string, path ...string) string {
	t.Helper()
	name := filepath.Join(path...)
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return name
}

// fake is a computer whose environment is env, with nothing running.
func fake(t *testing.T, env map[string]string) (*Launcher, *[][]string) {
	started := &[][]string{}
	return &Launcher{
		Env:       func(name string) string { return env[name] },
		Processes: func(string) ([]uint32, error) { return nil, nil },
		Start: func(path string, args []string) error {
			*started = append(*started, append([]string{path}, args...))
			return nil
		},
		Focus: func([]uint32) bool { t.Error("focused"); return false },
	}, started
}

func yarcComputer(t *testing.T, location string) (env map[string]string, root string, settings func(string)) {
	appData, local := t.TempDir(), t.TempDir()
	env = map[string]string{"APPDATA": appData, "LOCALAPPDATA": local}
	root = filepath.Join(local, "YARC")
	if location != "" {
		root = location
	}
	quoted := `"` + strings.ReplaceAll(location, `\`, `\\`) + `"`
	settings = func(profiles string) {
		file(t, "\ufeff"+`{"downloadLocation":`+quoted+`,"activeProfiles":[`+profiles+`]}`,
			appData, "in.yarg.launcher", "settings.json")
	}
	return env, root, settings
}

func install(id, channel string) string {
	return `{"uuid":"` + id + `","version":"x","profile":{"uuid":"` + channel + `","name":"y"}}`
}

func TestYARG(t *testing.T) {
	for name, location := range map[string]string{"default folder": "", "moved": t.TempDir()} {
		env, root, settings := yarcComputer(t, location)
		stable := file(t, "x", root, "YARG Installs", "aaaa", "installation", "YARG.exe")
		nightly := file(t, "x", root, "YARG Installs", "bbbb", "installation", "YARG.exe")
		settings(install("bbbb", nightlyID) + "," + install("aaaa", stableID))
		l, started := fake(t, env)
		for channel, want := range map[string]string{"": stable, "release": stable, "nightly": nightly} {
			got := l.Find(YARG, Settings{YARGChannel: channel})
			if got.Path != want || !slices.Equal(got.Args, []string{"-download-location", root}) {
				t.Errorf("%s, channel %q: %+v, want %s", name, channel, got, want)
			}
		}
		// The admin's program still gets the launcher's folder.
		other := file(t, "x", t.TempDir(), "YARG.exe")
		if _, err := l.Launch(YARG, Settings{YARGPath: other}); err != nil {
			t.Fatal(err)
		}
		if want := []string{other, "-download-location", root}; len(*started) != 1 || !slices.Equal((*started)[0], want) {
			t.Errorf("%s: started %q, want %q", name, *started, want)
		}
	}
}

func TestYARGNotFound(t *testing.T) {
	env, root, settings := yarcComputer(t, "")
	file(t, "x", root, "installation", "YARG.exe") // not where an install is
	file(t, "x", root, "YARG Installs", "YARG.exe")
	l, _ := fake(t, env)
	if got := l.Find(YARG, Settings{}); got.Path != "" || got.Args != nil {
		t.Errorf("without an install: %+v", got)
	}
	file(t, "x", root, "YARG Installs", "aaaa", "installation", "YARG.exe")
	settings(install("aaaa", stableID))
	if got := l.Find(YARG, Settings{YARGChannel: "nightly"}); got.Path != "" {
		t.Errorf("the other channel: %+v", got)
	}
}

// Without settings that name it, the launcher's installs are still found.
func TestYARGInstallsScan(t *testing.T) {
	env, root, settings := yarcComputer(t, "")
	found := file(t, "x", root, "YARG Installs", "aaaa", "installation", "YARG.exe")
	l, _ := fake(t, env)
	args := []string{"-download-location", root}
	if got := l.Find(YARG, Settings{}); got.Path != found || !slices.Equal(got.Args, args) {
		t.Errorf("without settings: %+v", got)
	}
	// IDs that are paths are ignored, and the folder is found by listing it.
	settings(install("..", stableID) + "," + install(`a\\..\\aaaa`, stableID))
	if got := l.Find(YARG, Settings{}); got.Path != found {
		t.Errorf("a path for an ID: %+v", got)
	}
	file(t, `{"downloadLocation":"relative"}`, env["APPDATA"], "in.yarg.launcher", "settings.json")
	if got := l.Find(YARG, Settings{}); got.Path != found || !slices.Equal(got.Args, args) {
		t.Errorf("relative folder: %+v", got)
	}
}

func TestYARGFlexibleSettings(t *testing.T) {
	moved, local := t.TempDir(), t.TempDir()
	env := map[string]string{"LOCALAPPDATA": local}
	stable := file(t, "x", moved, "YARG Installs", "zzzz", "installation", "YARG.exe")
	nightly := file(t, "x", moved, "YARG Installs", "aaaa", "installation", "YARG.exe")
	// Another spelling of the keys, in the launcher's other folder.
	file(t, `{"download_location":"`+strings.ReplaceAll(moved, `\`, `\\`)+`","Active_Profiles":[`+
		`{"UUID":"zzzz","Profile":{"Uuid":"`+stableID+`"}},{"uuid":"aaaa","profile":{"uuid":"`+nightlyID+`"}},7]}`,
		local, "YARC", "settings.json")
	l, _ := fake(t, env)
	for channel, want := range map[string]string{"": stable, "nightly": nightly} {
		got := l.Find(YARG, Settings{YARGChannel: channel})
		if got.Path != want || !slices.Equal(got.Args, []string{"-download-location", moved}) {
			t.Errorf("channel %q: %+v, want %s", channel, got, want)
		}
	}
}

func TestYARGOtherPlaces(t *testing.T) {
	user, library, drive := t.TempDir(), t.TempDir(), t.TempDir()
	songs := filepath.Join(library, "Songs")
	l, _ := fake(t, map[string]string{"USERPROFILE": user})
	l.Drives = func() []string { return []string{drive} }
	for _, place := range []string{ // each is preferred to the one before
		filepath.Join(drive, "Games", "YARG"), filepath.Join(library, "YARG"), filepath.Join(user, "Documents", "YARG"),
	} {
		want := file(t, "x", place, "YARG.exe")
		got := l.Find(YARG, Settings{LibraryDirs: []string{songs}})
		if got.Path != want || got.Args != nil {
			t.Errorf("%s: %+v", place, got)
		}
	}
}

func TestCloneHeroDetection(t *testing.T) {
	programs, local, registered, songs := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	l, started := fake(t, map[string]string{"ProgramFiles": programs, "LOCALAPPDATA": local})
	if _, err := l.Launch(CloneHero, Settings{}); !errors.Is(err, ErrNotFound) {
		t.Errorf("nothing installed: %v", err)
	}
	usual := file(t, "x", programs, "Clone Hero", "Clone Hero.exe")
	if got := l.Find(CloneHero, Settings{}); got.Path != usual || got.Args != nil {
		t.Errorf("usual place: %+v", got)
	}
	found := file(t, "x", registered, "Clone Hero.exe")
	if got := l.Find(CloneHero, Settings{InstallDirs: []string{registered}}); got.Path != found {
		t.Errorf("registry first: %+v", got)
	}
	// A chart cannot pose as the game, and a broken choice is not replaced.
	planted := file(t, "x", songs, "Pack", "Song", "Clone Hero.exe")
	got := l.Find(CloneHero, Settings{CloneHeroPath: planted, LibraryDirs: []string{songs}})
	if got.Path != "" || got.Problem != "exe_path_library" || got.Detected != usual {
		t.Errorf("planted: %+v", got)
	}
	if got := l.Find(CloneHero, Settings{InstallDirs: []string{filepath.Dir(planted)},
		LibraryDirs: []string{songs}}); got.Path != usual {
		t.Errorf("planted and registered: %+v", got)
	}
	if len(*started) != 0 {
		t.Errorf("started %v", *started)
	}
}

func TestCheckExe(t *testing.T) {
	dir := t.TempDir()
	good := file(t, "x", dir, "Clone Hero.exe")
	file(t, "x", dir, "cmd.exe")
	file(t, "x", dir, "powershell.exe")
	file(t, "x", dir, "$Recycle.Bin", "Clone Hero.exe")
	if err := os.MkdirAll(filepath.Join(dir, "sub", "Clone Hero.exe"), 0o755); err != nil {
		t.Fatal(err)
	}
	sep := string(filepath.Separator)
	for path, want := range map[string]string{
		good:                                 "",
		filepath.ToSlash(good):               "",
		filepath.Join(dir, "cmd.exe"):        "exe_path_name",
		filepath.Join(dir, "powershell.exe"): "exe_path_name",
		good + " ":                           "exe_path_name",
		"Clone Hero.exe":                     "exe_path_relative",
		dir + sep + "sub" + sep + ".." + sep + "Clone Hero.exe": "exe_path_relative",
		`//server/share/Clone Hero.exe`:                         "exe_path_network",
		filepath.Join(dir, "no", "Clone Hero.exe"):              "exe_path_missing",
		filepath.Join(dir, "sub", "Clone Hero.exe"):             "exe_path_missing", // a folder
		filepath.Join(dir, "$Recycle.Bin", "Clone Hero.exe"):    "exe_path_library",
	} {
		if got := CheckExe(path, CloneHero, nil); got != want {
			t.Errorf("%q: %q, want %q", path, got, want)
		}
	}
	if got := CheckExe(good, YARG, nil); got != "exe_path_name" {
		t.Errorf("the other game: %q", got)
	}
	if got := CheckExe(good, CloneHero, []string{dir}); got != "exe_path_library" {
		t.Errorf("in the library: %q", got)
	}
}

func TestOneInstance(t *testing.T) {
	path := file(t, "x", t.TempDir(), "Clone Hero.exe")
	l, started := fake(t, nil)
	var asked []string
	var focused []uint32
	l.Processes = func(exe string) ([]uint32, error) { asked = append(asked, exe); return []uint32{7}, nil }
	l.Focus = func(ids []uint32) bool { focused = ids; return true }
	result, err := l.Launch(CloneHero, Settings{CloneHeroPath: path})
	if err != nil || !result.Running || !result.Focused || len(*started) != 0 || !slices.Equal(focused, []uint32{7}) {
		t.Errorf("running: %+v, %v, started %v", result, err, *started)
	}
	if !slices.Equal(asked, []string{"Clone Hero.exe"}) || !l.Running(CloneHero) {
		t.Errorf("looked for %q", asked)
	}
	l.Processes = func(string) ([]uint32, error) { return nil, errors.New("no snapshot") }
	if _, err := l.Launch(CloneHero, Settings{CloneHeroPath: path}); err == nil || len(*started) != 0 {
		t.Errorf("unknown whether running: %v, started %v", err, *started)
	}
	if _, err := l.Launch("cmd", Settings{}); !errors.Is(err, ErrUnknownGame) {
		t.Errorf("unknown game: %v", err)
	}
}
