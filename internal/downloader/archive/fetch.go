package archive

import (
	"context"
	"io"
	"os"

	"serverus/internal/diskspace"
	"serverus/internal/downloader/resolve"
)

// MaxFileSize bounds a .zip or .sng as received.
const MaxFileSize = 2 << 30

type reader struct {
	ctx         context.Context
	r           io.Reader
	done, total int64
	report      func(done, total int64)
}

func (r *reader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := r.r.Read(b)
	if r.done += int64(n); n > 0 && r.report != nil {
		r.report(r.done, r.total)
	}
	return n, err
}

// Receive saves src to a temporary file in songsDir, for Stage. total is its
// size, or -1 if unknown; report may be nil. The caller removes the file.
func Receive(ctx context.Context, src io.Reader, songsDir string, total int64, report func(done, total int64)) (string, error) {
	if total > MaxFileSize {
		return "", fail(CodeTooLarge, "the file is too large")
	}
	if err := diskspace.CheckSpace(songsDir, uint64(max(total, 0))); diskspace.IsDiskFull(err) {
		return "", err
	}
	tmp, err := os.CreateTemp(songsDir, tempPrefix+"*.part")
	if err != nil {
		return "", err
	}
	defer tmp.Close()
	n, err := io.Copy(tmp, &reader{ctx: ctx, r: io.LimitReader(src, MaxFileSize+1), total: total, report: report})
	if err == nil && n > MaxFileSize {
		err = fail(CodeTooLarge, "the file is too large")
	}
	if err == nil {
		err = tmp.Close()
	}
	if err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
}

// FromURL downloads the chart behind a direct link into songsDir and returns the
// folder or .sng it added. Providers whose charts live on file hosts use it.
func FromURL(ctx context.Context, client *resolve.Client, link, songsDir string, report func(done, total int64)) (string, error) {
	file, err := client.Open(ctx, link)
	if err != nil {
		return "", err
	}
	defer file.Body.Close()
	temp, err := Receive(ctx, file.Body, songsDir, file.Size, report)
	if err != nil {
		return "", err
	}
	defer os.Remove(temp)
	// The content tells the format; hosts name files as they please.
	staged, err := Stage(ctx, temp, file.Name, songsDir)
	if err != nil {
		return "", err
	}
	defer staged.Discard()
	return staged.Commit()
}
