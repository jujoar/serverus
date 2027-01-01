package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"serverus/internal/config"
)

// launchMode is how the UI is shown when Serverus opens it.
type launchMode int

const (
	modeBrowser launchMode = iota // a tab of the default browser
	modeApp                       // a window without tabs or address bar
	modeKiosk                     // the same, fullscreen
)

func (m launchMode) String() string {
	return [...]string{"browser", "app", "kiosk"}[m]
}

// launchFlags are the flags that decide what opens, and whether it does at startup.
type launchFlags struct{ noBrowser, app, kiosk bool }

func (f *launchFlags) register(fs *flag.FlagSet) {
	fs.BoolVar(&f.noBrowser, "no-browser", false,
		"do not open the browser on startup; wins over -app and -kiosk")
	fs.BoolVar(&f.app, "app", false,
		"open in Serverus's own window (Edge, Chrome or Brave without the WebView2 Runtime)")
	fs.BoolVar(&f.kiosk, "kiosk", false,
		"like -app, but fullscreen (F11 leaves it); wins over -app")
}

// mode applies to startup, to a second launch and to the tray's "Open Serverus".
func (f launchFlags) mode() launchMode {
	switch {
	case f.kiosk:
		return modeKiosk
	case f.app:
		return modeApp
	}
	return modeBrowser
}

// note explains for the log a flag that another one overrode.
func (f launchFlags) note() string {
	switch mode := f.mode(); {
	case f.noBrowser && mode != modeBrowser:
		return fmt.Sprintf("-no-browser wins over -%s: nothing opens at startup; the tray still opens in %s mode", mode, mode)
	case f.app && f.kiosk:
		return "both -app and -kiosk were given: using -kiosk"
	}
	return ""
}

// resolve is the mode to open in: the flags' if -app or -kiosk was given, else
// the one saved in the settings. -no-browser is not a mode: it only keeps
// startup from opening anything.
func (f launchFlags) resolve(explicit bool, saved string) launchMode {
	switch {
	case explicit:
		return f.mode()
	case saved == config.LaunchKiosk:
		return modeKiosk
	case saved == config.LaunchApp:
		return modeApp
	}
	return modeBrowser
}

// savedOpener opens URLs as resolve says, reading the settings each time, so
// that a change applies to the tray at once.
func (f launchFlags) savedOpener(explicit bool, configPath string, open func(launchMode) func(string)) func(string) {
	return func(url string) {
		var saved string
		if cfg, err := config.Load(configPath); err != nil {
			slog.Warn("could not read the launch mode", "err", err)
		} else {
			saved = cfg.LaunchMode
		}
		open(f.resolve(explicit, saved))(url)
	}
}

// consoleWriter is where flag prints usage and errors, just before exiting. A
// GUI build has no console of its own, so it borrows the terminal's.
type consoleWriter struct{}

func (consoleWriter) Write(p []byte) (int, error) {
	useParentConsole(&os.Stderr)
	return os.Stderr.Write(p)
}
