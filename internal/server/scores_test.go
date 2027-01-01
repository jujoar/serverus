package server

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/scanner"
	"serverus/internal/scores"
	"serverus/internal/scores/scorestest"
	"serverus/internal/sng/sngtest"
)

const (
	looseChart  = "[Song]\n{\n}\n"
	packedNotes = "MThd packed notes"
	scoreURL    = "/api/node/score-data"
)

type scoreTest struct {
	h                     http.Handler
	store                 *db.DB
	admin, user           string
	root, path, configDir string // path is the default scoredata.bin
	yargBase              string // holds no channel until a test makes one
	ids                   map[string]string
}

func md5Hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

func scoreFile(charts ...string) []byte {
	var songs []scorestest.Song
	for i, chart := range charts {
		songs = append(songs, scorestest.Song{MD5: md5Hex(chart), Plays: uint16(i + 3), Entries: []scorestest.Entry{
			{Difficulty: 2, Percent: 90, Speed: 100, Stars: 4, Points: 1000},
			{Difficulty: 3, Percent: 100, FullCombo: uint8(1 - i%2), Speed: 120, Stars: 6, Points: 5000},
		}})
	}
	return scorestest.Build(songs...)
}

func scoreSetup(t *testing.T) scoreTest {
	t.Helper()
	s := scoreTest{root: t.TempDir(), configDir: t.TempDir(), yargBase: t.TempDir()}
	yargBase := s.yargBase
	s.path = filepath.Join(t.TempDir(), scores.FileName)
	write(t, filepath.Join(s.root, "Loose", "song.ini"), "name=Loose")
	write(t, filepath.Join(s.root, "Loose", "notes.chart"), looseChart)
	write(t, filepath.Join(s.root, "Packed.sng"), string(sngtest.Build([]string{"name", "Packed"},
		sngtest.File{Name: "notes.mid", Data: []byte(packedNotes)})))
	write(t, filepath.Join(s.root, "Unplayed", "song.ini"), "name=Unplayed")
	write(t, filepath.Join(s.root, "Unplayed", "notes.chart"), "never played")

	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	s.store = store
	if _, err := scanner.ScanAndSync(context.Background(), store, "clone-hero", s.root); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Mode: config.ModeNode, NodeName: "PC",
		Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": s.root}}}
	configPath := filepath.Join(s.configDir, "config.json")
	if err := config.Save(configPath, *cfg); err != nil {
		t.Fatal(err)
	}
	// Never the real file of whoever runs the tests.
	s.h = New(cfg, store, WithConfigPath(configPath), func(srv *server) {
		srv.scoreDefault = func() string { return s.path }
		srv.yargBase = func() string { return yargBase }
	})
	_, s.admin = newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	_, s.user = newSession(t, store, "guest", db.RoleUser, time.Hour)
	s.ids = songIDs(t, store)
	return s
}

type songScoresReply struct {
	Status scores.Status  `json:"status"`
	Plays  int            `json:"plays"`
	Scores []scores.Score `json:"scores"`
}

func (s scoreTest) song(t *testing.T, path string) songScoresReply {
	t.Helper()
	return decode[songScoresReply](t, send(s.h, "GET", gameURL+"songs/"+s.ids[path]+"/scores", s.user, ""), 200)
}

func TestSongScores(t *testing.T) {
	s := scoreSetup(t)
	if got := s.song(t, "Loose"); got.Status != scores.StatusMissing || len(got.Scores) != 0 || got.Scores == nil {
		t.Errorf("without a file: %+v", got)
	}
	write(t, s.path, string(scoreFile(looseChart, packedNotes)))
	for path, plays := range map[string]int{"Loose": 3, "Packed.sng": 4} {
		got := s.song(t, path)
		if got.Status != scores.StatusOK || got.Plays != plays || len(got.Scores) != 2 || got.Scores[0].Score != 5000 ||
			got.Scores[0].Difficulty != "expert" || got.Scores[0].Speed != 120 || got.Scores[0].Stars != 6 {
			t.Errorf("%s: %+v", path, got)
		}
	}
	if got := s.song(t, "Unplayed"); got.Status != scores.StatusOK || len(got.Scores) != 0 {
		t.Errorf("unplayed: %+v", got)
	}
	wantStatus(t, send(s.h, "GET", gameURL+"songs/"+s.ids["Loose"]+"/scores", "", ""), 401)
	wantStatus(t, send(s.h, "GET", gameURL+"songs/999/scores", s.user, ""), 404)
	wantStatus(t, send(s.h, "GET", gameURL+"songs/x/scores", s.user, ""), 400)
	wantStatus(t, send(s.h, "GET", "/api/games/beat-saber/songs/1/scores", s.user, ""), 404)
	wantStatus(t, send(s.h, "POST", gameURL+"songs/"+s.ids["Loose"]+"/scores", s.admin, ""), 405)

	// A query cannot point the reader elsewhere.
	other := filepath.Join(t.TempDir(), scores.FileName)
	write(t, other, string(scoreFile("never played")))
	url := gameURL + "songs/" + s.ids["Unplayed"] + "/scores?path=" + filepath.ToSlash(other)
	if got := decode[songScoresReply](t, send(s.h, "GET", url, s.admin, ""), 200); len(got.Scores) != 0 {
		t.Errorf("read a file named in the query: %+v", got)
	}
}

