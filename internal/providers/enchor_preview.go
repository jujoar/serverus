package providers

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"serverus/internal/media"
	"serverus/internal/sng"
)

const (
	headBytes     = 16 << 10 // covers the layout of an ordinary chart in one request
	maxLayouts    = 64
	layoutTimeout = 15 * time.Second
)

// Preview reads the layout of the .sng with HTTP Range requests and returns its
// audio, which is then streamed range by range: the chart is never downloaded.
func (e *EnchorProvider) Preview(ctx context.Context, providerSongID string) (Preview, error) {
	if raw, err := hex.DecodeString(providerSongID); err != nil || len(raw) != 16 {
		return Preview{}, ErrNoSong
	}
	url := e.FilesBaseURL + "/" + providerSongID + ".sng"
	pkg, err := e.layout(ctx, url)
	if err != nil {
		return Preview{}, fmt.Errorf("enchor preview: %w", err)
	}
	names := make([]string, len(pkg.Entries))
	for i, entry := range pkg.Entries {
		names[i] = entry.Name
	}
	picked, clip := media.Audio(names)
	preview := Preview{Clip: clip}
	for _, i := range picked {
		entry := pkg.Entries[i]
		preview.Tracks = append(preview.Tracks, AudioTrack{
			Type: media.ContentType(entry.Name),
			Open: func(ctx context.Context) io.ReadSeekCloser {
				return &rangeStream{ctx: ctx, client: e.Client, url: url, key: pkg.Key, base: entry.Offset, size: entry.Size}
			},
		})
	}
	return preview, nil
}

// layout returns the header and index of the package at url. A file is named
// after its content, so what was read once stays true.
func (e *EnchorProvider) layout(ctx context.Context, url string) (*sng.Package, error) {
	e.layoutMu.Lock()
	pkg := e.layouts[url]
	e.layoutMu.Unlock()
	if pkg != nil {
		return pkg, nil
	}
	ctx, cancel := context.WithTimeout(ctx, layoutTimeout)
	defer cancel()
	head := &remoteFile{ctx: ctx, client: e.Client, url: url}
	var err error
	if head.head, head.size, err = head.fetch(0, headBytes); err != nil {
		return nil, err
	}
	if pkg, err = sng.Open(head, head.size); err != nil {
		return nil, err
	}
	e.layoutMu.Lock()
	defer e.layoutMu.Unlock()
	if e.layouts == nil || len(e.layouts) >= maxLayouts {
		e.layouts = map[string]*sng.Package{}
	}
	e.layouts[url] = pkg
	return pkg, nil
}

// getRange asks for length bytes from off. Only a partial answer is accepted:
// a whole file would be far more than was asked for.
func getRange(ctx context.Context, client *http.Client, url string, off, length int64) (*http.Response, int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+length-1))
	res, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	contentRange := res.Header.Get("Content-Range") // "bytes 0-99/1234"
	_, total, _ := strings.Cut(contentRange, "/")
	size, err := strconv.ParseInt(total, 10, 64)
	switch {
	case res.StatusCode == http.StatusNotFound:
		err = ErrNoSong
	case res.StatusCode != http.StatusPartialContent:
		err = fmt.Errorf("range request: %s", res.Status)
	case err != nil || !strings.HasPrefix(contentRange, fmt.Sprintf("bytes %d-", off)):
		err = fmt.Errorf("range request: bad Content-Range %q", contentRange)
	}
	if err != nil {
		res.Body.Close()
		return nil, 0, err
	}
	return res, size, nil
}

// remoteFile reads a file over HTTP, keeping its start.
type remoteFile struct {
	ctx    context.Context
	client *http.Client
	url    string
	head   []byte
	size   int64
}

func (f *remoteFile) fetch(off, length int64) ([]byte, int64, error) {
	res, size, err := getRange(f.ctx, f.client, f.url, off, length)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, length))
	return b, size, err
}

func (f *remoteFile) ReadAt(p []byte, off int64) (int, error) {
	if off >= 0 && off+int64(len(p)) <= int64(len(f.head)) {
		return copy(p, f.head[off:]), nil
	}
	if off < 0 || off >= f.size {
		return 0, io.EOF
	}
	b, _, err := f.fetch(off, int64(len(p)))
	if err == nil && len(b) < len(p) {
		err = io.ErrUnexpectedEOF
	}
	return copy(p, b), err
}

// rangeStream is one masked file inside a remote package. It makes one request
// from wherever reading starts, and another only after a seek.
type rangeStream struct {
	ctx             context.Context
	client          *http.Client
	url             string
	key             sng.Key
	base, size, pos int64
	body            io.ReadCloser
}

func (s *rangeStream) Read(p []byte) (int, error) {
	if s.pos >= s.size {
		return 0, io.EOF
	}
	if s.body == nil {
		res, _, err := getRange(s.ctx, s.client, s.url, s.base+s.pos, s.size-s.pos)
		if err != nil {
			return 0, err
		}
		s.body = res.Body
	}
	n, err := s.body.Read(p[:min(int64(len(p)), s.size-s.pos)])
	s.key.XOR(p[:n], s.pos)
	s.pos += int64(n)
	if errors.Is(err, io.EOF) && s.pos < s.size {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}

func (s *rangeStream) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekCurrent:
		offset += s.pos
	case io.SeekEnd:
		offset += s.size
	}
	if offset < 0 {
		return 0, errors.New("seek before the start")
	}
	if offset != s.pos {
		s.Close()
		s.pos = offset
	}
	return offset, nil
}

func (s *rangeStream) Close() error {
	if s.body == nil {
		return nil
	}
	err := s.body.Close()
	s.body = nil
	return err
}
