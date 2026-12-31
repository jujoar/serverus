package main

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
)

// fakeMachine has the given files, and names on PATH.
func fakeMachine(files []string, onPath map[string]string) browserEnv {
	vars := map[string]string{"ProgramFiles": "pf", "ProgramFiles(x86)": "pf86", "LOCALAPPDATA": "local"}
	return browserEnv{
		getenv: func(name string) string { return vars[name] },
		isFile: func(path string) bool { return slices.Contains(files, path) },
		lookPath: func(name string) (string, error) {
			if path, ok := onPath[name]; ok {
				return path, nil
			}
			return "", errors.New("not found")
		},
	}
}

func TestFindChromium(t *testing.T) {
	edge := filepath.Join("pf86", "Microsoft", "Edge", "Application", "msedge.exe")
	chrome := filepath.Join("pf", "Google", "Chrome", "Application", "chrome.exe")
	userChrome := filepath.Join("local", "Google", "Chrome", "Application", "chrome.exe")
	brave := filepath.Join("local", "BraveSoftware", "Brave-Browser", "Application", "brave.exe")
	for name, tc := range map[string]struct {
		files  []string
		onPath map[string]string
		want   string
	}{
		"edge first":              {files: []string{brave, chrome, edge}, want: edge},
		"then chrome":             {files: []string{brave, chrome}, want: chrome},
		"per-user chrome":         {files: []string{brave, userChrome}, want: userChrome},
		"then brave":              {files: []string{brave}, want: brave},
		"edge on PATH beats rest": {files: []string{chrome}, onPath: map[string]string{"msedge.exe": "x/msedge.exe"}, want: "x/msedge.exe"},
		"only on PATH":            {onPath: map[string]string{"brave.exe": "x/brave.exe"}, want: "x/brave.exe"},
		"none":                    {},
	} {
		got, ok := findChromium(fakeMachine(tc.files, tc.onPath))
		if got != tc.want || ok != (tc.want != "") {
			t.Errorf("%s: got %q, %v; want %q", name, got, ok, tc.want)
		}
	}
}

func TestChromiumArgs(t *testing.T) {
	app := chromiumArgs(modeApp, "http://localhost:8080", "dir with space")
	for _, want := range []string{"--app=http://localhost:8080", "--user-data-dir=dir with space",
		"--no-first-run", "--disable-sync", "--disable-background-mode"} {
		if !slices.Contains(app, want) {
			t.Errorf("app args %v lack %s", app, want)
		}
	}
	if slices.Contains(app, "--start-fullscreen") {
		t.Error("app mode must not be fullscreen")
	}
	kiosk := chromiumArgs(modeKiosk, "http://localhost:8080", "dir with space")
	if want := append(app, "--start-fullscreen"); !slices.Equal(kiosk, want) {
		t.Errorf("kiosk args = %v, want %v", kiosk, want)
	}
	if slices.Contains(kiosk, "--kiosk") {
		t.Error("--kiosk would lose the login in Edge and trap the user")
	}
}

func TestBrowserProfile(t *testing.T) {
	got := browserProfile(func(string) string { return "local" })
	if want := filepath.Join("local", "Serverus", "browser-profile"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := browserProfile(func(string) string { return "" }); !filepath.IsAbs(got) {
		t.Errorf("without LOCALAPPDATA, %q is not absolute", got)
	}
}

func TestOpenerFallsBack(t *testing.T) {
	chrome := filepath.Join("pf", "Google", "Chrome", "Application", "chrome.exe")
	for name, tc := range map[string]struct {
		mode              launchMode
		files             []string
		startErr          error
		started, fallback int
	}{
		"browser mode ignores chromium": {mode: modeBrowser, files: []string{chrome}, fallback: 1},
		"app":                           {mode: modeApp, files: []string{chrome}, started: 1},
		"kiosk":                         {mode: modeKiosk, files: []string{chrome}, started: 1},
		"no chromium":                   {mode: modeKiosk, fallback: 1},
		"chromium does not start":       {mode: modeApp, files: []string{chrome}, startErr: errors.New("denied"), started: 1, fallback: 1},
	} {
		var started, fallback []string
		env := fakeMachine(tc.files, nil)
		env.start = func(exe string, args []string) error {
			started = append(started, exe)
			if !slices.Contains(args, "--app=http://x") {
				t.Errorf("%s: args %v", name, args)
			}
			return tc.startErr
		}
		env.fallback = func(url string) { fallback = append(fallback, url) }
		newOpener(tc.mode, env)("http://x")
		if len(started) != tc.started || len(fallback) != tc.fallback {
			t.Errorf("%s: started %v, fallback %v", name, started, fallback)
		}
	}
}
