package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/launcher"
	"serverus/internal/window"
)

// idleLauncher finds nothing on this computer and starts nothing.
func idleLauncher() *launcher.Launcher {
	return &launcher.Launcher{
		Env:       func(string) string { return "" },
		Processes: func(string) ([]uint32, error) { return nil, nil },
		Start:     func(string, []string) error { return errors.New("a test started a program") },
		Focus:     func([]uint32) bool { return false },
	}
}

type fakeHotkey struct {
	asked []string
	held  string
	err   error
}

func (f *fakeHotkey) Apply(name string) {
	f.asked = append(f.asked, name)
	if f.held = name; f.err != nil {
		f.held = ""
	}
}

func (f *fakeHotkey) State() (string, error) { return f.held, f.err }

type launchTest struct {
	h                  http.Handler
	cfg                *config.Config
	configPath         string
	admin, user        string
	games, songs       string // the folder of the programs, and the library
	started            [][]string
	running            []uint32
	focused, processes int
	hotkey             *fakeHotkey
	fake               *launcher.Launcher
}

func launchSetup(t *testing.T) *launchTest {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	s := &launchTest{games: t.TempDir(), songs: t.TempDir(), hotkey: &fakeHotkey{},
		configPath: filepath.Join(t.TempDir(), "config.json")}
	write(t, filepath.Join(s.games, "Clone Hero.exe"), "not a program")
	write(t, filepath.Join(s.games, "YARG.exe"), "not a program")
	write(t, filepath.Join(s.games, "cmd.exe"), "not a program")
	write(t, filepath.Join(s.songs, "Chart", "Clone Hero.exe"), "came with a chart")
	s.cfg = &config.Config{Mode: config.ModeNode, NodeName: "PC",
		Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": s.songs}}}
	if err := config.Save(s.configPath, *s.cfg); err != nil {
		t.Fatal(err)
	}
	fake := idleLauncher()
	s.fake = fake
	fake.Processes = func(string) ([]uint32, error) { s.processes++; return s.running, nil }
	fake.Start = func(path string, args []string) error {
		s.started = append(s.started, append([]string{path}, args...))
		return nil
	}
	fake.Focus = func([]uint32) bool { s.focused++; return true }
	s.h = New(s.cfg, store, WithConfigPath(s.configPath), WithHotkey(s.hotkey), func(srv *server) {
		srv.launcher, srv.installDirs = fake, func() []string { return nil }
	})
	_, s.admin = newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	_, s.user = newSession(t, store, "guest", db.RoleUser, time.Hour)
	return s
}

const (
	statusURL   = "/api/launcher/status"
	launchURL   = "/api/launcher/launch"
	settingsURL = "/api/launcher/settings"
)

func (s *launchTest) patch(t *testing.T, change string, args ...string) launcherView {
	t.Helper()
	for i := 0; i < len(args); i++ {
		change = strings.Replace(change, "%s", strings.ReplaceAll(args[i], `\`, `\\`), 1)
	}
	return decode[launcherView](t, send(s.h, "PATCH", settingsURL, s.admin, change), 200)
}

func TestLauncherIsForAdminsAndOffByDefault(t *testing.T) {
	s := launchSetup(t)
	for _, request := range [][3]string{{"GET", statusURL, ""}, {"POST", launchURL, `{"game":"yarg"}`},
		{"PATCH", settingsURL, `{"enabled":true}`}} {
		wantStatus(t, send(s.h, request[0], request[1], "", request[2]), http.StatusUnauthorized)
		wantStatus(t, send(s.h, request[0], request[1], s.user, request[2]), http.StatusForbidden)
	}
	view := decode[launcherView](t, send(s.h, "GET", statusURL, s.admin, ""), 200)
	if view.Enabled || view.Hotkey.Enabled || view.Hotkey.Combo != "Ctrl+Alt+S" || len(view.Games) != 2 {
		t.Errorf("default %+v", view)
	}
	wantMessage(t, send(s.h, "POST", launchURL, s.admin, `{"game":"clone_hero"}`), 403, "launcher_disabled")
	if len(s.started) != 0 || len(s.hotkey.asked) != 0 {
		t.Errorf("started %v, shortcuts %v", s.started, s.hotkey.asked)
	}
}

func TestLaunchTakesOnlyAGame(t *testing.T) {
	s := launchSetup(t)
	s.patch(t, `{"enabled":true}`)
	s.patch(t, `{"clone_hero_path":"%s"}`, filepath.Join(s.games, "Clone Hero.exe"))
	for _, body := range []string{
		`{"game":"cmd"}`, `{"game":""}`, `{}`, `{"game":"clone_hero","path":"C:\\Windows\\System32\\cmd.exe"}`,
		`{"game":"clone_hero","args":["--song","x"]}`, `{"game":"clone_hero","dir":"x"}`, `{"game":"clone_hero"}{}`,
	} {
		wantStatus(t, send(s.h, "POST", launchURL, s.admin, body), http.StatusBadRequest)
	}
	// Only as JSON, which another site cannot post.
	req := httptest.NewRequest("POST", launchURL, strings.NewReader(`{"game":"clone_hero"}`))
	req.Header.Set("Authorization", "Bearer "+s.admin)
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	wantStatus(t, rec, http.StatusUnsupportedMediaType)
	if len(s.started) != 0 {
		t.Fatalf("started %v", s.started)
	}

	wantMessage(t, send(s.h, "POST", launchURL, s.admin, `{"game":"yarg"}`), 404, "game_not_found")
	wantMessage(t, send(s.h, "POST", launchURL, s.admin, `{"game":"clone_hero"}`), 200, `"status":"launched"`)
	want := []string{filepath.Join(s.games, "Clone Hero.exe")}
	if len(s.started) != 1 || !slices.Equal(s.started[0], want) {
		t.Errorf("started %v, want %v without arguments", s.started, want)
	}

	s.running = []uint32{42}
	wantMessage(t, send(s.h, "POST", launchURL, s.admin, `{"game":"clone_hero"}`), 200,
		`"focused":true,"status":"already_running"`)
	if len(s.started) != 1 || s.focused != 1 {
		t.Errorf("a second instance: started %v, focused %d", s.started, s.focused)
	}
	if view := decode[launcherView](t, send(s.h, "GET", statusURL, s.admin, ""), 200); !view.Games[0].Running {
		t.Errorf("running %+v", view.Games[0])
	}
}

func TestLauncherSettings(t *testing.T) {
	s := launchSetup(t)
	good := filepath.Join(s.games, "YARG.exe")
	for path, code := range map[string]string{
		"YARG.exe": "exe_path_relative", "//server/share/YARG.exe": "exe_path_network",
		filepath.Join(s.games, "cmd.exe"): "exe_path_name", filepath.Join(s.games, "gone", "YARG.exe"): "exe_path_missing",
		s.games + string(filepath.Separator) + ".." + string(filepath.Separator) + "YARG.exe": "exe_path_relative",
	} {
		body := `{"yarg_path":"` + strings.ReplaceAll(path, `\`, `\\`) + `"}`
		wantMessage(t, send(s.h, "PATCH", settingsURL, s.admin, body), http.StatusBadRequest, code)
	}
	library := strings.ReplaceAll(filepath.Join(s.songs, "Chart", "Clone Hero.exe"), `\`, `\\`)
	wantMessage(t, send(s.h, "PATCH", settingsURL, s.admin, `{"clone_hero_path":"`+library+`"}`), 400, "exe_path_library")
	for _, body := range []string{`{}`, `{"hotkey":"F5"}`, `{"enabled":true,"args":[]}`} {
		wantStatus(t, send(s.h, "PATCH", settingsURL, s.admin, body), http.StatusBadRequest)
	}

	// Quoted, as Explorer copies it.
	view := s.patch(t, `{"enabled":true,"yarg_path":"\"%s\""}`, good)
	if !view.Enabled || view.Games[1].Path != good || !view.Games[1].Available || view.Games[0].Available {
		t.Errorf("saved %+v", view)
	}
	saved, err := config.Load(s.configPath)
	if err != nil || !saved.LauncherEnabled || saved.YargExe != good || saved.NodeName != "PC" {
		t.Errorf("file %+v, %v", saved, err)
	}
	if view = s.patch(t, `{"yarg_path":""}`); view.Games[1].Path != "" || view.Games[1].Available || !view.Enabled {
		t.Errorf("detected again %+v", view)
	}
}

func TestHotkeyAppliesAtOnce(t *testing.T) {
	s := launchSetup(t)
	view := s.patch(t, `{"hotkey_enabled":true}`)
	if !view.Hotkey.Registered || view.Hotkey.Error != "" || view.Enabled {
		t.Errorf("on %+v", view.Hotkey)
	}
	s.hotkey.err = window.ErrHotkeyTaken
	view = s.patch(t, `{"hotkey":"Ctrl+Alt+G"}`)
	if view.Hotkey.Registered || view.Hotkey.Error != "hotkey_conflict" || view.Hotkey.Combo != "Ctrl+Alt+G" {
		t.Errorf("conflict %+v", view.Hotkey)
	}
	s.hotkey.err = nil
	view = s.patch(t, `{"hotkey_enabled":false}`)
	if view.Hotkey.Registered || view.Hotkey.Error != "" {
		t.Errorf("off %+v", view.Hotkey)
	}
	s.patch(t, `{"enabled":true}`) // leaves the shortcut alone
	if want := []string{"Ctrl+Alt+S", "Ctrl+Alt+G", ""}; !slices.Equal(s.hotkey.asked, want) {
		t.Errorf("asked %q, want %q", s.hotkey.asked, want)
	}
}
