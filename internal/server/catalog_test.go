package server

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	filehost "serverus/internal/downloader/resolve"
	"serverus/internal/visuals/mega"
	"serverus/internal/visuals/mega/megatest"

	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/providers"
	"serverus/internal/visuals/sheets"
	st "serverus/internal/visuals/sheets/sheetstest"
	"serverus/internal/visuals/ytdlp"
)

const (
	testSheetID = "1AbCdEfGhIjKlMnOpQrStUvWxYz"
	testSheet   = "https://docs.google.com/spreadsheets/d/" + testSheetID + "/edit"
)

// rewriteTo sends every request to a local server, which reads the host asked
// for from X-Host. No test reaches the network.
type rewriteTo struct{ addr string }

func (t rewriteTo) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("X-Host", req.URL.Host)
	clone.URL.Scheme, clone.URL.Host = "http", t.addr
	res, err := http.DefaultTransport.RoundTrip(clone)
	if res != nil {
		res.Request = req
	}
	return res, err
}

type catalogFixture struct {
	visualsFixture
	web    *httptest.Server
	mu     sync.Mutex
	files  map[string][]byte // by path
	tools  *ytdlp.Manager
	stream []string // the last yt-dlp command line
	mega   *megatest.Fake
}

func zipOf(files map[string]string) []byte {
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for name, body := range files {
		w, _ := zw.Create(name)
		w.Write([]byte(body))
	}
	zw.Close()
	return out.Bytes()
}

// The first bytes of a .mp4, and of a .png.
const (
	mp4Data = "\x00\x00\x00\x18ftypmp42 video"
	pngData = "\x89PNG\r\n image"
)

func (f *catalogFixture) serve(path string, data []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.files[path] = data
}

// setupCatalog is the visuals node with a download worker, a local web and
// video tools that run nothing.
func setupCatalog(t *testing.T) *catalogFixture {
	t.Helper()
	f := &catalogFixture{visualsFixture: setupVisuals(t), files: map[string][]byte{}, mega: megatest.New()}
	// The fixture .sng has no metadata of its own: name it, so that it matches.
	song := songNamed(t, f.store, "Packed.sng")
	song.Title, song.Artist = "Packed", "Band"
	if err := f.store.UpsertSong(context.Background(), song); err != nil {
		t.Fatal(err)
	}
	f.web = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		data, ok := f.files[r.URL.Path]
		f.mu.Unlock()
		switch {
		case strings.HasSuffix(r.Header.Get("X-Host"), "mega.co.nz"):
			f.mega.ServeHTTP(w, r)
		// Google Drive's listing of a folder.
		case r.URL.Path == "/embeddedfolderview":
			f.mu.Lock()
			page, ok := f.files["/folder/"+r.URL.Query().Get("id")]
			f.mu.Unlock()
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Write(page)
		// Google Drive's page for a file it cannot scan for viruses.
		case r.Header.Get("X-Host") == "drive.usercontent.google.com" && r.URL.Query().Get("uuid") == "":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprintf(w, `<form id="download-form" action="https://drive.usercontent.google.com/download" method="get">
				<input type="hidden" name="id" value="%s"><input type="hidden" name="confirm" value="t">
				<input type="hidden" name="uuid" value="abc"></form>`, r.URL.Query().Get("id"))
		case r.Header.Get("X-Host") == "drive.usercontent.google.com":
			w.Header().Set("Content-Disposition", `attachment; filename="Big Pack.zip"`)
			f.mu.Lock()
			w.Write(f.files["/drive/"+r.URL.Query().Get("id")])
			f.mu.Unlock()
		case !ok:
			http.NotFound(w, r)
		default:
			w.Write(data)
		}
	}))
	t.Cleanup(f.web.Close)

	f.tools = ytdlp.New(filepath.Join(t.TempDir(), "tools"))
	f.tools.GOOS, f.tools.GOARCH = "windows", "amd64"
	f.tools.LookPath = func(name string) (string, error) { return name, nil }
	f.tools.Output = func(_ context.Context, path string, _ ...string) (string, error) {
		return map[string]string{"yt-dlp": "2026.12.12", "deno": "deno 2.9.10"}[path], nil
	}
	f.tools.Stream = func(_ context.Context, _ string, args []string, line func(string)) error {
		f.mu.Lock()
		f.stream = args
		f.mu.Unlock()
		if strings.HasSuffix(args[len(args)-1], "=unavailabl1") {
			line("ERROR: [youtube] unavailabl1: Video unavailable")
			return fmt.Errorf("exit status 1")
		}
		line("serverus-progress 10 20 NA")
		for i, a := range args {
			if a == "-P" {
				return os.WriteFile(filepath.Join(args[i+1], "video.mp4"), []byte(mp4Data), 0o644)
			}
		}
		return nil
	}

	registry := providers.NewRegistry()
	worker := downloader.New(f.store, registry, f.cfg.Server.SongsDirs)
	transport := rewriteTo{f.web.Listener.Addr().String()}
	f.bare = New(f.cfg, f.store, WithDownloads(registry, worker), WithTools(f.tools), func(s *server) {
		s.files = &filehost.Client{Transport: transport, Direct: sheets.Downloadable, Timeout: -1}
		s.sheetClient = &http.Client{Transport: transport}
		s.mega = &mega.Client{Transport: transport, Wait: time.Millisecond}
	})
	_, token := newSession(t, f.store, "catalog-admin", db.RoleAdmin, time.Hour)
	bare := f.bare
	f.admin = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+token)
		bare.ServeHTTP(w, r)
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- worker.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	return f
}

func songNamed(t *testing.T, store *db.DB, path string) db.Song {
	t.Helper()
	songs, err := store.ListSongsByGame(context.Background(), "clone-hero")
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(songs, func(s db.Song) bool { return s.FilePath == path })
	if i < 0 {
		t.Fatalf("no song %s", path)
	}
	return songs[i]
}

func testWorkbook() []byte {
	return st.Build(
		st.Tab{Name: "Performance Mode", Rows: [][]st.Cell{
			st.Row(st.T("Source"), st.T("Entire Set"), st.T("Singles"), st.T("Credit")),
			st.Row(st.T("Game One"), st.L("Download", "https://drive.google.com/file/d/pack1/view"),
				st.L("Folder", "https://drive.google.com/drive/folders/singles0001"), st.T("Alice")),
			st.Row(st.T("Misc.")),
			st.Row(st.L("Highways", "https://example.org/highways.zip")),
			st.Row(st.L("Venues", "https://example.org/venue")),
		}},
		st.Tab{Name: "Time Codes", Rows: [][]st.Cell{
			st.Row(st.T("Artist"), st.T("Song"), st.T("Charter"), st.T("Offset"), st.T("Video Source")),
			st.Row(st.T("Band"), st.T("Fire"), st.T("Alice"), st.T("-3400"), st.L("YouTube", "https://youtu.be/dQw4w9WgXcQ")),
			st.Row(st.T("Band"), st.T("Packed"), st.T(""), st.T("100"), st.L("YouTube", "https://youtu.be/aaaaaaaaaaa")),
			st.Row(st.T("Band"), st.T("Missing"), st.T(""), st.T("100"), st.L("YouTube", "https://youtu.be/bbbbbbbbbbb")),
		}})
}
