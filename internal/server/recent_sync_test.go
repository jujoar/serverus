package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/mesh"
	"serverus/internal/scanner"
	"serverus/internal/scores"
	"serverus/internal/syncer"
)

// meshDevice is one node of a network, with its own library and score file.
type meshDevice struct {
	scoreTest
	id, name  string
	url       string
	sync      *syncer.Syncer
	configure func(peer string)
	mirror    func() // makes the node read-only
}

func newMeshDevice(t *testing.T, id, name, key string) *meshDevice {
	t.Helper()
	d := &meshDevice{id: id, name: name}
	d.root = t.TempDir()
	d.path = filepath.Join(t.TempDir(), scores.FileName)
	d.yargBase = t.TempDir()
	write(t, filepath.Join(d.root, "Loose", "song.ini"), "name=Loose\nartist=Band")
	write(t, filepath.Join(d.root, "Loose", "notes.chart"), looseChart)
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	d.store = store
	if _, err := scanner.ScanAndSync(context.Background(), store, "clone-hero", d.root); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Mode: config.ModeNode, NodeID: id, NodeName: name, NetworkID: "net", NetworkKey: key,
		Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": d.root},
			LocalPlay: &config.LocalPlayConfig{DeviceName: name}}}
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	d.h = New(cfg, store, WithLogger(quiet), func(s *server) {
		s.scoreDefault = func() string { return d.path }
		s.yargBase = func() string { return d.yargBase }
	})
	srv := httptest.NewServer(d.h)
	t.Cleanup(srv.Close)
	d.url = srv.URL
	d.sync = syncer.New(cfg, store, quiet)
	// The peer is set once both are listening.
	d.configure = func(peer string) { cfg.Peers = []string{peer} }
	d.mirror = func() { cfg.SyncMode = config.SyncReadOnly }
	_, d.user = newSession(t, store, "user-"+id, db.RoleUser, time.Hour)
	return d
}

type historyReply struct {
	Plays   []playView   `json:"plays"`
	Total   int          `json:"total"`
	Devices []playDevice `json:"devices"`
}

func history(t *testing.T, h http.Handler, token, query string) historyReply {
	t.Helper()
	return decode[historyReply](t, send(h, "GET", gameURL+"plays"+query, token, ""), 200)
}

// The same song, at the same time, on a desktop and a handheld: each device's
// score reaches the other and pairs with its own report only.
func TestScorePlaysTravelBetweenDevices(t *testing.T) {
	for _, names := range [][2]string{{"Desktop", "Ally"}, {"PC", "PC"}} {
		t.Run(names[0]+"+"+names[1], func(t *testing.T) {
			ctx := context.Background()
			key := mesh.NewNetworkKey()
			pc, deck := newMeshDevice(t, "pcid-1", names[0], key), newMeshDevice(t, "deck-2", names[1], key)
			pc.configure(deck.url)
			deck.configure(pc.url)
			syncBoth := func() {
				t.Helper()
				for _, d := range []*meshDevice{pc, deck} {
					if err := d.sync.SyncNow(ctx); err != nil {
						t.Fatal(err)
					}
				}
			}
			for _, d := range []*meshDevice{pc, deck} {
				d.save(t, 0, playedChart{looseChart, 1, 10})
				history(t, d.h, d.user, "") // the baseline
				// currentsong.txt, as the song starts.
				if err := d.store.RecordPlay(ctx, db.Play{GameID: "clone-hero", DeviceID: d.id, DeviceName: d.name, Title: "Loose", Artist: "Band"}); err != nil {
					t.Fatal(err)
				}
			}
			syncBoth() // the reports travel before there are scores
			for i, d := range []*meshDevice{pc, deck} {
				d.save(t, 1, playedChart{looseChart, 2, uint32(2000 + 1000*i)})
				if err := os.Chtimes(d.path, time.Now(), time.Now()); err != nil {
					t.Fatal(err)
				}
				history(t, d.h, d.user, "")
			}
			syncBoth()
			syncBoth() // nothing is added twice

			for _, on := range []*meshDevice{pc, deck} {
				all := history(t, on.h, on.user, "")
				if all.Total != 2 || len(all.Devices) != 2 {
					t.Fatalf("on %s: %d rows, devices %+v", on.id, all.Total, all.Devices)
				}
				for i, of := range []*meshDevice{pc, deck} {
					got := history(t, on.h, on.user, "?device="+of.id)
					if got.Total != 1 {
						t.Fatalf("on %s, of %s: %+v", on.id, of.id, got.Plays)
					}
					p := got.Plays[0]
					if p.DeviceKey != of.id || p.Song == nil || p.Score == nil || p.Score.Score != 2000+1000*i || !p.NewBest ||
						p.Score.Stars != 4 || p.Score.Percent != 90 || p.Score.Difficulty != "expert" {
						t.Errorf("on %s, of %s: %+v %+v", on.id, of.id, p, p.Score)
					}
				}
				if names[0] == names[1] && (all.Devices[0].Name == all.Devices[1].Name) {
					t.Errorf("two devices of one name are not told apart: %+v", all.Devices)
				}
				if !slices.ContainsFunc(all.Devices, func(d playDevice) bool { return d.Key == deck.id }) {
					t.Errorf("devices %+v", all.Devices)
				}
			}
		})
	}
}

