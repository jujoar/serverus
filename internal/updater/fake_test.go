package updater

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

var ctx = context.Background()

// github is a fake of the releases API and of the asset downloads.
type github struct {
	mu       sync.Mutex
	tag      string
	files    map[string]string // asset name to content
	sums     string            // "" builds them from files
	status   int               // of the API; 0: normal
	requests []*http.Request
	url      string
}

func newGitHub(t *testing.T, tag string) *github {
	g := &github{tag: tag, files: map[string]string{portableName: "new portable exe",
		"Serverus-Setup-" + strings.TrimPrefix(tag, "v") + ".exe": "new setup"}}
	srv := httptest.NewServer(http.HandlerFunc(g.serve))
	t.Cleanup(srv.Close)
	g.url = srv.URL
	return g
}

func (g *github) serve(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.requests = append(g.requests, r)
	if name, ok := strings.CutPrefix(r.URL.Path, "/files/"); ok {
		content := g.files[name]
		if name == sumsName {
			content = g.sumsText()
		}
		fmt.Fprint(w, content)
		return
	}
	etag := `"` + g.tag + `"`
	switch {
	case g.status != 0:
		w.WriteHeader(g.status)
	case r.Header.Get("If-None-Match") == etag:
		w.WriteHeader(http.StatusNotModified)
	default:
		assets := []asset{{Name: sumsName, URL: g.url + "/files/" + sumsName}}
		for name, content := range g.files {
			assets = append(assets, asset{name, g.url + "/files/" + name, int64(len(content))})
		}
		w.Header().Set("ETag", etag)
		json.NewEncoder(w).Encode(map[string]any{"tag_name": g.tag, "body": "## New\n- things",
			"html_url": releasePages + "releases/tag/" + g.tag, "published_at": "2027-01-02T03:04:05Z",
			"assets": assets})
	}
}

func (g *github) sumsText() string {
	if g.sums != "" {
		return g.sums
	}
	var b strings.Builder
	for name, content := range g.files {
		fmt.Fprintf(&b, "%x  %s\n", sha256.Sum256([]byte(content)), name)
	}
	return b.String()
}

type started struct {
	name string
	args []string
}

type fixture struct {
	*Service
	gh      *github
	exe     string
	mu      sync.Mutex
	started []started
	quit    bool
	fail    int // how many Start calls fail
}

func newFixture(t *testing.T, gh *github, installed bool) *fixture {
	t.Helper()
	dir := t.TempDir()
	f := &fixture{gh: gh, exe: filepath.Join(dir, portableName)}
	write(t, f.exe, "old exe")
	if installed {
		write(t, filepath.Join(dir, "unins000.exe"), "")
	}
	f.Service = New(ctx, Options{Current: "1.2.0", Exe: f.exe, Args: []string{"-no-browser=true", "-kiosk=true"},
		Endpoint: gh.url + "/latest", TempDir: t.TempDir(), Supported: true,
		AllowURL: func(u *url.URL) bool { return strings.HasPrefix(u.String(), gh.url) },
		Quit:     func() { f.quit = true },
		Start: func(name string, args ...string) (func() error, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			f.started = append(f.started, started{name, args})
			if f.fail > 0 {
				f.fail--
				return nil, errors.New("cannot start")
			}
			return func() error { return nil }, nil
		}})
	return f
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "<missing>"
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func notBusy(context.Context) (bool, error) { return false, nil }

func (f *fixture) check(t *testing.T) {
	t.Helper()
	if err := f.Check(ctx); err != nil {
		t.Fatal(err)
	}
}

// install runs an installation to its end.
func (f *fixture) install(t *testing.T, busy func(context.Context) (bool, error)) Status {
	t.Helper()
	f.check(t)
	if err := f.Install(ctx, busy); err != nil {
		t.Fatal(err)
	}
	f.Wait()
	return f.Status()
}

// leftovers are the temp folders of an update.
func (f *fixture) leftovers() []string {
	found, _ := filepath.Glob(filepath.Join(f.opts.TempDir, "*"))
	return found
}
