package main

import (
	"os"
	"os/exec"
	"path/filepath"

	"serverus/internal/window"
)

// opener returns how this launch shows URLs, with app and kiosk modes in win;
// nil leaves them to an external browser.
func opener(win *window.Host) func(launchMode) func(url string) {
	return func(mode launchMode) func(url string) {
		env := browserEnv{
			getenv: os.Getenv,
			isFile: func(path string) bool {
				info, err := os.Stat(path)
				return err == nil && !info.IsDir()
			},
			lookPath: exec.LookPath,
			start:    startBrowser,
			fallback: openBrowser,
		}
		if win != nil {
			env.native = win.Open
		}
		return newOpener(mode, env)
	}
}

func startBrowser(exe string, args []string) error {
	cmd := exec.Command(exe, args...)
	cmd.Dir = filepath.Dir(exe) // not the data folder, which it would hold open
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
