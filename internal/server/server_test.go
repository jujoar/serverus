package server

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/scanner"
)

const sngData = "SNGPKG\x00\xff opaque"

var folderFiles = map[string]string{"song.ini": "name=Folder", "notes.chart": "123", "art/bg.png": "png"}

func write(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// setup scans a library with one .sng and one folder song.
func setup(t *testing.T) (h http.Handler, store *db.DB, root string, ids map[string]string) {
	t.Helper()
	root = t.TempDir()
	write(t, filepath.Join(root, "Café.sng"), sngData)
	for name, content := range folderFiles {
		write(t, filepath.Join(root, "pack", "Folder", name), content)
	}
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	if _, err := scanner.ScanAndSync(context.Background(), store, "clone-hero", root); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{
		SongsDirs: map[string]string{"clone-hero": root},
	}}
	return asAdmin(t, store, New(cfg, store)), store, root, songIDs(t, store)
}

func songIDs(t *testing.T, store *db.DB) map[string]string {
	t.Helper()
	songs, err := store.ListSongsByGame(context.Background(), "clone-hero")
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, s := range songs {
		ids[s.FilePath] = strconv.FormatInt(s.ID, 10)
	}
	return ids
}

func request(h http.Handler, method, url string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, url, nil))
	return rec
}

func downloadURL(id string) string { return "/api/games/clone-hero/songs/" + id + "/download" }

func wantError(t *testing.T, h http.Handler, method, url string, status int) {
	t.Helper()
	rec := request(h, method, url)
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] == "" || rec.Code != status {
		t.Errorf("%s %s: got %d %q, want %d JSON error", method, url, rec.Code, rec.Body, status)
	}
}

func TestStatusAndManifest(t *testing.T) {
	h, _, root, _ := setup(t)

	for url, want := range map[string]string{
		"/api/health":        `{"status":"ok"}`,
		"/api/config/status": `{"configured":true,"games":["clone-hero"],"has_admin":true,"is_local":false,"mode":"server"}`,
	} {
		rec := request(h, "GET", url)
		if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != want {
			t.Errorf("%s: got %d %s", url, rec.Code, rec.Body)
		}
	}

	rec := request(h, "GET", "/api/games/clone-hero/manifest")
	var m struct {
		GameID string         `json:"game_id"`
		Songs  []manifestSong `json:"songs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil || rec.Code != 200 {
		t.Fatalf("manifest: %d %v", rec.Code, err)
	}
	if m.GameID != "clone-hero" || len(m.Songs) != 2 || m.Songs[0].FileHash == "" {
		t.Errorf("manifest: %+v", m)
	}
	if strings.Contains(rec.Body.String(), filepath.Base(root)) {
		t.Error("manifest leaks the songs directory")
	}
}

func TestErrors(t *testing.T) {
	h, store, _, ids := setup(t)

	wantError(t, h, "GET", "/nope", 404)
	wantError(t, h, "POST", "/api/health", 405)
	wantError(t, h, "POST", "/api/config/status", 405)
	wantError(t, h, "DELETE", "/api/games/clone-hero/manifest", 405)
	wantError(t, h, "POST", downloadURL(ids["Café.sng"]), 405)
	wantError(t, h, "GET", "/api/games/beat-saber/manifest", 404)
	wantError(t, h, "GET", "/api/games/beat-saber/songs/1/download", 404)
	wantError(t, h, "GET", downloadURL("999"), 404)
	wantError(t, h, "GET", downloadURL("..%2F..%2Fsecret"), 400)

	store.Close()
	wantError(t, h, "GET", "/api/games/clone-hero/manifest", 500)
}

func TestDownload(t *testing.T) {
	h, _, root, ids := setup(t)

	rec := request(h, "GET", downloadURL(ids["Café.sng"]))
	if rec.Code != 200 || rec.Body.String() != sngData {
		t.Errorf("sng: got %d %q", rec.Code, rec.Body)
	}

	rec = request(h, "GET", downloadURL(ids["pack/Folder"]))
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil || rec.Code != 200 {
		t.Fatalf("zip: %d %v", rec.Code, err)
	}
	got := map[string]string{}
	for _, f := range zr.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		got[f.Name] = string(b)
	}
	if !maps.Equal(got, folderFiles) {
		t.Errorf("zip contents = %v", got)
	}

	if err := os.Remove(filepath.Join(root, "Café.sng")); err != nil {
		t.Fatal(err)
	}
	wantError(t, h, "GET", downloadURL(ids["Café.sng"]), 404)
}

func TestDownloadRejectsUnsafePaths(t *testing.T) {
	h, store, root, _ := setup(t)
	outside := t.TempDir()
	write(t, filepath.Join(outside, "secret.sng"), "secret")

	link := filepath.Join(root, "link")
	if runtime.GOOS == "windows" { // junctions need no special privileges
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, outside).CombinedOutput(); err != nil {
			t.Fatalf("mklink: %v %s", err, out)
		}
	} else if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}

	bad := []string{
		"../secret.sng", "pack/../../secret.sng", `..\secret.sng`, ".", "/etc/passwd",
		filepath.ToSlash(filepath.Join(outside, "secret.sng")), "link/secret.sng",
	}
	for _, p := range bad {
		err := store.UpsertSong(context.Background(), db.Song{GameID: "clone-hero", FileType: "sng", FilePath: p})
		if err != nil {
			t.Fatal(err)
		}
		wantError(t, h, "GET", downloadURL(songIDs(t, store)[p]), 400)
	}
}
