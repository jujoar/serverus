package main

import "log/slog"

// A second launch hands over to the running instance, whose window only that
// process can show. handOverModes are what it can ask for: "" leaves the mode
// to the running instance, which has its own flags and settings.
var handOverModes = []string{"", modeBrowser.String(), modeApp.String(), modeKiosk.String()}

// openRequested shows url as a second launch asked.
func openRequested(mode, url string, open func(string), openAs func(launchMode) func(string)) {
	slog.Info("opening for a second launch", "mode", mode)
	switch mode {
	case modeBrowser.String():
		openAs(modeBrowser)(url)
	case modeApp.String():
		openAs(modeApp)(url)
	case modeKiosk.String():
		openAs(modeKiosk)(url)
	default:
		open(url)
	}
}
