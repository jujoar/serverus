package server

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/mesh"
	"serverus/internal/scanner"
	"serverus/internal/scores"
	"serverus/internal/yarg"
	"serverus/internal/yarg/yargtest"
)

const yargScoresURL = "/api/node/yarg-scores"

// yargDB makes the scores.db of the release channel below base.
func yargDB(t *testing.T, base string) string {
	t.Helper()
	path := filepath.Join(base, "release", "scores", yarg.ScoresName)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	yargtest.Create(path, yargtest.Nightly)
	return path
}

// yargGame is one finished game of a chart by one player, ago before now.
func yargGame(id int, ago time.Duration, chart, player string, points int) yargtest.Record {
	return yargtest.Record{ID: id, At: time.Now().Add(-ago).Truncate(time.Second), SHA1: sha1Hex(chart),
		Name: "<b>As YARG names it</b>", Artist: "YARG artist", Charter: "YARG charter",
		Scores: []yargtest.Score{{Player: player, Difficulty: 5, Points: points, Stars: 6, Hit: 10, FC: true, Percent: 1}}}
}

// add writes games, and moves the file's time on so that the change is seen.
func add(t *testing.T, path string, games ...yargtest.Record) {
	t.Helper()
	yargtest.Add(path, games...)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	later := info.ModTime().Add(time.Second)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
}

// Both games' scores of one library song, in every view of the Library.
func TestLibraryScoresOfBothGames(t *testing.T) {
	s := scoreSetup(t)
	path := yargDB(t, s.yargBase)
	add(t, path,
		yargGame(1, 2*time.Hour, looseChart, "a", 7000),
		yargGame(2, time.Hour, looseChart, "a", 6000),
		yargGame(3, 3*time.Hour, "never played", "a", 10),
		yargGame(4, time.Minute, "not in the library", "a", 10))
	write(t, s.path, string(scoreFile(looseChart, packedNotes)))

	type reply struct {
		songScoresReply
		YargStatus scores.Status `json:"yarg_status"`
	}
	got := decode[reply](t, send(s.h, "GET", gameURL+"songs/"+s.ids["Loose"]+"/scores", s.user, ""), 200)
	if got.Status != scores.StatusOK || got.YargStatus != scores.StatusOK || got.Plays != 3+2 || len(got.Scores) != 3 {
		t.Fatalf("both games: %+v", got)
	}
	best, second := got.Scores[0], got.Scores[1]
	if best.SourceGame != scores.YARG || best.Score != 7000 || best.Difficulty != "expert_plus" || best.StarTier != "gold" ||
		best.Stars != 5 || best.Player != "Player a" || second.SourceGame != scores.CloneHero || second.Score != 5000 {
		t.Errorf("runs: %+v", got.Scores)
	}

	// A song only YARG has a score of counts as scored and has its badge.
	type summaries struct {
		Songs map[string]scoreSummary `json:"songs"`
	}
	ids := s.ids["Loose"] + "," + s.ids["Unplayed"]
	badges := decode[summaries](t, send(s.h, "GET", gameURL+"scores?ids="+ids, s.user, ""), 200).Songs
	if badges[s.ids["Loose"]] != (scoreSummary{3, true}) || badges[s.ids["Unplayed"]] != (scoreSummary{1, true}) {
		t.Errorf("badges %+v", badges)
	}
	listed := decode[struct {
		Songs      []manifestSong `json:"songs"`
		YargStatus scores.Status  `json:"yarg_status"`
	}](t, send(s.h, "GET", gameURL+"manifest?scored=1&page=1&page_size=10", s.user, ""), 200)
	if len(listed.Songs) != 3 || listed.YargStatus != scores.StatusOK {
		t.Errorf("scored: %+v", listed)
	}

	// Recently played: YARG dates its plays, so no baseline is needed.
	recent := s.recent(t)
	if recent.YargStatus != scores.StatusOK || len(recent.Songs) != 2 || recent.Unmatched != 1 {
		t.Fatalf("recent: %+v", recent)
	}
	first := recent.Songs[0]
	if first.Song.Title != "Loose" || first.Plays != 2 || first.Score.SourceGame != scores.YARG ||
		first.Score.Score != 6000 || first.NewBest || recent.Songs[1].Song.Title != "Unplayed" {
		t.Errorf("recent: %+v %+v", first, first.Score)
	}
}

