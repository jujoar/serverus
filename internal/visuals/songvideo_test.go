package visuals

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartMSRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "song.ini")
	const original = "; kept\r\n[song]\r\nname = Fire\r\nartist=Band\r\nunknown_key =  as it was \r\n\r\n"
	write(t, path, original)

	for _, ms := range []int{1500, -750, 2000} {
		if changed, err := SetStartMS(dir, ms); err != nil || !changed {
			t.Fatalf("%d: %v %v", ms, changed, err)
		}
		if got := StartMS(dir); got != ms {
			t.Errorf("got %d, want %d", got, ms)
		}
	}
	const with = "; kept\r\n[song]\r\nname = Fire\r\nartist=Band\r\nunknown_key =  as it was \r\nvideo_start_time = 2000\r\n\r\n"
	if got := read(t, path); got != with {
		t.Errorf("got %q", got)
	}
	// 0 is the default: the line goes, and the file is as it was.
	if changed, err := SetStartMS(dir, 0); err != nil || !changed {
		t.Fatal(changed, err)
	}
	if got := read(t, path); got != original {
		t.Errorf("got %q, want the original", got)
	}
	if changed, err := SetStartMS(dir, 0); err != nil || changed {
		t.Errorf("nothing to change: %v %v", changed, err)
	}
	if _, err := SetStartMS(t.TempDir(), 5); err == nil {
		t.Error("a folder without song.ini was accepted")
	}
}

func TestSongVideos(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "song.ini"), "[song]\nvideo_start_time = -40\n")
	if _, found, err := FindSongVideo(dir); found || err != nil {
		t.Fatal(found, err)
	}
	write(t, filepath.Join(dir, "Video.AVI"), "old")
	write(t, filepath.Join(dir, "video.mp4"), "older")
	write(t, filepath.Join(dir, "videos.mp4"), "no")
	write(t, filepath.Join(dir, "video.mov"), "no")
	video, found, err := FindSongVideo(dir)
	if err != nil || !found || video != (SongVideo{Name: "video.mp4", Size: 5, StartMS: -40}) {
		t.Fatalf("%+v %v %v", video, found, err)
	}

	tmp := filepath.Join(t.TempDir(), "up")
	write(t, tmp, "new")
	if err := InstallSongVideo(tmp, dir, "video.webm", os.Remove); err != nil {
		t.Fatal(err)
	}
	left, _ := videos(dir)
	if len(left) != 1 || left[0].Name() != "video.webm" {
		t.Errorf("one video should remain: %v", left)
	}
	if _, err := os.Stat(filepath.Join(dir, "videos.mp4")); err != nil {
		t.Error("another file was removed")
	}
	if _, err := SongVideoName("clip.mkv"); err == nil {
		t.Error("mkv is not a song video")
	}
	if name, err := SongVideoName("My Clip.MP4"); err != nil || name != "video.mp4" {
		t.Error(name, err)
	}
}
