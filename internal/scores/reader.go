package scores

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// FileName is the only file a Reader is meant to be pointed at.
const FileName = "scoredata.bin"

// Status says whether a scoredata.bin could be read.
type Status string

const (
	StatusOK          Status = "ok"
	StatusMissing     Status = "missing"     // no file, or no path to look at
	StatusUnsupported Status = "unsupported" // a layout not known here
	StatusInvalid     Status = "invalid"     // not a scoredata.bin, or damaged
	StatusUnreadable  Status = "unreadable"  // the system refused
)

const (
	maxFile  = 32 << 20
	attempts = 3
	pause    = 50 * time.Millisecond
)

// DefaultPath is where Clone Hero keeps its scores on Windows, or "" where that
// is not known.
func DefaultPath() string {
	home := os.Getenv("USERPROFILE")
	if runtime.GOOS != "windows" || home == "" {
		return ""
	}
	return filepath.Join(home, "AppData", "LocalLow", "srylain Inc_", "Clone Hero", FileName)
}

// Reader reads a scoredata.bin again only when it has changed. Clone Hero may be
// running: the file is copied into memory and closed at once. The zero value is
// ready for use.
type Reader struct {
	mu      sync.Mutex
	path    string
	size    int64
	modTime time.Time
	file    File
	status  Status
}

// Read returns the records of the file at path. They are shared and must not be
// changed; there are none unless the status is StatusOK.
func (r *Reader) Read(path string) (File, Status) {
	if path == "" {
		return nil, StatusMissing
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	var status Status
	for attempt := range attempts {
		if attempt > 0 {
			time.Sleep(pause) // the game may be in the middle of saving
		}
		before, err := os.Stat(path) // does not open the file
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return nil, StatusMissing
		case err != nil || !before.Mode().IsRegular() || before.Size() > maxFile:
			return nil, StatusUnreadable
		}
		if r.status != "" && r.path == path && r.size == before.Size() && r.modTime.Equal(before.ModTime()) {
			return r.file, r.status
		}
		data, err := readFile(path)
		if err != nil {
			status = StatusUnreadable
			continue
		}
		after, err := os.Stat(path)
		if err != nil || after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
			status = StatusUnreadable // changed while it was read
			continue
		}
		var file File
		file, err = Parse(data)
		switch {
		case err == nil:
			status = StatusOK
		case errors.Is(err, ErrVersion):
			status = StatusUnsupported
		default:
			status = StatusInvalid
			continue
		}
		r.remember(path, before, file, status)
		return file, status
	}
	// A file that stayed damaged is not opened again until it changes.
	if status == StatusInvalid {
		if info, err := os.Stat(path); err == nil {
			r.remember(path, info, nil, status)
		}
	}
	return nil, status
}

func (r *Reader) remember(path string, info fs.FileInfo, file File, status Status) {
	r.path, r.size, r.modTime, r.file, r.status = path, info.Size(), info.ModTime(), file, status
}

func readFile(path string) ([]byte, error) {
	f, err := OpenShared(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, maxFile))
}
