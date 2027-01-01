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
	// native opens url in Serverus's own window: it fails at once without the
	// WebView2 Runtime, and calls failed if the window cannot be made. nil: none.
	native func(url string, fullscreen bool, failed func(error)) error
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

// browserProfile is the user data folder of a browser's app and kiosk windows.
// It keeps the login between launches.
func browserProfile(getenv func(string) string) string {
	return userFolder(getenv, "browser-profile")
}

// webviewProfile is the user data folder of Serverus's own window.
func webviewProfile(getenv func(string) string) string {
	return userFolder(getenv, "webview2")
}

func userFolder(getenv func(string) string, name string) string {
	if local := getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "Serverus", name)
	}
	dir, err := filepath.Abs(name) // in the data folder
	if err != nil {
		return name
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

// newOpener returns how URLs are shown in mode. App and kiosk modes use the
// window of Serverus, or an external browser where that cannot work.
func newOpener(mode launchMode, env browserEnv) func(url string) {
	if mode == modeBrowser {
		return env.fallback
	}
	external := externalOpener(mode, env)
	if env.native == nil {
		return external
	}
	return func(url string) {
		failed := func(err error) {
			slog.Warn("the Serverus window is unavailable, opening an external browser instead",
				"mode", mode, "err", err)
			external(url)
		}
		if err := env.native(url, mode == modeKiosk, failed); err != nil {
			failed(err)
		}
	}
}

// externalOpener shows URLs in an app or kiosk window of Edge, Chrome or Brave.
// Without one of them, it is the default browser.
func externalOpener(mode launchMode, env browserEnv) func(url string) {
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
