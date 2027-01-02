package ytdlp

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Manager finds and installs the tools. Use New; the fields are replaced in
// tests, which run no program and reach no network.
type Manager struct {
	Dir      string // where Serverus puts the tools it installs
	GOOS     string
	GOARCH   string
	LookPath func(string) (string, error)
	Output   func(ctx context.Context, path string, args ...string) (string, error)
	Stream   func(ctx context.Context, path string, args []string, line func(string)) error
	API      string // of GitHub
	Client   *http.Client

	mu       sync.Mutex
	job      Job
	inUse    int
	versions map[string]versionOf
}

// New returns a manager of the tools in dir.
func New(dir string) *Manager {
	return &Manager{Dir: dir, GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, LookPath: exec.LookPath,
		Output: output, Stream: stream, API: "https://api.github.com", Client: releaseClient(trusted)}
}

// trusted limits downloads to GitHub and where it keeps release files.
func trusted(u *url.URL) bool {
	host := u.Hostname()
	return u.Scheme == "https" && (host == "api.github.com" || host == "github.com" || strings.HasSuffix(host, ".githubusercontent.com"))
}

func output(ctx context.Context, path string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := command(ctx, path, args...).CombinedOutput()
	return string(out), err
}

// Tool is what is known of yt-dlp or of the JavaScript runtime.
type Tool struct {
	Installed bool   `json:"installed"`
	Name      string `json:"name"` // yt-dlp, deno, node or qjs
	Version   string `json:"version"`
	Managed   bool   `json:"managed"` // installed by Serverus
	path      string
}

// Status is what the tools endpoints report.
type Status struct {
	Supported bool `json:"supported"` // Serverus can install them on this system
	Ready     bool `json:"ready"`     // videos can be downloaded
	Managed   bool `json:"managed"`   // there is something of Serverus's to remove
	YtDlp     Tool `json:"ytdlp"`
	Runtime   Tool `json:"runtime"`
	Job       Job  `json:"job"`
}

func (m *Manager) supported() bool {
	return m.GOOS == "windows" && (m.GOARCH == "amd64" || m.GOARCH == "arm64")
}

func (m *Manager) exe(name string) string {
	if m.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(m.Dir, name)
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

// Status reports the tools. It runs each one found to ask its version.
func (m *Manager) Status(ctx context.Context) Status {
	s := Status{Supported: m.supported(), YtDlp: m.ytdlp(ctx), Runtime: m.jsRuntime(ctx), Job: m.Job()}
	s.Ready = s.YtDlp.Installed && s.Runtime.Installed
	s.Managed = isFile(m.exe("yt-dlp")) || isFile(m.exe("deno"))
	return s
}

// ytdlp is Serverus's own copy, else the one in PATH.
func (m *Manager) ytdlp(ctx context.Context) Tool {
	t := Tool{Name: "yt-dlp"}
	if path := m.exe("yt-dlp"); isFile(path) {
		t.Installed, t.Managed, t.path = true, true, path
	} else if path, err := m.LookPath("yt-dlp"); err == nil {
		t.Installed, t.path = true, path
	}
	if t.Installed {
		// Without the user's settings, which can name commands to run.
		t.Version = strings.TrimSpace(m.version(ctx, t.path, "--ignore-config", "--version"))
	}
	return t
}

var versionNumber = regexp.MustCompile(`(\d+)[.-](\d+)[.-](\d+)`)

// atLeast reports whether version is major.minor or newer.
func atLeast(version string, major, minor int) bool {
	parts := versionNumber.FindStringSubmatch(version)
	if parts == nil {
		return false
	}
	a, _ := strconv.Atoi(parts[1])
	b, _ := strconv.Atoi(parts[2])
	return a > major || (a == major && b >= minor)
}

// The runtimes yt-dlp takes, in the order tried, with the oldest it accepts.
var runtimes = []struct {
	name, arg    string
	major, minor int
}{{"deno", "--version", 2, 3}, {"node", "--version", 22, 0}, {"qjs", "--help", 0, 0}}

// jsRuntime is one in PATH that yt-dlp accepts, else Serverus's own Deno.
func (m *Manager) jsRuntime(ctx context.Context) Tool {
	check := func(path string, i int) (Tool, bool) {
		r := runtimes[i]
		version := versionNumber.FindString(m.version(ctx, path, r.arg))
		return Tool{Installed: true, Name: r.name, Version: version, path: path}, atLeast(version, r.major, r.minor)
	}
	for i, r := range runtimes {
		if path, err := m.LookPath(r.name); err == nil {
			if t, ok := check(path, i); ok {
				return t
			}
		}
	}
	if path := m.exe("deno"); isFile(path) {
		if t, ok := check(path, 0); ok {
			t.Managed = true
			return t
		}
	}
	return Tool{}
}

type versionOf struct {
	size     int64
	modified time.Time
	text     string
}

// version is what a program says of itself, asked once per file.
func (m *Manager) version(ctx context.Context, path string, args ...string) string {
	var known versionOf
	if info, err := os.Stat(path); err == nil {
		known.size, known.modified = info.Size(), info.ModTime()
	}
	m.mu.Lock()
	old, ok := m.versions[path]
	m.mu.Unlock()
	if ok && old.size == known.size && old.modified.Equal(known.modified) {
		return old.text
	}
	out, err := m.Output(ctx, path, args...)
	first, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
	// qjs exits with an error after saying its version.
	if err != nil && !versionNumber.MatchString(first) {
		return ""
	}
	known.text = strings.TrimSpace(first)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.versions == nil {
		m.versions = map[string]versionOf{}
	}
	m.versions[path] = known
	return known.text
}
