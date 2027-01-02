package ytdlp

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func sumOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func denoZip() []byte {
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for _, name := range []string{"deno.exe", "evil.exe"} {
		w, _ := zw.Create(name)
		w.Write([]byte("the " + name))
	}
	zw.Close()
	return out.Bytes()
}

const denoName = "deno-x86_64-pc-windows-msvc.zip"

// releases serves both projects' releases; files and digests override by name.
func releases(t *testing.T, files, digests map[string]string) *httptest.Server {
	exe, archive := []byte("the new yt-dlp"), denoZip()
	served := map[string]string{
		"yt-dlp.exe": string(exe), "SHA2-256SUMS": sumOf(exe) + "  yt-dlp.exe\n",
		denoName: string(archive),
		denoName + ".sha256sum": "Algorithm : SHA256\r\nHash      : " + strings.ToUpper(sumOf(archive)) +
			"\r\nPath      : D:\\a\\" + denoName + "\r\n",
	}
	for name, body := range files {
		served[name] = body
	}
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if name, ok := strings.CutPrefix(r.URL.Path, "/files/"); ok {
			w.Write([]byte(served[name]))
			return
		}
		names := []string{"yt-dlp.exe", "SHA2-256SUMS"}
		if strings.Contains(r.URL.Path, "deno") {
			names = []string{denoName, denoName + ".sha256sum"}
		}
		var assets []asset
		for _, name := range names {
			assets = append(assets, asset{Name: name, URL: server.URL + "/files/" + name, Digest: digests[name]})
		}
		json.NewEncoder(w).Encode(release{Tag: "2026.12.12", Assets: assets})
	}))
	t.Cleanup(server.Close)
	return server
}

func installer(t *testing.T, server *httptest.Server) *Manager {
	m := fake(t, nil, map[string]string{"yt-dlp": "2026.12.12", "deno": "deno 2.9.10"})
	m.API = server.URL
	m.Client = releaseClient(func(u *url.URL) bool { return "http://"+u.Host == server.URL })
	return m
}

// install runs an install to its end, and returns its error.
func install(t *testing.T, m *Manager, update bool) error {
	t.Helper()
	done := make(chan error, 1)
	if err := m.Install(context.Background(), update, func(err error) { done <- err }); err != nil {
		return err
	}
	select {
	case err := <-done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("the install did not end")
		return nil
	}
}

func left(t *testing.T, m *Manager) []string {
	entries, err := os.ReadDir(m.Dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestInstallVerifiesAndRemoves(t *testing.T) {
	m := installer(t, releases(t, nil, nil))
	if err := install(t, m, false); err != nil {
		t.Fatal(err)
	}
	// Only the two programs: nothing else of the archive, and no temporary file.
	if got := left(t, m); strings.Join(got, ",") != "deno.exe,yt-dlp.exe" {
		t.Fatalf("tools = %v", got)
	}
	if s := m.Status(context.Background()); !s.Ready || !s.YtDlp.Managed || !s.Runtime.Managed || s.Job.State != JobDone {
		t.Errorf("status = %+v", s)
	}

	use, err := m.Use(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Remove(); !errors.Is(err, ErrBusy) {
		t.Errorf("remove while in use: %v", err)
	}
	if err := install(t, m, true); !errors.Is(err, ErrBusy) {
		t.Errorf("update while in use: %v", err)
	}
	use()
	if err := install(t, m, true); err != nil { // already the latest
		t.Errorf("update: %v", err)
	}

	other := place(t, m.Dir, "notes.txt")
	if err := m.Remove(); err != nil {
		t.Fatal(err)
	}
	if got := left(t, m); len(got) != 1 || got[0] != filepath.Base(other) {
		t.Errorf("Remove deletes only its own files: %v", got)
	}
	if err := install(t, m, true); !errors.Is(err, ErrNotManaged) {
		t.Errorf("update without a copy: %v", err)
	}
}

func TestInstallRejectsWrongFiles(t *testing.T) {
	bad := "sha256:" + strings.Repeat("0", 64)
	for label, server := range map[string]*httptest.Server{
		"another file":     releases(t, map[string]string{"yt-dlp.exe": "tampered"}, nil),
		"no sum listed":    releases(t, map[string]string{"SHA2-256SUMS": sumOf(nil) + "  other.exe\n"}, nil),
		"digest disagrees": releases(t, nil, map[string]string{"yt-dlp.exe": bad}),
		"tampered deno":    releases(t, map[string]string{denoName: "tampered"}, nil),
	} {
		m := installer(t, server)
		err := install(t, m, false)
		if !errors.Is(err, ErrChecksum) || m.Job().Code != "tools_checksum" {
			t.Errorf("%s: %v, job %+v", label, err, m.Job())
		}
		for _, name := range left(t, m) {
			// yt-dlp was verified before Deno failed; nothing unverified stays.
			if label != "tampered deno" || name != "yt-dlp.exe" {
				t.Errorf("%s: %s was left behind", label, name)
			}
		}
	}
}

func TestInstallOnlyFromTrustedHosts(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://github.com/yt-dlp/yt-dlp/releases/download/1/yt-dlp.exe": true,
		"https://release-assets.githubusercontent.com/x":                  true,
		"https://api.github.com/repos/x":                                  true,
		"http://github.com/x":                                             false,
		"https://github.com.evil.example/x":                               false,
		"https://evilgithubusercontent.com/x":                             false,
	} {
		u, _ := url.Parse(raw)
		if trusted(u) != want {
			t.Errorf("trusted(%q) = %v", raw, !want)
		}
	}
	elsewhere := releases(t, nil, nil)
	redirecting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, elsewhere.URL+r.URL.Path, http.StatusFound)
	}))
	defer redirecting.Close()
	m := installer(t, redirecting)
	if err := install(t, m, false); err == nil || m.Job().Code != "tools_download" {
		t.Errorf("a redirect elsewhere: %v, job %+v", err, m.Job())
	}
	m.GOOS = "linux"
	if err := install(t, m, false); !errors.Is(err, ErrUnsupported) {
		t.Errorf("another system: %v", err)
	}
}
