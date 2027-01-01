package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"time"

	"serverus/internal/updater"
	"serverus/internal/version"
)

// restartArgs are the flags of this run, for the version an update starts.
func restartArgs(set *flag.FlagSet) (args []string) {
	set.Visit(func(f *flag.Flag) {
		switch "-" + f.Name {
		case "-reset-password", "-user", updater.AfterUpdateFlag, reopenFlag:
			return
		}
		args = append(args, "-"+f.Name+"="+f.Value.String())
	})
	return args
}

// newUpdater returns the updater of this exe, or nil if it cannot be found.
// quit must shut the app down.
func newUpdater(ctx context.Context, args []string, quit func(), restore func() []string) (*updater.Service, string) {
	exe, err := os.Executable()
	if err != nil {
		slog.Warn("updates unavailable", "err", err)
		return nil, ""
	}
	return updater.New(ctx, updater.Options{Current: version.Current, Exe: exe, Args: args, Quit: quit,
		Restore: restore}), exe
}

// cleanupUpdate removes what an earlier update left behind.
func cleanupUpdate(exe string) {
	if exe != "" {
		go updater.Cleanup(exe, os.TempDir(), 20, 500*time.Millisecond)
	}
}
