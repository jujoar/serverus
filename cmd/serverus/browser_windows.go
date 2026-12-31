package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

// opener returns how this launch shows URLs.
func opener(mode launchMode) func(url string) {
	return newOpener(mode, browserEnv{
		getenv: os.Getenv,
		isFile: func(path string) bool {
			info, err := os.Stat(path)
			return err == nil && !info.IsDir()
		},
		lookPath: exec.LookPath,
		start:    startBrowser,
		fallback: openBrowser,
	})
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
