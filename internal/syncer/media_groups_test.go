package syncer_test

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"serverus/internal/config"
	"serverus/internal/mesh"
)

func visualsOfA(t *testing.T, a *node) {
	t.Helper()
	for rel, content := range map[string]string{
		"Highways/h.png": "highway", "Image Backgrounds/b.jpg": "background", "Video Backgrounds/v.mp4": "video",
		"Video Highways/Neon/highway.webm": "animated", "Video Highways/Neon/config.ini": "settings",
		"Highways/unplayed.mp4": "ignored by the game", "Colors/c.ini": "not synced",
	} {
		put(t, a.cfg.CustomDir, rel, content)
	}
}

func TestVisualGroups(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	visualsOfA(t, a)
	b.sync()
	b.nothingCopied() // everything is off by default

	b.cfg.VisualImages = true
	b.sync()
	if got := keys(tree(t, b.cfg.CustomDir)); !slices.Equal(got, []string{"Highways/h.png", "Image Backgrounds/b.jpg"}) {
		t.Fatalf("images only: %v", got)
	}
	b.cfg.VisualVideos = true
	b.sync()
	want := []string{"Highways/h.png", "Image Backgrounds/b.jpg", "Video Backgrounds/v.mp4", "Video Highways/Neon/highway.webm"}
	if got := keys(tree(t, b.cfg.CustomDir)); !slices.Equal(got, want) {
		t.Fatalf("with videos: %v", got)
	}
	b.sync()
	b.nothingCopied()

	// Deleted here, they are not copied back, also under a new name.
	for _, rel := range want[:2] {
		if err := os.Remove(filepath.Join(b.cfg.CustomDir, filepath.FromSlash(rel))); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Rename(filepath.Join(a.cfg.CustomDir, "Highways", "h.png"), filepath.Join(a.cfg.CustomDir, "Highways", "renamed.png")); err != nil {
		t.Fatal(err)
	}
	b.sync()
	b.nothingCopied()
	// A's own copies are not replaced or brought back either way.
	put(t, b.cfg.CustomDir, "Video Backgrounds/v.mp4", "changed on B")
	a.cfg.VisualVideos = true
	a.sync()
	a.nothingCopied()
}

func TestSongZipLeavesVideosOut(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	a.addSong("Song")
	put(t, a.root, "Song/video.mp4", "a big video")
	a.scan()

	resp := signedGet(t, b, a.url+"/api/mesh/songs/download?"+url.Values{"game_id": {game}, "rel_path": {"Song"}}.Encode())
	zr, err := zip.NewReader(bytes.NewReader(resp), int64(len(resp)))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
	}
	if !slices.Equal(names, []string{"notes.chart", "song.ini"}) {
		t.Errorf("zip = %v", names)
	}
}

func TestMediaNeedsTheNetworkKey(t *testing.T) {
	a, _ := pair(t, config.SyncReadWrite)
	stranger := newNode(t, "node-x", config.SyncReadWrite, mesh.NewNetworkKey())
	for _, path := range []string{"/api/mesh/media?images=1", "/api/mesh/media/file?category=highways&id=h.png"} {
		for _, status := range []int{get(t, a.url+path), signedStatus(t, stranger, a.url+path)} {
			if status != http.StatusUnauthorized {
				t.Errorf("%s = %d", path, status)
			}
		}
	}
}
