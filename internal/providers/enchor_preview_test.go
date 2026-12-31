package providers

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"serverus/internal/sng/sngtest"
)

const previewID = "0123456789abcdef0123456789abcdef"

// rangeHost serves files and records the Range of every request.
func rangeHost(t *testing.T, files map[string][]byte) (*EnchorProvider, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var ranges []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		ranges = append(ranges, r.Header.Get("Range"))
		mu.Unlock()
		data, ok := files[strings.TrimPrefix(r.URL.Path, "/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	}))
	t.Cleanup(ts.Close)
	e := NewEnchorProvider()
	e.FilesBaseURL = ts.URL
	return e, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(ranges)
	}
}

func TestEnchorPreview(t *testing.T) {
	song := bytes.Repeat([]byte("0123456789"), 20<<10)
	guitar := bytes.Repeat([]byte("guitar"), 100)
	chart := sngtest.Build([]string{"name", "x"},
		sngtest.File{Name: "notes.chart", Data: []byte("notes")},
		sngtest.File{Name: "guitar.opus", Data: guitar},
		sngtest.File{Name: "crowd.opus", Data: []byte("crowd")},
		sngtest.File{Name: "song.ogg", Data: song})
	e, ranges := rangeHost(t, map[string][]byte{previewID + ".sng": chart})

	ctx := context.Background()
	p, err := e.Preview(ctx, previewID)
	if err != nil {
		t.Fatal(err)
	}
	if p.Clip || len(p.Tracks) != 2 || p.Tracks[0].Type != "audio/ogg" || p.Tracks[1].Type != "audio/ogg; codecs=opus" {
		t.Fatalf("preview %+v", p)
	}
	if got := ranges(); len(got) != 1 || got[0] != "bytes=0-16383" {
		t.Errorf("layout requests %v", got)
	}

	stream := p.Tracks[0].Open(ctx)
	defer stream.Close()
	if size, err := stream.Seek(0, io.SeekEnd); err != nil || size != int64(len(song)) {
		t.Fatalf("size %d, %v", size, err)
	}
	stream.Seek(12345, io.SeekStart)
	got, err := io.ReadAll(stream)
	if err != nil || !bytes.Equal(got, song[12345:]) {
		t.Fatalf("stream: %d bytes, %v", len(got), err)
	}
	// One request reads to the end of the file, not of the package.
	if got := ranges(); len(got) != 2 {
		t.Errorf("requests %v", got)
	}
	if other, err := io.ReadAll(p.Tracks[1].Open(ctx)); err != nil || !bytes.Equal(other, guitar) {
		t.Errorf("guitar: %v", err)
	}

	before := len(ranges())
	if _, err := e.Preview(ctx, previewID); err != nil || len(ranges()) != before {
		t.Errorf("layout was not cached: %v", err)
	}
}

func TestEnchorPreviewErrors(t *testing.T) {
	e, ranges := rangeHost(t, nil)
	for _, id := range []string{"", "../secret", strings.Repeat("z", 32)} {
		if _, err := e.Preview(context.Background(), id); !errors.Is(err, ErrNoSong) {
			t.Errorf("%q: %v", id, err)
		}
	}
	if len(ranges()) != 0 {
		t.Error("an invalid ID reached the host")
	}
	if _, err := e.Preview(context.Background(), previewID); !errors.Is(err, ErrNoSong) {
		t.Errorf("unknown song: %v", err)
	}

	// A host that ignores Range would send the whole chart.
	whole := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write(sngtest.Build(nil, sngtest.File{Name: "song.ogg", Data: []byte("x")}))
	}))
	defer whole.Close()
	e.FilesBaseURL = whole.URL
	if _, err := e.Preview(context.Background(), previewID); err == nil {
		t.Error("accepted a full response")
	}
}

func TestEnchorPreviewMetadata(t *testing.T) {
	ms, unset := 65000, -1
	e := NewEnchorProvider()
	got := e.result(enchorSong{PreviewMS: &ms, Modified: "2024-01-08T06:29:16.000Z"})
	if got.PreviewStartMS != 65000 || got.ModifiedAt != "2024-01-08T06:29:16.000Z" {
		t.Errorf("result %+v", got)
	}
	if got := e.result(enchorSong{PreviewMS: &unset, Modified: "soon"}); got.PreviewStartMS != 0 || got.ModifiedAt != "" {
		t.Errorf("unset: %+v", got)
	}
}
