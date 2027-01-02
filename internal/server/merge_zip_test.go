package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func waitMerge(t *testing.T, h http.Handler) mergeJob {
	t.Helper()
	for range 500 {
		job := decodeBody[mergeJob](t, request(h, "GET", "/api/visuals/merge-zip/status"))
		if job.State != mergeRunning {
			return job
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the merge did not finish")
	return mergeJob{}
}

func TestMergeZip(t *testing.T) {
	f := setupVisuals(t)
	archive := chartZip("Fire/video.mp4", "movie", "Fire/song.ini", "[song]\nvideo_start_time=120\n", "Unowned/video.mp4", "x")
	local := filepath.Join(t.TempDir(), "pack.zip")
	write(t, local, string(archive))
	body, _ := json.Marshal(map[string]string{"path": local})

	// A path on this computer.
	preview := decodeBody[mergePreview](t, sendJSON(f.admin, "POST", "/api/visuals/merge-zip/preview", string(body)))
	if preview.Matched != 1 || preview.Unmatched != 1 || preview.WithVideo != 0 || preview.Bytes != 5 || preview.Token == "" {
		t.Fatalf("%+v", preview)
	}
	wantStatus(t, sendJSON(f.admin, "POST", "/api/visuals/merge-zip/apply", `{"token":"nope"}`), http.StatusConflict)
	rec := sendJSON(f.admin, "POST", "/api/visuals/merge-zip/apply", `{"token":"`+preview.Token+`"}`)
	wantStatus(t, rec, http.StatusAccepted)
	job := waitMerge(t, f.admin)
	if job.State != mergeDone || job.Result == nil || job.Result.Added != 1 || job.Done != 1 {
		t.Fatalf("%+v %+v", job, job.Result)
	}
	data, err := os.ReadFile(filepath.Join(f.songs, "Fire", "video.mp4"))
	if err != nil || string(data) != "movie" {
		t.Fatal(string(data), err)
	}
	if _, err := os.Stat(filepath.Join(f.songs, "Unowned")); !os.IsNotExist(err) {
		t.Error("a folder was made for an unowned song")
	}
	if _, err := os.Stat(local); err != nil {
		t.Error("the local archive was removed", err)
	}

	// An upload is removed once dropped.
	preview = decodeBody[mergePreview](t, sendFile(f.admin, "/api/visuals/merge-zip/preview", "pack.zip", string(archive)))
	if preview.Matched != 1 || preview.WithVideo != 1 || preview.Bytes != 0 || preview.BytesAll != 5 {
		t.Fatalf("%+v", preview)
	}
	uploads := func() []string {
		found, _ := filepath.Glob(filepath.Join(f.songs, ".serverus-merge-*"))
		return found
	}
	if len(uploads()) != 1 {
		t.Fatal(uploads())
	}
	wantStatus(t, request(f.admin, "DELETE", "/api/visuals/merge-zip"), http.StatusOK)
	if len(uploads()) != 0 {
		t.Error(uploads())
	}

	for body, status := range map[string]int{
		`{"path":"relative.zip"}`:         http.StatusBadRequest,
		`{"path":"//server/share/a.zip"}`: http.StatusBadRequest,
	} {
		wantStatus(t, sendJSON(f.admin, "POST", "/api/visuals/merge-zip/preview", body), status)
	}
	wantStatus(t, sendFile(f.admin, "/api/visuals/merge-zip/preview", "broken.zip", "no zip"), http.StatusUnprocessableEntity)
	slip := chartZip("../video.mp4", "x")
	wantStatus(t, sendFile(f.admin, "/api/visuals/merge-zip/preview", "slip.zip", string(slip)), http.StatusUnprocessableEntity)
	if len(uploads()) != 0 {
		t.Error("refused uploads stayed", uploads())
	}
}
