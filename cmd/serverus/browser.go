package main

import (
	"log/slog"
	"path/filepath"
)

// chromiumBrowsers are tried in this order. Each dir is relative to a Program
// Files or per-user install root.
var chromiumBrowsers = []struct{ exe, dir string }{
	{"msedge.exe", "Microsoft/Edge/Application"},
	{"chrome.exe", "Google/Chrome/Application"},
	{"brave.exe", "BraveSoftware/Brave-Browser/Application"},
}

var installRoots = []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"}

// browserEnv is what finding and starting a browser needs from the machine.
type browserEnv struct {
	getenv   func(string) string
	isFile   func(string) bool
	lookPath func(string) (string, error)
	start    func(exe string, args []string) error
	fallback func(url string) // the default browser
}

// findChromium looks for each browser where it installs itself, then on PATH.
func findChromium(env browserEnv) (path string, ok bool) {
	for _, b := range chromiumBrowsers {
		for _, name := range installRoots {
			root := env.getenv(name)
			if root == "" {
				continue
			}
			if path := filepath.Join(root, filepath.FromSlash(b.dir), b.exe); env.isFile(path) {
				return path, true
			}
		}
		if path, err := env.lookPath(b.exe); err == nil {
			return path, true
		}
	}
	return "", false
}

// browserProfile is the user data folder of the app and kiosk windows. It keeps
// the login between launches.
func browserProfile(getenv func(string) string) string {
	if local := getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "Serverus", "browser-profile")
	}
	dir, err := filepath.Abs("browser-profile") // in the data folder
	if err != nil {
		return "browser-profile"
	}
	return dir
}

// chromiumArgs opens url in app or kiosk mode.
//
// The separate profile is what makes the switches work: with the everyday one, a
// browser that is already running (Edge usually is) takes over the launch and
// ignores --start-fullscreen. Kiosk is not --kiosk, which leaves no way out
// without Alt+F4 and in Edge is documented as InPrivate, losing the login.
func chromiumArgs(mode launchMode, url, profile string) []string {
	args := []string{
		"--app=" + url,
		"--user-data-dir=" + profile,
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-sync",            // or a new Edge profile shows a sync popup over the app
		"--disable-background-mode", // closing the window ends the browser
		// Song previews started with a gamepad, which browsers do not count as input.
		"--autoplay-policy=no-user-gesture-required",
	}
	if mode == modeKiosk {
		args = append(args, "--start-fullscreen")
	}
	return args
}

// newOpener returns how URLs are shown in mode. Without a Chromium browser, app
// and kiosk modes fall back to the default browser.
func newOpener(mode launchMode, env browserEnv) func(url string) {
	if mode == modeBrowser {
		return env.fallback
	}
	return func(url string) {
		exe, ok := findChromium(env)
		if !ok {
			slog.Warn("no Edge, Chrome or Brave found, opening the default browser instead", "mode", mode)
			env.fallback(url)
			return
		}
		if err := env.start(exe, chromiumArgs(mode, url, browserProfile(env.getenv))); err != nil {
			slog.Warn("could not start the browser, opening the default one instead",
				"mode", mode, "browser", exe, "err", err)
			env.fallback(url)
			return
		}
		slog.Info("opened the browser", "mode", mode, "browser", exe, "url", url)
	}
}
