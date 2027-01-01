package main

import (
	"context"
	"io"

	"serverus/internal/updater"
)

// options is how run was launched.
type options struct {
	configPath, dbPath string
	browse             func(string) // nil leaves the browser alone at startup
	trayOpen           func(string) // the tray's "Open Serverus"
	console            io.Writer    // nil logs to the file only
	tray               bool         // show the system tray icon
	note               string       // logged once the log is open
	ctx                context.Context
	updater            *updater.Service // nil if unavailable
	exe                string
	restart            func() // starts Serverus again; nil if it cannot
	// All nil in tests, which show no window.
	handOver    func(port int) bool                      // asks the running instance to open
	outside     func(string)                             // opens from a second launch, which cannot keep a window
	listen      func(port int, url string) (stop func()) // serves those requests
	closeWindow func()
	hotkey      *globalHotkey // released by closeWindow
}
