package yarg

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const id = "1a2b3c4d-0000-4000-8000-000000000001"

var hashA, hashB = strings.Repeat("A1", 20), strings.Repeat("0F", 20)

func TestPlaylistRoundTrip(t *testing.T) {
	want := Playlist{Name: "Rock & <Roll>", Author: "Serverus", ID: id, SongHashes: []string{hashA, hashB, hashA}}
	data, err := Encode(want)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{`"Name": "Rock & <Roll>"`, `"Author": "Serverus"`, `"Id": "` + id + `"`, `"SongHashes": [`} {
		if !strings.Contains(string(data), part) {
			t.Errorf("no %s in %s", part, data)
		}
	}
	got, err := Parse(data)
	if err != nil || got.Name != want.Name || got.Author != want.Author || !Same(got, want) {
		t.Fatalf("%+v %v", got, err)
	}
	if empty, err := Encode(Playlist{Name: "x", ID: id}); err != nil || !strings.Contains(string(empty), `"SongHashes": []`) {
		t.Errorf("%s %v", empty, err)
	}
}

func TestParse(t *testing.T) {
	// A BOM, more fields, lower case, the older object form and a bad entry.
	data := "\ufeff" + `{"Name":"Old","Id":"` + strings.ToUpper(id) + `","Count":2,"Ephemeral":false,"SongHashes":[
		"` + strings.ToLower(hashA) + `", {"HashBytes":"Dw8PDw8PDw8PDw8PDw8PDw8PDw8="}, "short", 7]}`
	got, err := Parse([]byte(data))
	if err != nil || got.ID != id || !slices.Equal(got.SongHashes, []string{hashA, hashB}) {
		t.Fatalf("%+v %v", got, err)
	}
	for _, other := range []string{"", "[]", "{}", `{"Name":"x"}`, `{"SongHashes":[]}`, `{"Name":"x","SongHashes":null}`, "nonsense"} {
		if _, err := Parse([]byte(other)); err != ErrPlaylist {
			t.Errorf("%q: %v", other, err)
		}
	}
}

func TestFileName(t *testing.T) {
	for name, want := range map[string]string{
		"My Set!":                    "My_Set_.1a2b3c4d.json",
		"..\\..//evil":               "_______evil.1a2b3c4d.json",
		"Canción 🎸":                  "Canci_n___.1a2b3c4d.json",
		"abcdefghijklmnopqrstuvwxyz": "abcdefghijklmnopqrst.1a2b3c4d.json",
		"CON":                        "_CON.1a2b3c4d.json",
		"favorites":                  "favorites.1a2b3c4d.json",
	} {
		if got := FileName(name, id); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
}

func TestDetectAndChoose(t *testing.T) {
	base := t.TempDir()
	if got := PlaylistsDir(base, "", ""); got != "" || len(Detect(base)) != 0 {
		t.Fatalf("found %q in nothing", got)
	}
	settings := filepath.Join(base, "nightly", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settings), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, []byte(`{"SongFolders":["D:\\Songs"],"Other":1}`), 0o444); err != nil {
		t.Fatal(err)
	}
	nightly := filepath.Join(base, "nightly", "playlists")
	// A chosen channel that is not there gives way to the one that is.
	for _, channel := range []string{"", "nightly", "release"} {
		if got := PlaylistsDir(base, "", channel); got != nightly {
			t.Errorf("%q: %q", channel, got)
		}
	}
	if err := os.Mkdir(filepath.Join(base, "release"), 0o755); err != nil {
		t.Fatal(err)
	}
	release := filepath.Join(base, "release", "playlists")
	if PlaylistsDir(base, "", "") != release || PlaylistsDir(base, "", "nightly") != nightly ||
		PlaylistsDir(base, "X:\\mine", "nightly") != "X:\\mine" {
		t.Error("the wrong folder was chosen")
	}
	found := Detect(base)
	if len(found) != 2 || found[0].Channel != "release" || len(found[0].SongFolders) != 0 ||
		!slices.Equal(found[1].SongFolders, []string{"D:\\Songs"}) {
		t.Errorf("%+v", found)
	}
}

func TestCheckDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Playlists")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		dir:                             "",
		"playlists":                     "yarg_path_relative",
		`\\host\share\playlists`:        "yarg_path_network",
		filepath.Dir(dir):               "yarg_path_name",
		filepath.Join(dir, "playlists"): "yarg_path_missing",
	} {
		if got := CheckDir(path); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
}
