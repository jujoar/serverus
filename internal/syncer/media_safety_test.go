package syncer_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/mediasync"
	"serverus/internal/mesh"
	"serverus/internal/visuals"
)

func lone(t *testing.T) *node {
	t.Helper()
	b := newNode(t, "node-b", config.SyncReadWrite, mesh.NewNetworkKey())
	b.cfg.VisualImages, b.cfg.VisualVideos, b.cfg.SongVideos = true, true, true
	return b
}

func visual(category visuals.Category, id, content string) mediasync.Visual {
	return mediasync.Visual{Category: category, ID: id, SHA256: shaOf(content), Size: int64(len(content))}
}

func TestMediaFromABadPeer(t *testing.T) {
	b := lone(t)
	b.addSong("Owned")
	put(t, b.root, "Packed.sng", "sng bytes")
	b.scan()
	m := mockPeer(t, b, mediasync.Feature)
	m.inventory.Visuals = []mediasync.Visual{
		visual(visuals.Highways, "../escape.png", "x"),
		visual(visuals.Highways, `..\escape.png`, "x"),
		visual(visuals.Highways, "run.exe", "x"),
		visual(visuals.Highways, "..|highway.webm", "x"),
		visual("../..", "escape.png", "x"),
		{Category: visuals.Highways, ID: "unchecked.png", Size: 1},
		visual(visuals.Highways, "tampered.png", "the announced bytes"),
		visual(visuals.Highways, "longer.png", "short"),
	}
	video := func(path, name string) mediasync.SongVideo {
		return mediasync.SongVideo{GameID: game, Path: path, Filename: name, SHA256: shaOf("v"), Size: 1}
	}
	m.inventory.SongVideos = []mediasync.SongVideo{
		video("Owned", "../video.mp4"), video("Owned", "notes.chart"), video("Owned", "video.exe"),
		video("Nobody has it", "video.mp4"), video("Packed.sng", "video.mp4"), video("../..", "video.mp4"),
	}
	var asked []string
	m.file = func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Query().Get("id")+r.URL.Query().Get("rel_path"))
		body := "not the announced byte" // same length or longer: never right
		if r.URL.Query().Get("id") == "longer.png" {
			body = "short and then some"
		}
		w.Write([]byte(body))
	}
	before := tree(t, b.root)
	err := b.sy.SyncNow(ctx)
	if err == nil || !strings.Contains(err.Error(), "SHA-256 mismatch") || !strings.Contains(err.Error(), "unsafe or invalid") {
		t.Errorf("err = %v", err)
	}
	if !slices.Equal(asked, []string{"tampered.png", "longer.png"}) {
		t.Errorf("asked for %v", asked)
	}
	if got := tree(t, b.cfg.CustomDir); len(got) != 0 {
		t.Errorf("written: %v", got)
	}
	// Nothing new, not even a temporary file or a folder for an unknown song.
	if got := tree(t, b.root); len(got) != len(before) || b.has("Nobody has it") {
		t.Errorf("songs: %v", keys(got))
	}
}

func TestCanceledTransferLeavesNothing(t *testing.T) {
	b := lone(t)
	b.addSong("Song")
	b.scan()
	m := mockPeer(t, b, mediasync.Feature)
	content := strings.Repeat("v", 1<<20)
	m.inventory.Visuals = []mediasync.Visual{visual(visuals.VideoBackgrounds, "big.mp4", content),
		visual(visuals.Highways, "Neon|highway.webm", content)}
	m.inventory.SongVideos = []mediasync.SongVideo{{GameID: game, Path: "Song", Filename: "video.mp4",
		SHA256: shaOf(content), Size: int64(len(content))}}
	started := make(chan struct{}, 3)
	m.file = func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(content[:len(content)/2]))
		w.(http.Flusher).Flush()
		started <- struct{}{}
		<-r.Context().Done()
	}
	canceled, cancel := context.WithCancel(ctx)
	go func() {
		<-started
		time.Sleep(50 * time.Millisecond) // let the first half reach the disk
		cancel()
	}()
	if err := b.sy.SyncNow(canceled); err == nil {
		t.Error("a canceled sync succeeded")
	}
	if got := tree(t, b.cfg.CustomDir); len(got) != 0 {
		t.Errorf("left behind: %v", keys(got))
	}
	if got := keys(tree(t, b.root)); !slices.Equal(got, []string{"Song/notes.chart", "Song/song.ini"}) {
		t.Errorf("left behind: %v", got)
	}
}
