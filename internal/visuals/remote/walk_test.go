package remote

import (
	"context"
	"io"
	"slices"
	"strings"
	"testing"
)

// tree is a folder in memory; a name ending in "/" is a folder.
type tree struct {
	dirs   map[string][]string
	local  bool
	listed []string
}

func (f *tree) Root() Node  { return Node{ID: "", Dir: true} }
func (f *tree) Local() bool { return f.local }

func (f *tree) List(_ context.Context, dir Node) ([]Node, error) {
	f.listed = append(f.listed, dir.ID)
	var nodes []Node
	for _, name := range f.dirs[dir.ID] {
		clean, isDir := strings.CutSuffix(name, "/")
		nodes = append(nodes, Node{ID: dir.ID + "/" + clean, Name: clean, Dir: isDir})
	}
	return nodes, nil
}

func (f *tree) Open(context.Context, Node) (io.ReadCloser, int64, error) { return nil, 0, ErrGone }

// library knows "Fire" as wanted and "Water" as having its video.
func library(name string) Verdict {
	switch name {
	case "Fire", "29 Fingers":
		return Wanted
	case "Water":
		return Have
	}
	return Unknown
}

func names(found Found) (out []string) {
	for _, v := range found.Videos {
		out = append(out, v.Name+"="+v.File.Name)
	}
	slices.Sort(out)
	return out
}

func pack(local bool) *tree {
	f := &tree{local: local, dirs: map[string][]string{
		"":              {"Main Setlist/", "DLC/"},
		"/Main Setlist": {"Alpha/", "Beta/", "Fire/", "Gamma/", "Water/", "Zulu/"},
		"/DLC":          {"29 Fingers.webm", "Other.webm", "notes.txt"},
	}}
	for _, song := range []string{"Alpha", "Beta", "Fire", "Gamma", "Water", "Zulu"} {
		f.dirs["/Main Setlist/"+song] = []string{"video.webm", "video.mp4", "song.ini"}
	}
	return f
}

func TestFindVideos(t *testing.T) {
	f := pack(false)
	found, err := FindVideos(context.Background(), f, library)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"29 Fingers=29 Fingers.webm", "Fire=video.mp4"}
	if !slices.Equal(names(found), want) || found.Present != 1 {
		t.Errorf("videos = %v, present %d", names(found), found.Present)
	}
	if ini := found.Videos[slices.IndexFunc(found.Videos, func(v Video) bool { return v.Name == "Fire" })].Ini; ini == nil {
		t.Error("the song.ini beside the video is missing")
	}
	// Two folders show that the level holds songs; the rest are left alone, and
	// a song with its video is never listed.
	for _, id := range []string{"/Main Setlist/Gamma", "/Main Setlist/Zulu", "/Main Setlist/Water"} {
		if slices.Contains(f.listed, id) {
			t.Errorf("%s was listed", id)
		}
	}
	local := pack(true)
	if found, err := FindVideos(context.Background(), local, library); err != nil || !slices.Equal(names(found), want) {
		t.Errorf("a local tree = %v %v", names(found), err)
	}
}

func TestFindZips(t *testing.T) {
	f := &tree{dirs: map[string][]string{"": {"Base.zip", "DLC.ZIP", "readme.txt", "More/"}}}
	found, err := FindVideos(context.Background(), f, library)
	if err != nil || len(found.Zips) != 2 || len(found.Videos) != 0 || len(f.listed) != 1 {
		t.Errorf("zips = %+v, listed %v, %v", found.Zips, f.listed, err)
	}
}
