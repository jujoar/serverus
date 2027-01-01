package main

import (
	"log/slog"
	"os/exec"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// restartDelay lets the answer that asked for the restart reach the page, and
// the page say so, before the window closes.
const restartDelay = time.Second

// restarter starts Serverus again, once this process has shut down.
type restarter struct {
	exe   string
	args  []string
	quit  func() // shuts the app down
	start func(exe string, args []string) error
	delay time.Duration
	due   atomic.Bool // the shutdown is for a restart
}

// newRestarter returns the restarter of exe, or nil if that is unknown.
func newRestarter(exe string, args []string, quit func()) *restarter {
	if exe == "" {
		return nil
	}
	return &restarter{exe: exe, args: args, quit: quit, start: startDetached, delay: restartDelay}
}

// request shuts the app down shortly, so that Relaunch starts it again. Games it
// has started keep running, as on quitting.
func (r *restarter) request() {
	time.AfterFunc(r.delay, func() {
		r.due.Store(true)
		// While the window may still be in front, so that the next one can be.
		allowNextForeground()
		r.quit()
	})
}

// Relaunch starts Serverus again if that was asked for; call it once everything
// has shut down, so that the port and the instance lock are free.
func (r *restarter) Relaunch() error {
	if r == nil || !r.due.Swap(false) {
		return nil
	}
	slog.Info("starting again")
	return r.start(r.exe, r.args)
}

// hook is what the server calls to restart; nil without a restarter.
func (r *restarter) hook() func() {
	if r == nil {
		return nil
	}
	return r.request
}

func startDetached(exe string, args []string) error {
	cmd := exec.Command(exe, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// savedModeArgs drops the flags that choose what opens, so that the version
// started again opens as the settings say.
func savedModeArgs(args []string) []string {
	return slices.DeleteFunc(args, func(arg string) bool {
		name, _, _ := strings.Cut(arg, "=")
		return name == "-app" || name == "-kiosk" || name == "-no-browser"
	})
}