func TestScoreSummaries(t *testing.T) {
	s := scoreSetup(t)
	ids := s.ids["Loose"] + "," + s.ids["Packed.sng"] + "," + s.ids["Unplayed"]
	url := gameURL + "scores?ids=" + ids
	type reply struct {
		Status scores.Status           `json:"status"`
		Songs  map[string]scoreSummary `json:"songs"`
	}
	if got := decode[reply](t, send(s.h, "GET", url, s.user, ""), 200); got.Status != scores.StatusMissing || len(got.Songs) != 0 {
		t.Errorf("without a file: %+v", got)
	}
	// Nothing is hashed until there are scores to match.
	songs, err := s.store.ListSongsByGame(context.Background(), "clone-hero")
	if err != nil {
		t.Fatal(err)
	}
	for _, song := range songs {
		if _, cached, _ := s.store.ChartHashes(context.Background(), song); cached {
			t.Errorf("%s: hashed without a score file", song.FilePath)
		}
	}

	write(t, s.path, string(scoreFile(looseChart, packedNotes)))
	got := decode[reply](t, send(s.h, "GET", url, s.user, ""), 200)
	want := map[string]scoreSummary{s.ids["Loose"]: {2, true}, s.ids["Packed.sng"]: {2, false}}
	if len(got.Songs) != 2 || got.Songs[s.ids["Loose"]] != want[s.ids["Loose"]] || got.Songs[s.ids["Packed.sng"]] != want[s.ids["Packed.sng"]] {
		t.Errorf("summaries %+v, want %+v", got.Songs, want)
	}
	for _, bad := range []string{"", "?ids=", "?ids=a", "?ids=1,", "?ids=" + strings.Repeat("1,", 25) + "1"} {
		wantStatus(t, send(s.h, "GET", gameURL+"scores"+bad, s.user, ""), 400)
	}
	wantStatus(t, send(s.h, "GET", url, "", ""), 401)
}

// A changed chart is hashed again once the catalog has seen the change.
func TestChartHashFollowsTheSong(t *testing.T) {
	s := scoreSetup(t)
	write(t, s.path, string(scoreFile(looseChart)))
	if got := s.song(t, "Loose"); len(got.Scores) != 2 {
		t.Fatalf("before: %+v", got)
	}
	chart := filepath.Join(s.root, "Loose", "notes.chart")
	write(t, chart, "another chart, longer than before")
	if _, err := scanner.ScanAndSync(context.Background(), s.store, "clone-hero", s.root); err != nil {
		t.Fatal(err)
	}
	if got := s.song(t, "Loose"); len(got.Scores) != 0 {
		t.Errorf("the old hash is still matched: %+v", got)
	}
	// Deleting a song with a cached hash works.
	wantStatus(t, send(s.h, "GET", gameURL+"songs/"+s.ids["Unplayed"]+"/scores", s.user, ""), 200)
	wantStatus(t, send(s.h, "DELETE", gameURL+"songs/"+s.ids["Unplayed"], s.admin, ""), 200)
}

func TestScoreDataSetting(t *testing.T) {
	s := scoreSetup(t)
	other := filepath.Join(t.TempDir(), "Portable", scores.FileName)
	write(t, other, string(scoreFile(looseChart)))

	wantStatus(t, send(s.h, "GET", scoreURL, "", ""), 401)
	wantStatus(t, send(s.h, "GET", scoreURL, s.user, ""), 403)
	wantStatus(t, send(s.h, "PATCH", scoreURL, s.user, `{"path":""}`), 403)
	got := decode[scoreDataView](t, send(s.h, "GET", scoreURL, s.admin, ""), 200)
	if got != (scoreDataView{"", s.path, scores.StatusMissing, 0}) {
		t.Errorf("default %+v", got)
	}

	patch := func(path string) (int, string) {
		body, err := json.Marshal(map[string]string{"path": path})
		if err != nil {
			t.Fatal(err)
		}
		rec := send(s.h, "PATCH", scoreURL, s.admin, string(body))
		var reply struct{ Code string }
		json.Unmarshal(rec.Body.Bytes(), &reply)
		return rec.Code, reply.Code
	}
	dir := t.TempDir()
	secret := filepath.Join(dir, "secret.txt")
	write(t, secret, "secret")
	fake := filepath.Join(dir, scores.FileName)
	write(t, fake, "secret")
	folder := filepath.Join(t.TempDir(), scores.FileName)
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, code := range map[string]string{
		"scoredata.bin":                "score_path_relative",
		`//server/share/scoredata.bin`: "score_path_network",
		secret:                         "score_path_name",
		filepath.Join(dir, "none", scores.FileName): "score_path_missing",
		fake:   "score_path_invalid",
		folder: "score_path_unreadable",
		other + string(filepath.Separator) + ".." + string(filepath.Separator) + "x.db": "score_path_name",
	} {
		if status, got := patch(path); status != 400 || got != code {
			t.Errorf("%q: %d %q, want 400 %q", path, status, got, code)
		}
	}
	wantStatus(t, send(s.h, "PATCH", scoreURL, s.admin, `{}`), 400)

	if status, _ := patch(`"` + other + `"`); status != 200 {
		t.Fatalf("set: %d", status)
	}
	saved, err := config.Load(filepath.Join(s.configDir, "config.json"))
	if err != nil || saved.ScoreDataPath != other || saved.NodeName != "PC" {
		t.Errorf("file %+v, %v", saved, err)
	}
	if got := s.song(t, "Loose"); got.Status != scores.StatusOK || len(got.Scores) != 2 {
		t.Errorf("from the override: %+v", got)
	}
	if status, _ := patch(""); status != 200 {
		t.Fatalf("reset: %d", status)
	}
	if got := s.song(t, "Loose"); got.Status != scores.StatusMissing {
		t.Errorf("after the reset: %+v", got)
	}
}
