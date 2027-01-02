package server

import (
	"bufio"
	"context"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"time"

	filehost "serverus/internal/downloader/resolve"
	"serverus/internal/visuals"
	"serverus/internal/visuals/sheets"
)

// A variable so that tests can shorten it.
var stallTimeout = 2 * time.Minute

// catalogClient downloads the files of the catalog. Packs take long, so there is
// no limit on the whole of a download, only on how long it may stand still.
func catalogClient() *filehost.Client {
	c := filehost.NewClient()
	c.Direct, c.Timeout = sheets.Downloadable, -1
	return c
}

// remoteFile is a catalog file being downloaded.
type remoteFile struct {
	*bufio.Reader
	name  string // with an extension where one can be told
	ext   string // lower-cased
	size  int64  // -1 if unknown
	close func()
}

type meter struct {
	r           io.Reader
	done, total int64
	limit       int64
	stall       *time.Timer
	report      func(done, total int64)
}

func (m *meter) Read(b []byte) (int, error) {
	n, err := m.r.Read(b)
	m.stall.Reset(stallTimeout)
	if m.done += int64(n); m.done > m.limit {
		return n, visuals.ErrZipTooBig
	}
	m.report(m.done, m.total)
	return n, err
}

var knownExts = []string{".zip", ".mp4", ".webm", ".ogv", ".avi", ".mpeg", ".png", ".jpg", ".jpeg", ".webp"}

// fetchRemote opens a link to one file.
func (s *server) fetchRemote(ctx context.Context, link, title string, limit int64, report func(done, total int64)) (*remoteFile, error) {
	return s.fetchFrom(ctx, s.openLink(link), title, limit, report)
}

// fetchFrom opens a file and watches over it: it is given up if it stands still
// or passes limit. title names a file whose host does not.
func (s *server) fetchFrom(ctx context.Context, open opener, title string, limit int64, report func(done, total int64)) (*remoteFile, error) {
	ctx, cancel := context.WithCancel(ctx)
	stall := time.AfterFunc(stallTimeout, cancel)
	file, err := open(ctx)
	if err != nil {
		stall.Stop()
		cancel()
		return nil, err
	}
	done := func() {
		stall.Stop()
		file.body.Close()
		cancel()
	}
	if file.size > limit {
		done()
		return nil, visuals.ErrZipTooBig
	}
	buffered := bufio.NewReaderSize(&meter{r: file.body, total: file.size, limit: limit, stall: stall, report: report}, 64<<10)
	name := file.name
	ext := strings.ToLower(filepath.Ext(name))
	if !slices.Contains(knownExts, ext) {
		head, _ := buffered.Peek(16)
		ext = visuals.SniffExt(head)
		if name == "" {
			name = title
		}
		name += ext
	}
	return &remoteFile{Reader: buffered, name: visuals.CleanName(name), ext: ext, size: file.size, close: done}, nil
}
