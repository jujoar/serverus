package syncer_test

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/mesh"
	"serverus/internal/scanner"
	"serverus/internal/syncer"
)

// legacySong has a mock of a v1.6 node offer a song as it would: hashed and
// zipped with all its files, its video among them.
func legacySong(t *testing.T, m *mock, name, video string, modified time.Time) {
	t.Helper()
	dir := t.TempDir()
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	var size int64
	for file, content := range map[string]string{
		"song.ini": "[song]\nname = " + name + "\nartist = Band\n", "notes.chart": "notes of " + name, "video.mp4": video,
	} {
		put(t, dir, name+"/"+file, content)
		size += int64(len(content))
		w, err := zw.CreateHeader(&zip.FileHeader{Name: file, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(content))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	full, err := scanner.FullHash(os.DirFS(dir), name)
	if err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.zips[name] = archive.Bytes()
	m.state.Songs = []syncer.Song{{GameID: game, Path: name, Hash: full, Size: size, IsFolder: true,
		Title: name, ModifiedAt: modified}}
}

func TestLegacyPeerBundlesVideos(t *testing.T) {
	then := time.Now().Add(-time.Hour).UTC()
	for _, test := range []struct {
		name   string
		videos bool
	}{{"videos off", false}, {"videos on", true}} {
		t.Run(test.name, func(t *testing.T) {
			b := newNode(t, "node-b", config.SyncReadWrite, mesh.NewNetworkKey())
			b.cfg.SongVideos, b.cfg.VisualImages = test.videos, true
			m := mockPeer(t, b) // no features, no inventory
			legacySong(t, m, "Song", "the video", then)
			b.sync()
			b.want("Song")
			if b.has("Song/video.mp4") != test.videos {
				t.Errorf("video there = %v", !test.videos)
			}
			for range 2 {
				b.scan()
				b.sync()
			}
			if m.hits["/api/mesh/songs/download"] != 1 || m.hits["/api/mesh/media"] != 0 {
				t.Errorf("requests = %v", m.hits)
			}

			// The older node gets a new video, which to it is a changed song.
			legacySong(t, m, "Song", "a newer video", then.Add(time.Minute))
			b.sync()
			b.sync()
			if m.hits["/api/mesh/songs/download"] != 2 {
				t.Errorf("downloaded %d times", m.hits["/api/mesh/songs/download"])
			}
			want := ""
			if test.videos {
				want = "the video" // what is here is never replaced
			}
			if got := tree(t, b.root)["Song/video.mp4"]; got != want {
				t.Errorf("video = %q, want %q", got, want)
			}
		})
	}
}

// A song this node already had, hashed without its video while the older peer
// hashes it with, is left alone by both.
func TestLegacyPeerWithTheSameSongIsQuiet(t *testing.T) {
	b := newNode(t, "node-b", config.SyncReadWrite, mesh.NewNetworkKey())
	b.addSong("Song")
	put(t, b.root, "Song/video.mp4", "the video")
	b.scan()
	songs, err := b.store.ListSongsByGame(ctx, game)
	if err != nil {
		t.Fatal(err)
	}
	m := mockPeer(t, b)
	legacySong(t, m, "Song", "the video", songs[0].ModifiedAt)
	b.sync()
	b.sync()
	b.nothingCopied()
	if m.hits["/api/mesh/songs/download"] != 0 {
		t.Errorf("requests = %v", m.hits)
	}
	if _, err := os.Stat(filepath.Join(b.root, "Song", "video.mp4")); err != nil {
		t.Error(err)
	}
}
