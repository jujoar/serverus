package server

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/scanner"
	"serverus/internal/setlists"
	"serverus/internal/sng/sngtest"
	"serverus/internal/yarg"
)

const importURL = gameURL + "setlist-import"

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func sha1Hex(s string) string {
	sum := sha1.Sum([]byte(s))
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

// withYarg makes the release channel there, and returns its playlists folder.
func (s setlistTest) withYarg(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(s.yargBase, "release", "playlists")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func (s setlistTest) get(t *testing.T, id string) setlistView {
	t.Helper()
	return decode[setlistView](t, send(s.h, "GET", listsURL+"/"+id, s.admin, ""), 200)
}

func playlist(t *testing.T, path string) yarg.Playlist {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	p, err := yarg.Parse(data)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return p
}

func playlistData(t *testing.T, name, id string, hashes ...string) string {
	t.Helper()
	data, err := yarg.Encode(yarg.Playlist{Name: name, Author: "You", ID: id, SongHashes: hashes})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestDownchartKeepsSongsInSetlists(t *testing.T) {
	s := listSetup(t)
	playlists := s.withYarg(t)
	chart := expertChart()
	write(t, filepath.Join(s.root, "Expert", "song.ini"), "name=Expert")
	write(t, filepath.Join(s.root, "Expert", "notes.chart"), chart)
	write(t, filepath.Join(s.root, "Packed.sng"), string(sngtest.Build([]string{"name", "Packed"},
		sngtest.File{Name: "notes.chart", Data: []byte(chart + " \n")}, sngtest.File{Name: "song.opus", Data: []byte("a")})))
	if _, err := scanner.ScanAndSync(context.Background(), s.store, "clone-hero", s.root); err != nil {
		t.Fatal(err)
	}
	s.ids = songIDs(t, s.store)
	made := s.create(t, "Practice")
	s.add(t, made.ID, "Expert")
	s.add(t, made.ID, "Packed.sng")
	before := s.add(t, made.ID, "Loose")
	if before.Items[0].MD5 != md5Hex(chart) || before.Items[0].SHA1 != sha1Hex(chart) ||
		before.Items[1].MD5 != md5Hex(chart+" \n") || before.YargFile == nil || before.YargFile.State != setlists.StateSynced {
		t.Fatalf("%+v", before)
	}
	file := filepath.Join(playlists, yarg.FileName("Practice", made.ID))
	if got := playlist(t, file); got.ID != made.ID || got.Author != "Serverus" ||
		!slices.Equal(got.SongHashes, []string{sha1Hex(chart), sha1Hex(chart + " \n"), sha1Hex(looseChart)}) {
		t.Fatalf("%+v", got)
	}
	old, err := os.ReadFile(filepath.Join(s.dir, "Practice.setlist"))
	if err != nil {
		t.Fatal(err)
	}

	for _, song := range []string{"Expert", "Packed.sng"} {
		wantStatus(t, send(s.h, "POST", "/api/games/clone-hero/songs/"+s.ids[song]+"/downchart", s.admin, ""), 200)
	}
	data, err := os.ReadFile(filepath.Join(s.root, "Expert", "notes.chart"))
	if err != nil || string(data) == chart {
		t.Fatalf("not rewritten: %v", err)
	}
	// SQLite holds the new hashes, without anyone having opened the setlist.
	stored, err := s.store.GetSetlist(context.Background(), made.ID)
	if err != nil || stored.Items[0].MD5 != md5Hex(string(data)) || stored.Items[0].SHA1 != sha1Hex(string(data)) ||
		stored.Items[1].MD5 == before.Items[1].MD5 || stored.Items[1].SHA1 == before.Items[1].SHA1 ||
		stored.Items[2].MD5 != before.Items[2].MD5 || stored.UpdatedAt <= before.UpdatedAt || stored.UpdatedBy != "node-a" {
		t.Fatalf("%+v %v", stored, err)
	}
	// So do both games' files.
	entries := s.file(t, "Practice.setlist")
	hashes := playlist(t, file).SongHashes
	for i, item := range stored.Items {
		if entries[i].MD5 != item.MD5 || hashes[i] != item.SHA1 {
			t.Errorf("song %d: file %s, playlist %s, want %+v", i, entries[i].MD5, hashes[i], item)
		}
	}
	view := s.get(t, made.ID)
	for i, row := range view.Items {
		if row.Song == nil {
			t.Errorf("song %d is not on this PC: %+v", i, row)
		}
	}
	if view.File.State != setlists.StateSynced || view.YargFile.State != setlists.StateSynced {
		t.Errorf("%+v %+v", view.File, view.YargFile)
	}

	// A file of before the rewrite, imported, is brought up to date.
	write(t, filepath.Join(s.dir, "Practice.setlist"), string(old))
	url := listsURL + "/" + made.ID + "/file"
	view = decode[setlistView](t, send(s.h, "POST", url, s.admin, `{"action":"import"}`), 200)
	for i, row := range view.Items {
		if row.MD5 != stored.Items[i].MD5 || row.SHA1 != stored.Items[i].SHA1 || row.Song == nil {
			t.Errorf("imported song %d: %+v", i, row)
		}
	}
}

func TestYargImportAndFavorites(t *testing.T) {
	s := listSetup(t)
	playlists := s.withYarg(t)
	loose, elsewhere := sha1Hex(looseChart), sha1Hex("elsewhere")
	const id, favoritesID = "11111111-2222-4333-8444-555555555555", "99999999-2222-4333-8444-555555555555"
	favorites := playlistData(t, "Favorites", favoritesID, loose)
	write(t, filepath.Join(playlists, "favorites.json"), favorites)
	write(t, filepath.Join(playlists, "Road.json"), playlistData(t, "Road", id, loose, elsewhere))
	write(t, filepath.Join(playlists, "junk.json"), "{}")
	// YARG leaves this one out, having the ID of its favorites.
	write(t, filepath.Join(playlists, "Favorites.99999999.json"), favorites)
	*s.yargRunning = true

	type reply struct {
		listReply
		YargRunning bool `json:"yarg_running"`
		Yarg        *struct {
			Folder     string
			Importable int
			Favorites  int
		}
	}
	list := decode[reply](t, send(s.h, "GET", listsURL, s.admin, ""), 200)
	if !list.YargRunning || list.Yarg == nil || list.Yarg.Folder != "ok" || list.Yarg.Importable != 1 || list.Yarg.Favorites != 1 {
		t.Fatalf("%+v %+v", list, list.Yarg)
	}
	if guest := decode[reply](t, send(s.h, "GET", listsURL, s.user, ""), 200); guest.Yarg.Importable+guest.Yarg.Favorites != 0 {
		t.Errorf("a user was offered an import: %+v", guest.Yarg)
	}
	wantStatus(t, send(s.h, "POST", importURL, s.admin, `{"source":"other"}`), 400)
	done := decode[setlists.Imported](t, send(s.h, "POST", importURL, s.admin, `{"source":"yarg","favorites":true}`), 200)
	if done.Imported != 2 || !slices.Equal(done.Skipped, []string{"junk.json"}) {
		t.Fatalf("%+v", done)
	}

	list = decode[reply](t, send(s.h, "GET", listsURL, s.admin, ""), 200)
	if len(list.Setlists) != 2 || list.Yarg.Importable != 0 || list.Yarg.Favorites != 0 ||
		list.Setlists[0].ID != id || list.Setlists[0].Name != "Road" || list.Setlists[1].Name != "YARG Favorites" {
		t.Fatalf("%+v %+v", list, list.Yarg)
	}
	road := s.get(t, id)
	if first := road.Items[0]; first.SHA1 != loose || first.MD5 != md5Hex(looseChart) || first.Title != "Loose" || first.Song == nil {
		t.Errorf("%+v", first)
	}
	if other := road.Items[1]; other.SHA1 != elsewhere || other.MD5 != "" || other.Song != nil {
		t.Errorf("%+v", other)
	}
	// Clone Hero's file leaves out the song it has no name for.
	if got := s.file(t, "Road.setlist"); len(got) != 1 || got[0].MD5 != md5Hex(looseChart) {
		t.Errorf("%v", got)
	}
	// The imported file now has the name YARG would give it, and was backed up.
	canonical := filepath.Join(playlists, yarg.FileName("Road", id))
	if got := playlist(t, canonical); !slices.Equal(got.SongHashes, []string{loose, elsewhere}) {
		t.Errorf("%+v", got)
	}
	if _, err := os.Stat(filepath.Join(playlists, "Road.json")); !os.IsNotExist(err) {
		t.Errorf("two files of one playlist: %v", err)
	}
	if backups, _ := filepath.Glob(filepath.Join(playlists, ".serverus-backup", "Road.json.*.bak")); len(backups) != 1 {
		t.Errorf("backups %v", backups)
	}
	copied := list.Setlists[1].ID
	own := filepath.Join(playlists, yarg.FileName("YARG Favorites", copied))
	if got := playlist(t, own); !slices.Equal(got.SongHashes, []string{loose}) || got.ID == favoritesID {
		t.Errorf("%+v", got)
	}

	// Again, nothing is new.
	done = decode[setlists.Imported](t, send(s.h, "POST", importURL, s.admin, `{"source":"yarg","favorites":true}`), 200)
	if done.Imported != 0 {
		t.Errorf("imported twice: %+v", done)
	}

	// Even a record that says favorites.json is a setlist's file does not get it
	// written or removed, with YARG running or not.
	for _, running := range []bool{true, false} {
		*s.yargRunning = running
		sum, err := os.ReadFile(filepath.Join(playlists, "favorites.json"))
		if err != nil {
			t.Fatal(err)
		}
		stored, _ := s.store.GetSetlist(context.Background(), copied)
		digest := sha256Hex(string(sum))
		if err := s.store.SetSetlistFile(context.Background(), db.SetlistFile{SetlistID: copied, Target: setlists.YARG,
			Dir: playlists, Name: "favorites.json", Digest: digest, Revision: stored.Revision()}); err != nil {
			t.Fatal(err)
		}
		s.add(t, copied, "Both")
		if got, _ := os.ReadFile(filepath.Join(playlists, "favorites.json")); string(got) != favorites {
			t.Fatalf("running=%v: favorites.json changed: %s", running, got)
		}
		wantStatus(t, send(s.h, "PUT", listsURL+"/"+copied+"/items", s.admin,
			itemsBody(s.get(t, copied).UpdatedAt, item(md5Hex(looseChart), 100))), 200)
	}
	wantStatus(t, send(s.h, "DELETE", listsURL+"/"+copied, s.admin, ""), 200)
	if got, _ := os.ReadFile(filepath.Join(playlists, "favorites.json")); string(got) != favorites {
		t.Fatalf("favorites.json changed: %s", got)
	}
}

func TestPlaylistChangedInYarg(t *testing.T) {
	s := listSetup(t)
	playlists := s.withYarg(t)
	made := s.create(t, "Rock")
	s.add(t, made.ID, "Loose")
	view := s.add(t, made.ID, "Both")
	file := filepath.Join(playlists, yarg.FileName("Rock", made.ID))
	url := listsURL + "/" + made.ID
	both := sha1Hex("both as midi") // notes.mid before notes.chart
	if got := playlist(t, file); !slices.Equal(got.SongHashes, []string{sha1Hex(looseChart), both}) {
		t.Fatalf("%+v", got)
	}

	// Saved again by YARG, unchanged, it is still in step.
	write(t, file, "\ufeff"+`{"Ephemeral":false,"Name":"Rock","Author":"You","Id":"`+made.ID+
		`","SongHashes":["`+sha1Hex(looseChart)+`","`+both+`"],"Count":2}`)
	if got := s.get(t, made.ID).YargFile.State; got != setlists.StateSynced {
		t.Fatalf("state %q", got)
	}

	// Renamed and cut down in YARG, which moves the file: no second one is made.
	renamed := filepath.Join(playlists, yarg.FileName("Rock II", made.ID))
	write(t, renamed, playlistData(t, "Rock II", made.ID, both))
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if got := s.get(t, made.ID); got.YargFile.State != setlists.StateChanged || got.File.State != setlists.StateSynced {
		t.Fatalf("%+v %+v", got.YargFile, got.File)
	}
	if files, _ := filepath.Glob(filepath.Join(playlists, "*.json")); !slices.Equal(files, []string{renamed}) {
		t.Fatalf("%v", files)
	}
	view = decode[setlistView](t, send(s.h, "POST", url+"/file", s.admin, `{"action":"import","target":"yarg"}`), 200)
	if len(view.Items) != 1 || view.Items[0].SHA1 != both || view.Items[0].MD5 != md5Hex("both as midi") ||
		view.Name != "Rock" || view.YargFile.State != setlists.StateSynced {
		t.Fatalf("%+v", view)
	}
	if got := playlist(t, file); got.Name != "Rock" {
		t.Errorf("%+v", got)
	}

	// Overwritten, YARG's change is undone and kept among the backups.
	write(t, file, playlistData(t, "Rock", made.ID))
	view = decode[setlistView](t, send(s.h, "POST", url+"/file", s.admin, `{"action":"overwrite","target":"yarg"}`), 200)
	if got := playlist(t, file); len(got.SongHashes) != 1 || view.YargFile.State != setlists.StateSynced {
		t.Errorf("%+v", got)
	}
	write(t, file, "{broken")
	if got := s.get(t, made.ID).YargFile.State; got != setlists.StateUnreadable {
		t.Errorf("state %q", got)
	}
	wantCode(t, send(s.h, "POST", url+"/file", s.admin, `{"action":"overwrite","target":"yarg"}`), 409, "setlist_bad_playlist")
	wantStatus(t, send(s.h, "DELETE", url, s.admin, ""), 200)
	if got, err := os.ReadFile(file); err != nil || string(got) != "{broken" {
		t.Errorf("a file that is no playlist was removed: %s %v", got, err)
	}
}

func TestYargSettings(t *testing.T) {
	s := listSetup(t)
	const url = "/api/node/yarg"
	got := decode[yargSettingsView](t, send(s.h, "GET", url, s.admin, ""), 200)
	if got.ActivePath != "" || got.Status != setlists.FolderMissing || len(got.Installs) != 0 {
		t.Fatalf("%+v", got)
	}
	wantStatus(t, send(s.h, "GET", url, s.user, ""), 403)
	wantStatus(t, send(s.h, "PATCH", url, s.user, `{"path":""}`), 403)

	release := s.withYarg(t)
	nightly := filepath.Join(s.yargBase, "nightly", "playlists")
	write(t, filepath.Join(s.yargBase, "nightly", "settings.json"), `{"SongFolders":["X:\\Songs"]}`)
	s.create(t, "Rock")
	got = decode[yargSettingsView](t, send(s.h, "GET", url, s.admin, ""), 200)
	if got.ActivePath != release || len(got.Installs) != 2 {
		t.Fatalf("%+v", got)
	}
	got = decode[yargSettingsView](t, send(s.h, "PATCH", url, s.admin, `{"channel":"nightly"}`), 200)
	if got.ActivePath != nightly || got.Channel != "nightly" {
		t.Fatalf("%+v", got)
	}
	// Made and filled, as the channel is there.
	if files, _ := filepath.Glob(filepath.Join(nightly, "Rock.*.json")); len(files) != 1 {
		t.Errorf("nightly: %v", files)
	}
	wantStatus(t, send(s.h, "PATCH", url, s.admin, `{"channel":"beta"}`), 400)
	wantStatus(t, send(s.h, "PATCH", url, s.admin, `{}`), 400)

	other := filepath.Join(t.TempDir(), "playlists")
	if err := os.Mkdir(other, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, code := range map[string]string{
		"playlists":                       "yarg_path_relative",
		`\\host\share\playlists`:          "yarg_path_network",
		s.root:                            "yarg_path_name",
		filepath.Join(other, "playlists"): "yarg_path_missing",
	} {
		wantCode(t, send(s.h, "PATCH", url, s.admin, `{"path":`+strconv.Quote(path)+`}`), 400, code)
	}
	got = decode[yargSettingsView](t, send(s.h, "PATCH", url, s.admin, `{"path":`+strconv.Quote(other)+`}`), 200)
	if got.ActivePath != other || got.Path != other || got.Channel != "nightly" {
		t.Errorf("%+v", got)
	}
	if files, _ := filepath.Glob(filepath.Join(other, "Rock.*.json")); len(files) != 1 {
		t.Errorf("override: %v", files)
	}
	saved, err := config.Load(filepath.Join(s.configDir, "config.json"))
	if err != nil || saved.YargPlaylistsDir != other || saved.YargChannel != "nightly" {
		t.Errorf("saved %+v, %v", saved, err)
	}
}
