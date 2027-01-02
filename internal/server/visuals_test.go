package server

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/scanner"
)

type visualsFixture struct {
	admin, bare     http.Handler
	store           *db.DB
	songs, custom   string
	folderID, sngID string
	cfg             *config.Config
}

// setupVisuals is a node with a folder song, a .sng and an empty Custom folder.
func setupVisuals(t *testing.T) visualsFixture {
	t.Helper()
	root := t.TempDir()
	f := visualsFixture{songs: filepath.Join(root, "Songs"), custom: filepath.Join(root, "Custom")}
	write(t, filepath.Join(f.songs, "Fire", "song.ini"), "[song]\nname=Fire\nartist=Band\n")
	write(t, filepath.Join(f.songs, "Fire", "notes.chart"), "notes")
	write(t, filepath.Join(f.songs, "Packed.sng"), sngData)
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	if _, err := scanner.ScanAndSync(context.Background(), store, "clone-hero", f.songs); err != nil {
		t.Fatal(err)
	}
	f.cfg = &config.Config{Mode: config.ModeServer, CustomDir: f.custom,
		Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": f.songs}}}
	f.store, f.bare = store, New(f.cfg, store)
	f.admin = asAdmin(t, store, f.bare)
	ids := songIDs(t, store)
	f.folderID, f.sngID = ids["Fire"], ids["Packed.sng"]
	return f
}

// sendFile posts a multipart upload, with fields as name and value pairs.
func sendFile(h http.Handler, url, filename, content string, fields ...string) *httptest.ResponseRecorder {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for i := 0; i < len(fields); i += 2 {
		form.WriteField(fields[i], fields[i+1])
	}
	part, _ := form.CreateFormFile("file", filename)
	part.Write([]byte(content))
	form.Close()
	req := httptest.NewRequest("POST", url, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set(uploadHeader, "1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func sendJSON(h http.Handler, method, url, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) (v T) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("%d %s: %v", rec.Code, rec.Body, err)
	}
	return v
}

type visualList struct {
	Folder     string
	Categories map[string][]struct {
		ID, Name, Kind, URL string
		Size                int64
	}
}

func TestVisuals(t *testing.T) {
	f := setupVisuals(t)
	if got := decodeBody[visualList](t, request(f.admin, "GET", "/api/visuals")); got.Folder != "missing" || len(got.Categories) != 3 {
		t.Fatalf("%+v", got)
	}
	// The folder and its subfolder are made by the first import.
	wantStatus(t, sendFile(f.admin, "/api/visuals/video_backgrounds", "City Night.mp4", "0123456789"), http.StatusCreated)
	wantStatus(t, sendFile(f.admin, "/api/visuals/video_backgrounds", "bad.exe", "x"), http.StatusBadRequest)
	wantStatus(t, sendFile(f.admin, "/api/visuals/image_backgrounds", "clip.mp4", "x"), http.StatusBadRequest)
	wantStatus(t, sendFile(f.admin, "/api/visuals/nonsense", "a.png", "x"), http.StatusNotFound)

	got := decodeBody[visualList](t, request(f.admin, "GET", "/api/visuals"))
	videos := got.Categories["video_backgrounds"]
	if got.Folder != "ok" || len(videos) != 1 || videos[0].Size != 10 || videos[0].Kind != "video" {
		t.Fatalf("%+v", got)
	}

	req := httptest.NewRequest("GET", videos[0].URL, nil)
	req.Header.Set("Range", "bytes=2-5")
	rec := httptest.NewRecorder()
	f.admin.ServeHTTP(rec, req)
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "2345" ||
		rec.Header().Get("Content-Range") != "bytes 2-5/10" || rec.Header().Get("Content-Type") != "video/mp4" {
		t.Errorf("range: %d %q %v", rec.Code, rec.Body, rec.Header())
	}

	write(t, filepath.Join(f.custom, "secret.png"), "secret")
	for url, status := range map[string]int{
		"/api/visuals/file/image_backgrounds/..%2Fsecret.png":       http.StatusBadRequest,
		"/api/visuals/file/image_backgrounds/%2E%2E%5Csecret.png":   http.StatusBadRequest,
		"/api/visuals/file/image_backgrounds/..%2F..%2Fconfig.json": http.StatusBadRequest,
		"/api/visuals/file/video_backgrounds/gone.mp4":              http.StatusNotFound,
		"/api/visuals/file/nonsense/a.png":                          http.StatusNotFound,
	} {
		wantError(t, f.admin, "GET", url, status)
	}
	wantError(t, f.admin, "DELETE", "/api/visuals/image_backgrounds/..%2Fsecret.png", http.StatusBadRequest)

	// Anyone signed in may look; only an admin changes.
	_, user := newSession(t, f.store, "viewer", db.RoleUser, time.Hour)
	wantStatus(t, send(f.bare, "GET", "/api/visuals", user, ""), http.StatusOK)
	wantStatus(t, send(f.bare, "GET", "/api/visuals", "", ""), http.StatusUnauthorized)
	wantStatus(t, send(f.bare, "DELETE", "/api/visuals/video_backgrounds/City%20Night.mp4", user, ""), http.StatusForbidden)
	wantStatus(t, send(f.bare, "POST", "/api/visuals/video_backgrounds", user, ""), http.StatusForbidden)
	wantStatus(t, send(f.bare, "GET", "/api/node/custom-folder", user, ""), http.StatusForbidden)
	// An upload without the header could have been posted by another site.
	wantStatus(t, sendJSON(f.admin, "POST", "/api/visuals/video_backgrounds", "{}"), http.StatusForbidden)

	wantStatus(t, request(f.admin, "DELETE", "/api/visuals/video_backgrounds/City%20Night.mp4"), http.StatusOK)
	if _, err := os.Stat(filepath.Join(f.custom, "Video Backgrounds", "City Night.mp4")); !os.IsNotExist(err) {
		t.Error("not deleted", err)
	}
}

type videoReply struct {
	Video *struct {
		Name    string
		Size    int64
		StartMS int `json:"start_ms"`
	}
}

func TestSongVideo(t *testing.T) {
	f := setupVisuals(t)
	url := "/api/songs/" + f.folderID + "/video"
	ini := filepath.Join(f.songs, "Fire", "song.ini")
	hash := func() string {
		songs, err := f.store.ListSongsByGame(context.Background(), "clone-hero")
		if err != nil {
			t.Fatal(err)
		}
		return songs[0].FileHash
	}
	before := hash()

	got := decodeBody[videoReply](t, sendFile(f.admin, url, "clip.mp4", "movie", "video_start_time", "-250"))
	if got.Video == nil || got.Video.Name != "video.mp4" || got.Video.StartMS != -250 {
		t.Fatalf("%+v", got.Video)
	}
	if hash() == before {
		t.Error("the song was not re-indexed")
	}
	got = decodeBody[videoReply](t, sendFile(f.admin, url, "other.WEBM", "webm"))
	if got.Video == nil || got.Video.Name != "video.webm" || got.Video.StartMS != -250 {
		t.Fatalf("replaced: %+v", got.Video)
	}
	if _, err := os.Stat(filepath.Join(f.songs, "Fire", "video.mp4")); !os.IsNotExist(err) {
		t.Error("the old video stayed")
	}

	got = decodeBody[videoReply](t, sendJSON(f.admin, "PATCH", url+"-offset", `{"video_start_time": 4000}`))
	if got.Video == nil || got.Video.StartMS != 4000 {
		t.Fatalf("%+v", got.Video)
	}
	manifest := decodeBody[struct {
		Songs []struct {
			Title string
			Video *struct {
				StartMS int `json:"start_ms"`
			}
		}
	}](t, request(f.admin, "GET", "/api/games/clone-hero/manifest"))
	for _, song := range manifest.Songs {
		if (song.Title == "Fire") != (song.Video != nil) {
			t.Errorf("video of %q: %+v", song.Title, song.Video)
		}
	}

	wantStatus(t, sendJSON(f.admin, "PATCH", url+"-offset", `{}`), http.StatusBadRequest)
	wantStatus(t, sendFile(f.admin, url, "clip.mkv", "x"), http.StatusBadRequest)
	wantStatus(t, sendFile(f.admin, url, "clip.mp4", "x", "video_start_time", "soon"), http.StatusBadRequest)
	wantStatus(t, sendFile(f.admin, "/api/songs/"+f.sngID+"/video", "clip.mp4", "x"), http.StatusConflict)
	wantStatus(t, sendFile(f.admin, "/api/songs/999/video", "clip.mp4", "x"), http.StatusNotFound)
	if data, _ := os.ReadFile(filepath.Join(f.songs, "Packed.sng")); string(data) != sngData {
		t.Error("the .sng changed")
	}

	got = decodeBody[videoReply](t, request(f.admin, "DELETE", url))
	if got.Video != nil {
		t.Errorf("%+v", got.Video)
	}
	if data, _ := os.ReadFile(ini); strings.Contains(string(data), "video_start_time") {
		t.Errorf("the offset stayed: %q", data)
	}
	if left, _ := filepath.Glob(filepath.Join(f.songs, ".serverus-*")); len(left) != 0 {
		t.Errorf("temporary files left: %v", left)
	}

	f.cfg.SetLive(config.Live{SyncMode: config.SyncReadOnly, CustomDir: f.custom})
	wantStatus(t, sendFile(f.admin, url, "clip.mp4", "x"), http.StatusForbidden)
	wantStatus(t, request(f.admin, "DELETE", url), http.StatusForbidden)
	wantStatus(t, sendJSON(f.admin, "POST", "/api/visuals/merge-zip/preview", `{"path":"x"}`), http.StatusForbidden)
}
