package main

import (
	"log/slog"
	"os"
	"runtime/debug"

	"serverus/internal/logging"
)

// captureCrashes sends the trace of a fatal crash, which no terminal would show,
// to a file beside the log. The log itself stays closed to it, so it can rotate.
func captureCrashes(logPath string) {
	if logPath == "" {
		return
	}
	path, flags := logPath+".crash", os.O_CREATE|os.O_WRONLY|os.O_APPEND
	if info, err := os.Stat(path); err == nil && info.Size() > logging.DefaultMaxBytes {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(path, flags, 0o644)
	if err == nil {
		defer f.Close() // SetCrashOutput keeps its own copy of the handle
		err = debug.SetCrashOutput(f, debug.CrashOptions{})
	}
	if err != nil {
		slog.Warn("crash log unavailable", "err", err)
	}
}