func TestYargPlaysEnterTheHistoryOnce(t *testing.T) {
	s := scoreSetup(t)
	path := yargDB(t, s.yargBase)
	add(t, path, yargGame(1, 2*time.Hour, looseChart, "a", 7000), yargGame(2, time.Hour, "elsewhere", "a", 5))

	type reply struct {
		historyReply
		Games      []string      `json:"games"`
		YargStatus scores.Status `json:"yarg_status"`
	}
	read := func(query string) reply {
		t.Helper()
		return decode[reply](t, send(s.h, "GET", gameURL+"plays"+query, s.user, ""), 200)
	}
	got := read("")
	if got.Total != 2 || got.YargStatus != scores.StatusOK || !slices.Equal(got.Games, []string{scores.YARG}) {
		t.Fatalf("first: %+v", got)
	}
	unknown, known := got.Plays[0], got.Plays[1]
	if unknown.Title != "As YARG names it" || unknown.Artist != "YARG artist" || unknown.Charter != "YARG charter" ||
		unknown.Song != nil || unknown.SourceGame != scores.YARG {
		t.Errorf("not in the library: %+v", unknown)
	}
	if known.Title != "Loose" || known.Song == nil || known.SourceGame != scores.YARG || known.Score == nil ||
		known.Score.Score != 7000 || known.Score.SourceGame != scores.YARG || known.Score.StarTier != "gold" ||
		!known.Score.FullCombo || known.Score.Percent != 100 || !known.NewBest || known.DeviceName == "" ||
		time.Since(known.PlayedAt).Round(time.Hour) != 2*time.Hour {
		t.Errorf("in the library: %+v %+v", known, known.Score)
	}
	if again := read(""); again.Total != 2 {
		t.Errorf("read again: %d rows", again.Total)
	}

	// A restart reads the whole file anew.
	restarted := New(&config.Config{Mode: config.ModeNode, NodeName: "PC",
		Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": s.root}}}, s.store, func(srv *server) {
		srv.scoreDefault = func() string { return s.path }
		srv.yargBase = func() string { return s.yargBase }
	})
	if after := history(t, restarted, s.user, ""); after.Total != 2 {
		t.Errorf("after a restart: %d rows", after.Total)
	}

	// The record is written first, its players later.
	half := yargGame(3, time.Minute, looseChart, "a", 100)
	yargtest.AddRecord(path, half)
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	if got := read(""); got.Total != 2 {
		t.Errorf("half a game: %d rows", got.Total)
	}
	yargtest.AddScores(path, 3, half.Scores...)
	later = later.Add(time.Minute)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	if got := read(""); got.Total != 3 || got.Plays[0].Title != "Loose" || got.Plays[0].NewBest {
		t.Errorf("once whole: %+v", got.Plays)
	}

	// A song installed after its play gets it, without another row.
	write(t, filepath.Join(s.root, "Late", "song.ini"), "name=Late")
	write(t, filepath.Join(s.root, "Late", "notes.chart"), "elsewhere")
	if _, err := scanner.ScanAndSync(context.Background(), s.store, "clone-hero", s.root); err != nil {
		t.Fatal(err)
	}
	got = read("")
	linked := slices.IndexFunc(got.Plays, func(p playView) bool { return p.Song != nil && p.Title == "Late" })
	if got.Total != 3 || linked < 0 {
		t.Errorf("installed later: %+v", got.Plays)
	}
}

