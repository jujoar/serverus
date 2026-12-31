package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// installMarker is written beside the exe by the installer.
const installMarker = "installed.ini"

// pickDataDir chooses where config.json, the database and the log live. An
// installed copy, or one in a read-only folder, uses the user's own
// %LOCALAPPDATA%\Serverus. A portable copy keeps using the folder it is started
// from, or its own folder if that one is read-only.
func pickDataDir(cwd, exeDir, localAppData string, writable func(string) bool) string {
	_, err := os.Stat(filepath.Join(exeDir, installMarker))
	if (err == nil || !writable(exeDir)) && localAppData != "" {
		return filepath.Join(localAppData, "Serverus")
	}
	if writable(cwd) {
		return cwd
	}
	return exeDir
}

func writableDir(dir string) bool {
	f, err := os.CreateTemp(dir, ".serverus-write-*")
	if err != nil {
		return false
	}
	f.Close()
	_ = os.Remove(f.Name())
	return true
}

// useDataDir makes the data folder the working directory, which every relative
// path in the config resolves against. Elsewhere than Windows it stays put.
func useDataDir() error {
	if runtime.GOOS != "windows" {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find the executable: %w", err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("find the working directory: %w", err)
	}
	dir := pickDataDir(cwd, filepath.Dir(exe), os.Getenv("LOCALAPPDATA"), writableDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create the data directory: %w", err)
	}
	if err := os.Chdir(dir); err != nil {
		return fmt.Errorf("use the data directory: %w", err)
	}
	return nil
}
