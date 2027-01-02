package media

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"sync"
	"time"
)

// Held for reading while a file is open, so that Exclusive can wait for that.
var open sync.RWMutex

// Exclusive waits for reads in progress and holds back new ones until release
// is called. Remove a song while holding it.
func Exclusive() (release func()) {
	open.Lock()
	return open.Unlock
}

// Shared holds Exclusive back until release is called. Hold it while reading a
// song's files by other means than this package, and do not nest it.
func Shared() (release func()) {
	open.RLock()
	return open.RUnlock
}

var errChanged = errors.New("the file changed while it was being read")

// file is an io.ReaderAt that opens its file for each read. Windows refuses to
// delete an open file, and a paused player would otherwise keep it open for as
// long as it likes.
type file struct {
	path    string
	size    int64
	modTime time.Time
}

func (f file) ReadAt(b []byte, off int64) (int, error) {
	open.RLock()
	defer open.RUnlock()
	h, err := os.Open(f.path)
	if err != nil {
		return 0, err
	}
	defer h.Close()
	info, err := h.Stat()
	if err != nil {
		return 0, err
	}
	if info.Size() != f.size || !info.ModTime().Equal(f.modTime) {
		return 0, errChanged
	}
	return h.ReadAt(b, off)
}

// File is the file at path as it is now. Like the assets of a song, it is opened
// only while being read, so that a paused player never keeps it from being
// deleted.
func File(path string, info fs.FileInfo) Asset {
	return Asset{info.Name(), info.Size(), info.ModTime(), file{path, info.Size(), info.ModTime()}}
}

const chunkSize = 256 << 10

// buffered reads ahead, so that a stream does not open its file every 32 KiB.
// It serves one reader at a time.
type buffered struct {
	r     io.ReaderAt
	size  int64
	chunk []byte
	start int64 // of chunk
}

func (b *buffered) ReadAt(p []byte, off int64) (n int, err error) {
	for n < len(p) {
		at := off + int64(n)
		if at >= b.size {
			return n, io.EOF
		}
		if at < b.start || at >= b.start+int64(len(b.chunk)) {
			next := make([]byte, min(chunkSize, b.size-at))
			if got, err := b.r.ReadAt(next, at); got < len(next) {
				return n, errors.Join(err, io.ErrUnexpectedEOF)
			}
			b.chunk, b.start = next, at
		}
		n += copy(p[n:], b.chunk[at-b.start:])
	}
	return n, nil
}