func TestHistoryWindowAndLimit(t *testing.T) {
	h, store, user, _ := moderation(t, t.TempDir())
	for i, ago := range []time.Duration{time.Minute, time.Hour, 23 * time.Hour, 25 * time.Hour, 72 * time.Hour} {
		device := []string{"pc", "deck"}[i%2]
		if err := store.RecordPlay(context.Background(), db.Play{GameID: "clone-hero", DeviceName: device, Title: "t", PlayedAt: time.Now().Add(-ago)}); err != nil {
			t.Fatal(err)
		}
	}
	for query, want := range map[string][2]int{ // total, listed
		"": {5, 5}, "?hours=24": {3, 3}, "?hours=24&device=pc": {2, 2}, "?limit=2": {5, 2}, "?hours=24&limit=1": {3, 1},
		"?device=nobody": {0, 0},
	} {
		got := history(t, h, user, query)
		if got.Total != want[0] || len(got.Plays) != want[1] {
			t.Errorf("%q: total %d, listed %d, want %v", query, got.Total, len(got.Plays), want)
		}
		// The choices do not depend on what is shown.
		if len(got.Devices) != 2 {
			t.Errorf("%q: devices %+v", query, got.Devices)
		}
	}
	wantStatus(t, send(h, "GET", gameURL+"plays?hours=x", user, ""), 400)
}

// What an admin does from a Recent row shows in that row at once.
func TestRecentRowActions(t *testing.T) {
	lib := newDownchartLib(t)
	song := lib.song(t, "Song")
	if err := lib.store.RecordPlay(context.Background(), db.Play{GameID: "clone-hero", SongID: song.ID, Title: "Song", DeviceName: "deck"}); err != nil {
		t.Fatal(err)
	}
	row := func() playView {
		t.Helper()
		got := history(t, lib.h, lib.admin, "?hours=24")
		if got.Total != 1 {
			t.Fatalf("rows: %+v", got.Plays)
		}
		return got.Plays[0]
	}
	if p := row(); p.Song == nil || !p.Song.NeedsDownchart {
		t.Fatalf("before: %+v", p.Song)
	}

	wantStatus(t, send(lib.h, "POST", downchartURL(song.ID), lib.admin, ""), 200)
	if p := row(); p.Song.NeedsDownchart || len(p.Song.Instruments) != 1 || len(p.Song.Instruments[0].Tracks) != 4 {
		t.Errorf("after generating: %+v", p.Song)
	}

	ini := gameURL + "songs/" + strconv.FormatInt(song.ID, 10) + "/ini"
	hash := decode[struct {
		FileHash string `json:"file_hash"`
	}](t, send(lib.h, "GET", ini, lib.admin, ""), 200).FileHash
	wantStatus(t, send(lib.h, "PATCH", ini, lib.admin, `{"file_hash":"`+hash+`","fields":{"name":"Renamed","artist":"Band"}}`), 200)
	if p := row(); p.Title != "Renamed" || p.Artist != "Band" || p.Song == nil {
		t.Errorf("after editing: %+v", p)
	}

	wantStatus(t, send(lib.h, "DELETE", gameURL+"songs/"+strconv.FormatInt(song.ID, 10), lib.admin, ""), 200)
	if p := row(); p.Song != nil || p.SongID != nil || p.Title != "Song" {
		t.Errorf("after deleting: %+v", p)
	}
}
