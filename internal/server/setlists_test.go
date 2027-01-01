package server

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/scanner"
	"serverus/internal/setlists"
	"serverus/internal/yarg"
)

const (
	listsURL  = gameURL + "setlists"
	folderURL = "/api/node/setlists-folder"
)

type setlistTest struct {
	scoreTest
	cfg         *config.Config
	dir         string // the setlists folder
	running     *bool
	yargBase    string // has no channel until a test makes one
	yargRunning *bool
}

// listSetup is a library of two songs and a setlists folder of its own.
func listSetup(t *testing.T) setlistTest {
	t.Helper()
	s := setlistTest{dir: filepath.Join(t.TempDir(), setlists.FolderName), running: new(bool),
		yargBase: t.TempDir(), yargRunning: new(bool)}
	base, yargRunning := s.yargBase, s.yargRunning
	s.root, s.configDir = t.TempDir(), t.TempDir()
	write(t, filepath.Join(s.root, "Loose", "song.ini"), "name=<color=#f00>Loose</color>\nartist=Band")
	write(t, filepath.Join(s.root, "Loose", "notes.chart"), looseChart)
	// Both notes files: a setlist names the song by notes.mid.
	write(t, filepath.Join(s.root, "Both", "song.ini"), "name=Both")
	write(t, filepath.Join(s.root, "Both", "notes.chart"), "both as chart")
	write(t, filepath.Join(s.root, "Both", "notes.mid"), "both as midi")

	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	s.store = store
	if _, err := scanner.ScanAndSync(context.Background(), store, "clone-hero", s.root); err != nil {
		t.Fatal(err)
	}
	s.cfg = &config.Config{Mode: config.ModeNode, NodeName: "PC", NodeID: "node-a",
		Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": s.root}}}
	configPath := filepath.Join(s.configDir, "config.json")
	if err := config.Save(configPath, *s.cfg); err != nil {
		t.Fatal(err)
	}
	manager := setlists.NewManager(store, nil, func() string { return s.cfg.Live().SetlistsDir },
		func() string { return s.dir }, func() bool { return s.cfg.Live().SyncMode == config.SyncReadOnly })
	manager.SetYARG(func() string {
		live := s.cfg.Live()
		return yarg.PlaylistsDir(base, live.YargPlaylistsDir, live.YargChannel)
	})
	s.h = New(s.cfg, store, WithConfigPath(configPath), WithSetlists(manager), func(srv *server) {
		srv.yargBase = func() string { return base }
		srv.yargRunning = func() bool { return *yargRunning }
		srv.gameRunning = func() bool { return *s.running }
	})
	_, s.admin = newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	_, s.user = newSession(t, store, "guest", db.RoleUser, time.Hour)
	s.ids = songIDs(t, store)
	return s
}

type listReply struct {
	Setlists    []setlistSummary `json:"setlists"`
	Folder      string           `json:"folder"`
	GameRunning bool             `json:"game_running"`
	Writable    bool             `json:"writable"`
	Importable  int              `json:"importable"`
}

func (s setlistTest) list(t *testing.T, token string) listReply {
	t.Helper()
	return decode[listReply](t, send(s.h, "GET", listsURL, token, ""), 200)
}

func (s setlistTest) create(t *testing.T, name string) setlistView {
	t.Helper()
	return decode[setlistView](t, send(s.h, "POST", listsURL, s.admin, `{"name":`+strconv.Quote(name)+`}`), 201)
}

func (s setlistTest) add(t *testing.T, id, path string) setlistView {
	t.Helper()
	return decode[setlistView](t, send(s.h, "POST", listsURL+"/"+id+"/songs", s.admin, `{"song_id":`+s.ids[path]+`}`), 200)
}

func (s setlistTest) file(t *testing.T, name string) []setlists.Entry {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(s.dir, name))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := setlists.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func itemsBody(version string, items ...string) string {
	return `{"version":"` + version + `","items":[` + strings.Join(items, ",") + `]}`
}

func item(hash string, speed int) string {
	return `{"song_md5":"` + hash + `","speed_pct":` + strconv.Itoa(speed) + `}`
}

func TestSetlistEditing(t *testing.T) {
	s := listSetup(t)
	created := s.create(t, "  Warm up ")
	if created.Name != "Warm up" || created.Items == nil || len(created.Items) != 0 || created.File.State != setlists.StateSynced {
		t.Fatalf("%+v", created)
	}
	url := listsURL + "/" + created.ID
	s.add(t, created.ID, "Loose")
	view := s.add(t, created.ID, "Both")
	loose, both := md5Hex(looseChart), md5Hex("both as midi")
	if len(view.Items) != 2 || view.Items[0].MD5 != loose || view.Items[1].MD5 != both || view.Items[0].Speed != 100 {
		t.Fatalf("%+v", view.Items)
	}
	// Names are shown without markup, with what every list says of a chart.
	if first := view.Items[0]; first.Song == nil || first.Title != "Loose" || first.Artist != "Band" || first.Song.Title != "Loose" {
		t.Errorf("%+v", first)
	}
	wantCode(t, send(s.h, "POST", url+"/songs", s.admin, `{"song_id":`+s.ids["Loose"]+`}`), 409, "setlist_has_song")
	wantStatus(t, send(s.h, "POST", url+"/songs", s.admin, `{"song_id":999}`), 404)
	if got := s.file(t, "Warm up.setlist"); len(got) != 2 || got[0].MD5 != loose {
		t.Errorf("file %v", got)
	}

	// Reorder and speed, refused once the setlist has moved on.
	version := view.UpdatedAt
	view = decode[setlistView](t, send(s.h, "PUT", url+"/items", s.admin, itemsBody(version, item(both, 300), item(loose, 100))), 200)
	if view.Items[0].MD5 != both || view.Items[0].Speed != 300 || view.Items[0].Title != "Both" {
		t.Fatalf("%+v", view.Items)
	}
	if got := s.file(t, "Warm up.setlist"); got[0] != (setlists.Entry{MD5: both, Speed: 300}) {
		t.Errorf("file %v", got)
	}
	wantCode(t, send(s.h, "PUT", url+"/items", s.admin, itemsBody(version, item(both, 100))), 409, "setlist_stale")
	for name, body := range map[string]string{
		"a song not in it": itemsBody(view.UpdatedAt, item(md5Hex("x"), 100)),
		"one song twice":   itemsBody(view.UpdatedAt, item(both, 100), item(both, 100)),
		"too slow":         itemsBody(view.UpdatedAt, item(both, 4)),
		"too fast":         itemsBody(view.UpdatedAt, item(both, 5001)),
		"no items":         `{"version":"` + view.UpdatedAt + `"}`,
	} {
		if rec := send(s.h, "PUT", url+"/items", s.admin, body); rec.Code != 400 {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	view = decode[setlistView](t, send(s.h, "PUT", url+"/items", s.admin, itemsBody(view.UpdatedAt, item(loose, 100))), 200)
	if len(view.Items) != 1 || view.Items[0].MD5 != loose {
		t.Fatalf("after removing: %+v", view.Items)
	}

	wantStatus(t, send(s.h, "PATCH", url, s.admin, `{"name":"Cool down"}`), 200)
	if got := s.file(t, "Cool down.setlist"); len(got) != 1 {
		t.Errorf("after renaming: %v", got)
	}
	s.create(t, "Other")
	wantCode(t, send(s.h, "PATCH", url, s.admin, `{"name":"OTHER"}`), 409, "setlist_name_taken")
	wantCode(t, send(s.h, "POST", listsURL, s.admin, `{"name":"  "}`), 400, "setlist_name_invalid")

	wantStatus(t, send(s.h, "DELETE", url, s.admin, ""), 200)
	wantCode(t, send(s.h, "GET", url, s.admin, ""), 404, "setlist_not_found")
	wantCode(t, send(s.h, "DELETE", url, s.admin, ""), 404, "setlist_not_found")
	if _, err := os.Stat(filepath.Join(s.dir, "Cool down.setlist")); !os.IsNotExist(err) {
		t.Errorf("the deleted setlist's file stayed: %v", err)
	}
}

func TestSetlistAccess(t *testing.T) {
	s := listSetup(t)
	created := s.create(t, "Rock")
	url := listsURL + "/" + created.ID
	*s.running = true
	list := s.list(t, s.user)
	if len(list.Setlists) != 1 || list.Writable || !list.GameRunning || list.Folder != "ok" {
		t.Errorf("a user's list: %+v", list)
	}
	wantStatus(t, send(s.h, "GET", url, s.user, ""), 200)
	wantStatus(t, send(s.h, "GET", listsURL, "", ""), 401)
	wantStatus(t, send(s.h, "GET", "/api/games/beat-saber/setlists", s.user, ""), 404)

	changes := map[string][2]string{
		"POST " + listsURL:                   {`{"name":"x"}`, ""},
		"PATCH " + url:                       {`{"name":"x"}`, ""},
		"DELETE " + url:                      {"", ""},
		"POST " + url + "/songs":             {`{"song_id":1}`, ""},
		"PUT " + url + "/items":              {`{"items":[]}`, ""},
		"POST " + url + "/file":              {`{"action":"import"}`, ""},
		"POST " + gameURL + "setlist-import": {`{}`, ""},
		"PATCH " + folderURL:                 {`{"path":""}`, "node"},
		"GET " + folderURL:                   {"", "node"},
	}
	for route, c := range changes {
		method, target, _ := strings.Cut(route, " ")
		if rec := send(s.h, method, target, s.user, c[0]); rec.Code != 403 {
			t.Errorf("user %s: %d %s", route, rec.Code, rec.Body)
		}
	}
	s.cfg.SetLive(config.Live{SyncMode: config.SyncReadOnly})
	for route, c := range changes {
		method, target, _ := strings.Cut(route, " ")
		if c[1] == "node" {
			continue // where this node keeps files is its own to set
		}
		wantCode(t, send(s.h, method, target, s.admin, c[0]), 403, "read_only_node")
	}
	if list := s.list(t, s.admin); list.Writable || len(list.Setlists) != 1 {
		t.Errorf("a mirror's list: %+v", list)
	}
}

func TestSetlistImportAndChanges(t *testing.T) {
	s := listSetup(t)
	loose := md5Hex(looseChart)
	data, err := setlists.Encode([]setlists.Entry{{MD5: loose, Speed: 150}, {MD5: md5Hex("elsewhere"), Speed: 100}})
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(s.dir, "Mine.setlist"), string(data))
	if list := s.list(t, s.admin); list.Importable != 1 || len(list.Setlists) != 0 {
		t.Fatalf("%+v", list)
	}
	if list := s.list(t, s.user); list.Importable != 0 {
		t.Errorf("a user was offered an import: %+v", list)
	}
	done := decode[setlists.Imported](t, send(s.h, "POST", gameURL+"setlist-import", s.admin, "{}"), 200)
	if done.Imported != 1 {
		t.Fatalf("%+v", done)
	}
	list := s.list(t, s.admin)
	if list.Importable != 0 || len(list.Setlists) != 1 || list.Setlists[0].Name != "Mine" || list.Setlists[0].Count != 2 {
		t.Fatalf("%+v", list)
	}
	url := listsURL + "/" + list.Setlists[0].ID
	view := decode[setlistView](t, send(s.h, "GET", url, s.admin, ""), 200)
	if first, missing := view.Items[0], view.Items[1]; first.Title != "Loose" || first.Speed != 150 || first.Song == nil ||
		missing.Song != nil || missing.Title != "" {
		t.Fatalf("%+v", view.Items)
	}

	// The game takes the second song out.
	changed, _ := setlists.Encode([]setlists.Entry{{MD5: loose, Speed: 100}})
	write(t, filepath.Join(s.dir, "Mine.setlist"), string(changed))
	if got := s.list(t, s.admin).Setlists[0].File.State; got != setlists.StateChanged {
		t.Fatalf("state %q", got)
	}
	wantStatus(t, send(s.h, "POST", url+"/file", s.admin, `{"action":"nonsense"}`), 400)
	view = decode[setlistView](t, send(s.h, "POST", url+"/file", s.admin, `{"action":"import"}`), 200)
	if len(view.Items) != 1 || view.Items[0].Speed != 100 || view.File.State != setlists.StateSynced {
		t.Errorf("%+v", view)
	}
}

func TestSetlistsFolderSetting(t *testing.T) {
	s := listSetup(t)
	created := s.create(t, "Rock")
	other := filepath.Join(t.TempDir(), setlists.FolderName)
	if err := os.Mkdir(other, 0o755); err != nil {
		t.Fatal(err)
	}
	patch := func(path string) string { return `{"path":` + strconv.Quote(path) + `}` }
	for path, code := range map[string]string{
		"Setlists":                       "setlists_path_relative",
		`\\host\share\Setlists`:          "setlists_path_network",
		s.root:                           "setlists_path_name",
		filepath.Join(other, "Setlists"): "setlists_path_missing",
	} {
		wantCode(t, send(s.h, "PATCH", folderURL, s.admin, patch(path)), 400, code)
	}
	wantStatus(t, send(s.h, "PATCH", folderURL, s.admin, `{}`), 400)

	got := decode[setlistsFolderView](t, send(s.h, "PATCH", folderURL, s.admin, patch(`"`+other+`"`)), 200)
	if got.Path != other || got.DefaultPath != s.dir || got.Status != setlists.FolderOK {
		t.Errorf("%+v", got)
	}
	if _, err := os.Stat(filepath.Join(other, "Rock.setlist")); err != nil {
		t.Errorf("not written to the new folder: %v", err)
	}
	// A query or a body cannot name another folder for one request.
	elsewhere := filepath.Join(t.TempDir(), setlists.FolderName)
	if err := os.Mkdir(elsewhere, 0o755); err != nil {
		t.Fatal(err)
	}
	send(s.h, "GET", listsURL+"?path="+filepath.ToSlash(elsewhere), s.admin, "")
	send(s.h, "PATCH", listsURL+"/"+created.ID, s.admin, `{"name":"Pop","path":`+strconv.Quote(elsewhere)+`}`)
	if entries, _ := os.ReadDir(elsewhere); len(entries) != 0 {
		t.Errorf("wrote where a request said: %v", entries)
	}
	saved, err := config.Load(filepath.Join(s.configDir, "config.json"))
	if err != nil || saved.SetlistsDir != other {
		t.Errorf("saved %q, %v", saved.SetlistsDir, err)
	}
	names, _ := filepath.Glob(filepath.Join(other, "*.setlist"))
	if !slices.Equal(names, []string{filepath.Join(other, "Pop.setlist")}) {
		t.Errorf("%v", names)
	}
}

func wantCode(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status || !strings.Contains(rec.Body.String(), `"code":"`+code+`"`) {
		t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body, status, code)
	}
}
