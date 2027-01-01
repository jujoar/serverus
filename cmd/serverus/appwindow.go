package main

import (
	"os"

	"serverus/internal/window"
)

// useWindow gives this run its own window: how URLs are shown, and how a second
// launch reaches it. given says whether -app or -kiosk was.
func (o *options) useWindow(launch launchFlags, given bool) (*window.Host, func(launchMode) func(string)) {
	win := window.New(window.Options{DataDir: webviewProfile(os.Getenv), External: openBrowser})
	openAs := opener(win)
	open := launch.savedOpener(given, o.configPath, openAs)
	o.browse, o.trayOpen, o.closeWindow = open, open, win.Close
	o.outside = launch.savedOpener(given, o.configPath, opener(nil))
	o.hotkey = &globalHotkey{register: win.SetHotkey,
		press: launch.toggler(given, o.configPath, win.Retreat, openAs)}
	var asked string // the mode this launch names, for a running instance
	if given {
		asked = launch.mode().String()
	}
	o.handOver = func(port int) bool { return signalRunning(port, asked) }
	o.listen = func(port int, url string) func() {
		return listenForOpen(port, func(mode string) { openRequested(mode, url, open, openAs) })
	}
	return win, openAs
}

// reopenFlag tells the version an update starts to open the window again.
const reopenFlag = "-reopen-window"

// reopenArgs asks for the window to come back if an update closes it.
func reopenArgs(showing func() (open, fullscreen bool)) func() []string {
	return func() []string {
		switch open, fullscreen := showing(); {
		case !open:
			return nil
		case fullscreen:
			return []string{reopenFlag + "=" + modeKiosk.String()}
		}
		return []string{reopenFlag + "=" + modeApp.String()}
	}
}

// parseWindowMode is the mode reopenFlag names.
func parseWindowMode(name string) launchMode {
	if name == modeKiosk.String() {
		return modeKiosk
	}
	return modeApp
}
