// Package logging builds the Serverus slog logger.
package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// DefaultMaxBytes is the size at which the log file is rotated.
const DefaultMaxBytes = 5 << 20

var levels = map[string]slog.Level{
	"": slog.LevelInfo, "debug": slog.LevelDebug, "info": slog.LevelInfo,
	"warn": slog.LevelWarn, "error": slog.LevelError,
}

// New returns a text logger writing to stderr and, if path is not empty, to a
// file rotated to path+".1" once it would exceed maxBytes (<= 0 means
// DefaultMaxBytes). The closer closes the file and is never nil on success.
func New(level, path string, maxBytes int64) (*slog.Logger, io.Closer, error) {
	lvl, ok := levels[strings.ToLower(level)]
	if !ok {
		return nil, nil, fmt.Errorf("unknown log level %q", level)
	}
	var out io.Writer = os.Stderr
	var closer io.Closer = io.NopCloser(nil)
	if path != "" {
		if maxBytes <= 0 {
			maxBytes = DefaultMaxBytes
		}
		f := &rotatingFile{path: path, maxBytes: maxBytes}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, nil, fmt.Errorf("create log directory: %w", err)
		}
		if err := f.open(); err != nil {
			return nil, nil, fmt.Errorf("open log file: %w", err)
		}
		// Stderr goes first so that a file error does not silence the console.
		out, closer = io.MultiWriter(os.Stderr, f), f
	}
	return slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{Level: lvl})), closer, nil
}

type rotatingFile struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	size     int64
	file     *os.File // nil after Close or a failed reopen
	closed   bool
}

func (f *rotatingFile) open() error {
	file, err := os.OpenFile(f.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return err
	}
	f.file, f.size = file, info.Size()
	return nil
}

// Write appends one record, rotating first if it would not fit. If the rename
// fails (on Windows, when another process holds the file) it keeps appending
// and tries again on the next write.
func (f *rotatingFile) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.closed {
		return 0, os.ErrClosed
	}
	if f.file != nil && f.size > 0 && f.size+int64(len(p)) > f.maxBytes {
		f.file.Close()
		f.file = nil
		_ = os.Rename(f.path, f.path+".1")
	}
	if f.file == nil {
		if err := f.open(); err != nil {
			return 0, err
		}
	}
	n, err := f.file.Write(p)
	f.size += int64(n)
	return n, err
}

// Close closes the file; later writes fail.
func (f *rotatingFile) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.closed = true
	if f.file == nil {
		return nil
	}
	err := f.file.Close()
	f.file = nil
	return err
}