// Without anyone opening the app, the watcher publishes.
func TestYargPlaysArePublishedInBackground(t *testing.T) {
	s := scoreSetup(t)
	add(t, yargDB(t, s.yargBase), yargGame(1, time.Hour, looseChart, "a", 1))
	var srv *server
	New(&config.Config{Mode: config.ModeNode, Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": s.root}}},
		s.store, func(x *server) {
			srv = x
			x.scoreDefault = func() string { return "" }
			x.yargBase = func() string { return s.yargBase }
		})
	srv.publishInBackground(context.Background())
	plays, err := s.store.ListPlaysByGame(context.Background(), "clone-hero", "", 0)
	if err != nil || len(plays) != 1 || plays[0].SourceGame != scores.YARG || plays[0].SongID == 0 {
		t.Fatalf("%+v %v", plays, err)
	}
}

func TestYargScoresSetting(t *testing.T) {
	s := scoreSetup(t)
	def := yargDB(t, s.yargBase)
	add(t, def, yargGame(1, time.Hour, looseChart, "a", 1))
	other := filepath.Join(t.TempDir(), "Portable", yarg.ScoresName)
	write(t, filepath.Join(filepath.Dir(other), "x"), "")
	yargtest.Create(other, yargtest.Stable)

	wantStatus(t, send(s.h, "GET", yargScoresURL, "", ""), 401)
	wantStatus(t, send(s.h, "GET", yargScoresURL, s.user, ""), 403)
	wantStatus(t, send(s.h, "PATCH", yargScoresURL, s.user, `{"path":""}`), 403)
	got := decode[scoreDataView](t, send(s.h, "GET", yargScoresURL, s.admin, ""), 200)
	if got != (scoreDataView{"", def, scores.StatusOK, 1}) {
		t.Errorf("detected %+v", got)
	}
	patch := func(path string) (int, string) {
		body, err := json.Marshal(map[string]string{"path": path})
		if err != nil {
			t.Fatal(err)
		}
		rec := send(s.h, "PATCH", yargScoresURL, s.admin, string(body))
		var reply struct{ Code string }
		json.Unmarshal(rec.Body.Bytes(), &reply)
		return rec.Code, reply.Code
	}
	dir := t.TempDir()
	secret := filepath.Join(dir, "secret.txt")
	write(t, secret, "secret")
	fake := filepath.Join(dir, yarg.ScoresName)
	write(t, fake, strings.Repeat("secret ", 100))
	folder := filepath.Join(t.TempDir(), yarg.ScoresName)
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, code := range map[string]string{
		"scores.db":                "yarg_scores_path_relative",
		`//server/share/scores.db`: "yarg_scores_path_network",
		secret:                     "yarg_scores_path_name",
		filepath.Join(dir, "none", yarg.ScoresName): "yarg_scores_path_missing",
		fake:   "yarg_scores_path_invalid",
		folder: "yarg_scores_path_unreadable",
	} {
		if status, got := patch(path); status != 400 || got != code {
			t.Errorf("%q: %d %q, want 400 %q", path, status, got, code)
		}
	}
	wantStatus(t, send(s.h, "PATCH", yargScoresURL, s.admin, `{}`), 400)
	if status, _ := patch(`"` + other + `"`); status != 200 {
		t.Fatalf("set: %d", status)
	}
	saved, err := config.Load(filepath.Join(s.configDir, "config.json"))
	if err != nil || saved.YargScoresPath != other || saved.NodeName != "PC" {
		t.Errorf("file %+v, %v", saved, err)
	}
	if got := decode[scoreDataView](t, send(s.h, "GET", yargScoresURL, s.admin, ""), 200); got != (scoreDataView{other, def, scores.StatusOK, 0}) {
		t.Errorf("override %+v", got)
	}
	if status, _ := patch(""); status != 200 {
		t.Fatalf("reset: %d", status)
	}
}

// What v1.4 has of a play and its run, to check that it still reads v1.5's.
type oldPlay struct {
	SyncID, GameID, SongPath, Title, Artist, Charter, DeviceName, PlayedAt, UpdatedAt string
	DeviceID, Score                                                                   string
	NewBest                                                                           bool
}

type oldScore struct {
	Instrument   string `json:"instrument"`
	InstrumentID int    `json:"instrument_id"`
	Difficulty   string `json:"difficulty"`
	Percent      int    `json:"percent"`
	FullCombo    bool   `json:"full_combo"`
	Speed        int    `json:"speed"`
	Stars        int    `json:"stars"`
	Score        int    `json:"score"`
}

// A read-only handheld's YARG plays reach a PC once, and one relayed by a v1.4
// node, which drops source_game, is still known to be YARG's.
func TestYargPlaysTravelBetweenDevices(t *testing.T) {
	ctx := context.Background()
	key := mesh.NewNetworkKey()
	pc, deck := newMeshDevice(t, "pcid-1", "PC", key), newMeshDevice(t, "deck-2", "Ally", key)
	pc.configure(deck.url)
	deck.configure(pc.url)
	deck.mirror()
	add(t, yargDB(t, deck.yargBase), yargGame(1, time.Hour, looseChart, "a", 4200))
	history(t, deck.h, deck.user, "")
	for range 2 {
		for _, d := range []*meshDevice{pc, deck} {
			if err := d.sync.SyncNow(ctx); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, on := range []*meshDevice{pc, deck} {
		got := history(t, on.h, on.user, "")
		if got.Total != 1 {
			t.Fatalf("on %s: %+v", on.id, got.Plays)
		}
		p := got.Plays[0]
		if p.SourceGame != scores.YARG || p.DeviceKey != "deck-2" || p.DeviceName != "Ally" || p.Song == nil ||
			p.Score == nil || p.Score.Score != 4200 || p.Score.Difficulty != "expert_plus" {
			t.Errorf("on %s: %+v %+v", on.id, p, p.Score)
		}
	}

	cluster, err := deck.store.ExportCluster(ctx)
	if err != nil || len(cluster.Plays) != 1 || cluster.Plays[0].SourceGame != scores.YARG {
		t.Fatalf("export %+v %v", cluster.Plays, err)
	}
	wire, err := json.Marshal(cluster.Plays)
	if err != nil {
		t.Fatal(err)
	}
	var old []oldPlay
	var run oldScore
	if err := json.Unmarshal(wire, &old); err != nil || json.Unmarshal([]byte(old[0].Score), &run) != nil ||
		run.Score != 4200 || run.Stars != 5 || run.Percent != 100 {
		t.Fatalf("as v1.4 reads it: %v %+v %+v", err, old, run)
	}
	relayed, err := json.Marshal(append(old, oldPlay{SyncID: "7b1e", GameID: "clone-hero", Title: "Old", DeviceName: "Old",
		PlayedAt: old[0].PlayedAt, UpdatedAt: old[0].UpdatedAt}))
	if err != nil {
		t.Fatal(err)
	}
	var back []db.ClusterPlay
	if err := json.Unmarshal(relayed, &back); err != nil {
		t.Fatal(err)
	}
	third, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	defer third.Close()
	if err := third.MergeCluster(ctx, db.Cluster{Plays: back}, nil); err != nil {
		t.Fatal(err)
	}
	plays, err := third.ListPlaysByGame(ctx, "clone-hero", "", 0)
	if err != nil || len(plays) != 2 {
		t.Fatalf("%+v %v", plays, err)
	}
	for _, p := range plays {
		if want := map[string]string{"Old": scores.CloneHero, "Loose": scores.YARG}[p.Title]; p.SourceGame != want {
			t.Errorf("%s is of %q", p.Title, p.SourceGame)
		}
	}
}
