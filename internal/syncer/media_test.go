package syncer_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"serverus/internal/config"
)

// put writes a file below dir, a slash path.
func put(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// tree lists the files below dir with their contents.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	found := map[string]string{}
	err := fs.WalkDir(os.DirFS(dir), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		content, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
		found[p] = string(content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func keys(m map[string]string) []string {
	var list []string
	for k := range m {
		list = append(list, k)
	}
	slices.Sort(list)
	return list
}

func (n *node) has(rel string) bool {
	_, err := os.Stat(filepath.Join(n.root, filepath.FromSlash(rel)))
	return !errors.Is(err, fs.ErrNotExist)
}

func (n *node) nothingCopied() {
	n.t.Helper()
	if p := n.sy.Progress(); p.Total != 0 || p.MediaTotal != 0 {
		n.t.Errorf("copied again: %d songs, %d media", p.Total, p.MediaTotal)
	}
}

func TestSongVideoDoesNotResyncTheSong(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	a.addSong("Song")
	a.scan()
	b.sync()

	put(t, a.root, "Song/video.mp4", "a big video")
	a.scan()
	b.sync()
	b.nothingCopied()
	if b.has("Song/video.mp4") {
		t.Fatal("the video was copied unasked")
	}
	if err := os.Remove(filepath.Join(a.root, "Song", "video.mp4")); err != nil {
		t.Fatal(err)
	}
	a.scan()
	b.sync()
	b.nothingCopied()
	// Nor does a video this node has alone send the song back and forth.
	put(t, b.root, "Song/video.webm", "my own video")
	b.scan()
	a.sync()
	a.nothingCopied()
}

func TestChartUpdateKeepsTheLocalVideo(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	a.addSong("Song")
	a.scan()
	b.sync()
	put(t, b.root, "Song/video.webm", "my own video")
	put(t, a.root, "Song/video.mp4", "the video of A")
	put(t, a.root, "Song/song.ini", "[song]\nname = Song\nartist = Band\nvideo_start_time = 1500\n")
	a.scan()
	b.sync()

	got := tree(t, filepath.Join(b.root, "Song"))
	if got["video.webm"] != "my own video" || got["video.mp4"] != "" || !strings.Contains(got["song.ini"], "video_start_time = 1500") {
		t.Fatalf("folder = %v", got)
	}
	b.scan()
	b.sync()
	b.nothingCopied()
	a.sync()
	a.nothingCopied()
}

func TestSongVideoSync(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	a.addSong("Song")
	put(t, a.root, "Packed.sng", "sng bytes")
	a.scan()
	b.sync()
	put(t, a.root, "Song/video.mp4", "a big video")
	a.scan()
	b.cfg.SongVideos = true
	before := tree(t, b.root)
	b.sync()

	after := tree(t, b.root)
	if after["Song/video.mp4"] != "a big video" || len(after) != len(before)+1 {
		t.Fatalf("files = %v", keys(after))
	}
	if p := b.sy.Progress(); p.Total != 0 || p.MediaDone != 1 || p.MediaTotal != 1 || p.MediaBytes != int64(len("a big video")) {
		t.Errorf("progress = %+v", p)
	}
	b.scan()
	b.sync()
	b.nothingCopied()

	// Deleted here, it stays deleted, under another name too.
	if err := os.Remove(filepath.Join(b.root, "Song", "video.mp4")); err != nil {
		t.Fatal(err)
	}
	b.sync()
	b.nothingCopied()
	if err := os.Rename(filepath.Join(a.root, "Song", "video.mp4"), filepath.Join(a.root, "Song", "video.webm")); err != nil {
		t.Fatal(err)
	}
	b.sync()
	b.nothingCopied()
	// A different video is a new one.
	put(t, a.root, "Song/video.webm", "another video")
	b.sync()
	if !b.has("Song/video.webm") {
		t.Fatal("the new video was not copied")
	}
	// What is here is never replaced.
	put(t, a.root, "Song/video.webm", "yet another video")
	b.sync()
	b.nothingCopied()
	if got := tree(t, b.root)["Song/video.webm"]; got != "another video" {
		t.Errorf("replaced with %q", got)
	}
}
