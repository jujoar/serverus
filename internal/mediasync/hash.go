package mediasync

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"

	"serverus/internal/db"
	"serverus/internal/media"
)

// One file is hashed at a time, so that the disk is not thrashed.
var turn = make(chan struct{}, 1)

// cached is the stored hash of a file that has not changed since it was read.
func cached(ctx context.Context, store *db.DB, path string, info fs.FileInfo) (string, bool, error) {
	return store.MediaHash(ctx, path, info.Size(), info.ModTime().UnixNano())
}

// Sum returns the SHA-256 of a file, reading it only if its size or mtime changed
// since it was last summed.
func Sum(ctx context.Context, store *db.DB, path string, info fs.FileInfo) (string, error) {
	if sha, ok, err := cached(ctx, store, path, info); ok || err != nil {
		return sha, err
	}
	select {
	case turn <- struct{}{}:
		defer func() { <-turn }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	if sha, ok, err := cached(ctx, store, path, info); ok || err != nil { // summed while waiting
		return sha, err
	}
	h := sha256.New()
	// Opened anew for each read, so that it can be deleted meanwhile.
	if _, err := io.Copy(h, Reader(ctx, media.File(path, info).Open())); err != nil {
		return "", err
	}
	sha := hex.EncodeToString(h.Sum(nil))
	return sha, store.SetMediaHash(ctx, path, sha, info.Size(), info.ModTime().UnixNano())
}

type reader struct {
	ctx context.Context
	r   io.Reader
}

func (r reader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

// Reader reads r until ctx is canceled.
func Reader(ctx context.Context, r io.Reader) io.Reader { return reader{ctx, r} }
