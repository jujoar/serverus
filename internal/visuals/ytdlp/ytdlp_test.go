package ytdlp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fake is a manager that runs no program: PATH holds what paths names, and each
// program says what versions gives for its file name.
func fake(t *testing.T, paths []string, versions map[string]string) *Manager {
	m := New(filepath.Join(t.TempDir(), "tools"))
	m.GOOS, m.GOARCH = "windows", "amd64"
	m.LookPath = func(name string) (string, error) {
		if slices.Contains(paths, name) {
			return filepath.Join("path", name), nil
		}
		return "", os.ErrNotExist
	}
	m.Output = func(_ context.Context, path string, _ ...string) (string, error) {
		name := strings.TrimSuffix(filepath.Base(path), ".exe")
		if v, ok := versions[name]; ok {
			return v, nil
		}
		return "", errors.New("cannot run")
	}
	return m
}

func place(t *testing.T, dir, name string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("program"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRuntimeDetection(t *testing.T) {
	tests := []struct {
		label    string
		paths    []string
		versions map[string]string
		managed  bool
		want     string // the runtime found, "" for none
	}{
		{"none", nil, nil, false, ""},
		{"deno first", []string{"deno", "node"}, map[string]string{"deno": "deno 2.9.10 (stable)\nv8 14", "node": "v24.1.0"}, false, "deno 2.9.10"},
		{"old deno", []string{"deno", "node"}, map[string]string{"deno": "deno 2.2.9", "node": "v22.0.0"}, false, "node 22.0.0"},
		{"old node", []string{"node"}, map[string]string{"node": "v20.11.1"}, false, ""},
		{"quickjs", []string{"qjs"}, map[string]string{"qjs": "QuickJS version 2025-04-26\nusage: qjs"}, false, "qjs 2025-04-26"},
		{"managed", []string{"node"}, map[string]string{"node": "v18.0.0", "deno": "deno 2.9.10"}, true, "deno 2.9.10"},
		{"system before managed", []string{"node"}, map[string]string{"node": "v22.5.0", "deno": "deno 2.9.10"}, true, "node 22.5.0"},
	}
	for _, tc := range tests {
		m := fake(t, tc.paths, tc.versions)
		if tc.managed {
			place(t, m.Dir, "deno.exe")
		}
		status := m.Status(context.Background())
		got := strings.TrimSpace(status.Runtime.Name + " " + status.Runtime.Version)
		if got != tc.want || status.Runtime.Installed != (tc.want != "") {
			t.Errorf("%s: runtime = %q, want %q", tc.label, got, tc.want)
		}
	}
}

func TestYtDlpDetection(t *testing.T) {
	m := fake(t, []string{"yt-dlp"}, map[string]string{"yt-dlp": "2026.01.01\n"})
	if s := m.Status(context.Background()); !s.YtDlp.Installed || s.YtDlp.Managed || s.YtDlp.Version != "2026.01.01" || s.Managed || s.Ready {
		t.Errorf("system copy: %+v", s)
	}
	m = fake(t, []string{"yt-dlp"}, map[string]string{"yt-dlp": "2026.12.12"})
	place(t, m.Dir, "yt-dlp.exe")
	if s := m.Status(context.Background()); !s.YtDlp.Managed || !s.Managed {
		t.Errorf("Serverus's own copy comes first: %+v", s)
	}
}

func TestFindSum(t *testing.T) {
	sum := strings.Repeat("ab", 32)
	gnu := strings.Repeat("00", 32) + "  yt-dlp\n" + sum + "  yt-dlp.exe\n"
	// As Deno publishes it: PowerShell's Get-FileHash, with CRLF line endings.
	listing := "\r\nAlgorithm : SHA256\r\nHash      : " + strings.ToUpper(sum) +
		"\r\nPath      : D:\\a\\deno\\target\\release\\deno-x86_64-pc-windows-msvc.zip\r\n\r\n"
	for label, tc := range map[string][2]string{"gnu": {gnu, "yt-dlp.exe"}, "get-filehash": {listing, "deno-x86_64-pc-windows-msvc.zip"}} {
		if got, ok := findSum([]byte(tc[0]), tc[1]); !ok || got != sum {
			t.Errorf("%s: %q, %v", label, got, ok)
		}
		if _, ok := findSum([]byte(tc[0]), "other.exe"); ok {
			t.Errorf("%s: found a file that is not listed", label)
		}
	}
}

func TestVideoURL(t *testing.T) {
	const want = "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
	for _, raw := range []string{"https://youtu.be/dQw4w9WgXcQ?t=3", "http://youtube.com/watch?v=dQw4w9WgXcQ&list=PL1",
		"https://m.youtube.com/shorts/dQw4w9WgXcQ", "https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ",
		"https://music.youtube.com/watch?v=dQw4w9WgXcQ", "https://www.youtube.com/live/dQw4w9WgXcQ"} {
		if got, ok := VideoURL(raw); !ok || got != want {
			t.Errorf("VideoURL(%q) = %q, %v", raw, got, ok)
		}
	}
	for _, raw := range []string{"", "dQw4w9WgXcQ", "--exec=calc", "file:///c:/x", "ftp://youtu.be/dQw4w9WgXcQ",
		"https://youtube.com.evil.example/watch?v=dQw4w9WgXcQ", "https://evil.example/?u=https://youtu.be/dQw4w9WgXcQ",
		"https://user@youtu.be/dQw4w9WgXcQ", "https://youtu.be:8080/dQw4w9WgXcQ", "https://youtu.be/short",
		"https://www.youtube.com/playlist?list=PL123", "https://www.youtube.com/watch?v=dQw4w9WgXcQ%20--exec"} {
		if got, ok := VideoURL(raw); ok {
			t.Errorf("VideoURL(%q) = %q, want it refused", raw, got)
		}
	}
}

func TestParseProgress(t *testing.T) {
	for line, want := range map[string][2]int64{
		"serverus-progress 512 2048 NA":      {512, 2048},
		"serverus-progress 100 NA 4000.75":   {100, 4000},
		"serverus-progress 100 NA NA":        {100, 0},
		"serverus-progress NA 2048 NA":       {0, 2048},
		"  serverus-progress 2048 2048 2048": {2048, 2048},
	} {
		if done, total, ok := parseProgress(line); !ok || done != want[0] || total != want[1] {
			t.Errorf("parseProgress(%q) = %d, %d, %v", line, done, total, ok)
		}
	}
	for _, line := range []string{"[download]  45.3% of 10MiB", "serverus-progress 1 2", ""} {
		if _, _, ok := parseProgress(line); ok {
			t.Errorf("parseProgress(%q) was read", line)
		}
	}
	var got []string
	w := &lines{line: func(s string) { got = append(got, s) }}
	for _, chunk := range []string{"one\r\ntw", "o\rthree", "\n"} {
		w.Write([]byte(chunk))
	}
	if !slices.Equal(got, []string{"one", "two", "three"}) {
		t.Errorf("lines = %q", got)
	}
}

func TestDownload(t *testing.T) {
	m := fake(t, []string{"yt-dlp", "qjs"}, map[string]string{"yt-dlp": "2026.12.12", "qjs": "QuickJS-ng version 0.12.0"})
	dir := t.TempDir()
	var ran []string
	outcome := func(line func(string)) error {
		line("serverus-progress 50 100 NA")
		return os.WriteFile(filepath.Join(dir, "video.mp4"), []byte("video"), 0o644)
	}
	m.Stream = func(_ context.Context, path string, args []string, line func(string)) error {
		ran = append([]string{path}, args...)
		return outcome(line)
	}
	var done, total int64
	progress := func(d, n int64) { done, total = d, n }
	file, err := m.Download(context.Background(), "https://youtu.be/dQw4w9WgXcQ?x=--exec", dir, progress)
	if err != nil || file != filepath.Join(dir, "video.mp4") || done != 50 || total != 100 {
		t.Fatalf("Download = %q, %v, progress %d/%d", file, err, done, total)
	}
	line := strings.Join(ran, " ")
	for _, want := range []string{"--ignore-config", "--no-plugin-dirs", "--no-remote-components", "--no-playlist",
		"--newline", "--progress", "--no-js-runtimes --js-runtimes quickjs:" + filepath.Join("path", "qjs"), "-f " + format} {
		if !strings.Contains(line, want) {
			t.Errorf("command line lacks %q: %s", want, line)
		}
	}
	// The link is the last argument, rebuilt from its ID, after "--".
	if n := len(ran); ran[n-2] != "--" || ran[n-1] != "https://www.youtube.com/watch?v=dQw4w9WgXcQ" {
		t.Errorf("link arguments = %q", ran[len(ran)-2:])
	}

	os.Remove(file)
	outcome = func(line func(string)) error {
		line("ERROR: [youtube] dQw4w9WgXcQ: Video unavailable")
		return errors.New("exit status 1")
	}
	if _, err := m.Download(context.Background(), "https://youtu.be/dQw4w9WgXcQ", dir, progress); err == nil ||
		!strings.HasPrefix(err.Error(), "ERROR: [youtube]") {
		t.Errorf("a failure: %v", err)
	}
	outcome = func(func(string)) error { return nil }
	if _, err := m.Download(context.Background(), "https://youtu.be/dQw4w9WgXcQ", dir, progress); !errors.Is(err, ErrNoVideo) {
		t.Errorf("no file: %v", err)
	}
	ran = nil
	if _, err := m.Download(context.Background(), "https://example.org/v.mp4", dir, progress); !errors.Is(err, ErrURL) || ran != nil {
		t.Errorf("another host: %v, ran %q", err, ran)
	}
	m.LookPath = func(string) (string, error) { return "", os.ErrNotExist }
	if _, err := m.Download(context.Background(), "https://youtu.be/dQw4w9WgXcQ", dir, progress); !errors.Is(err, ErrMissing) {
		t.Errorf("no tools: %v", err)
	}
}
