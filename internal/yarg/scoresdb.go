package yarg

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"sync"
	"time"

	"serverus/internal/scores"
)

// YARG keeps its scores in SQLite with a rollback journal and gives up on a
// locked file after 0.1 s. So the live file is never opened as a database: its
// bytes are copied while no journal exists, and only the copy is queried.

// ScoresName is the only file a ScoreReader is meant to be pointed at.
const ScoresName = "scores.db"

// StatusBusy means that YARG was writing the file: try again.
const StatusBusy scores.Status = "busy"

const (
	maxScores  = 256 << 20
	sqliteHead = 100 // bytes of the header, which holds the change counter
)

var errBusy = errors.New("scores.db is being written")

// ScoreReader reads a scores.db again only when it has changed. The zero value
// is ready for use.
type ScoreReader struct {
	mu      sync.Mutex
	path    string
	size    int64
	modTime time.Time
	history *History
	status  scores.Status
}

// Read returns what the file at path holds. The History is shared and must not
// be changed; the same one is returned while the file stays the same. While
// YARG writes the file, what was read before stays, if anything was.
func (r *ScoreReader) Read(path string) (*History, scores.Status) {
	if path == "" {
		return nil, scores.StatusMissing
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	info, err := os.Stat(path) // does not open the file
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, scores.StatusMissing
	case err != nil || !info.Mode().IsRegular() || info.Size() > maxScores:
		return nil, scores.StatusUnreadable
	}
	if r.status != "" && r.path == path && r.size == info.Size() && r.modTime.Equal(info.ModTime()) {
		return r.history, r.status
	}
	history, err := readCopy(path, info)
	status := scores.StatusOK
	switch {
	case errors.Is(err, errBusy):
		if r.path == path && r.history != nil {
			return r.history, scores.StatusOK
		}
		return nil, StatusBusy
	case errors.Is(err, errSchema):
		status = scores.StatusUnsupported
	case errors.Is(err, errDatabase):
		status = scores.StatusInvalid
	case err != nil:
		return nil, scores.StatusUnreadable // such as a full temporary drive
	}
	r.path, r.size, r.modTime, r.history, r.status = path, info.Size(), info.ModTime(), history, status
	return history, status
}

// journaled reports whether a write is under way, or was cut short.
func journaled(path string) bool {
	_, err := os.Stat(path + "-journal")
	return !errors.Is(err, fs.ErrNotExist)
}

// readCopy queries a private copy of the file, which is removed at once.
func readCopy(path string, before fs.FileInfo) (*History, error) {
	if journaled(path) {
		return nil, errBusy
	}
	tmp, err := os.CreateTemp("", "serverus-yarg-*.db")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	err = copyLive(tmp, path)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, err
	}
	// A write that began or ended during the copy makes it worthless.
	after, err := os.Stat(path)
	if err != nil || journaled(path) || after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		return nil, errBusy
	}
	same, err := sameHead(path, tmp.Name())
	if err != nil {
		return nil, err
	}
	if !same {
		return nil, errBusy
	}
	return query(tmp.Name(), time.Local)
}

// copyLive copies the file, which is closed again before anything else is done.
func copyLive(to io.Writer, path string) error {
	f, err := scores.OpenShared(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(to, io.LimitReader(f, maxScores))
	return err
}

// sameHead compares the headers, whose change counter moves with every commit.
func sameHead(live, copied string) (bool, error) {
	var heads [2][]byte
	for i, path := range []string{live, copied} {
		f, err := scores.OpenShared(path)
		if err != nil {
			return false, err
		}
		heads[i], err = io.ReadAll(io.LimitReader(f, sqliteHead))
		f.Close()
		if err != nil {
			return false, err
		}
	}
	return bytes.Equal(heads[0], heads[1]), nil
}
