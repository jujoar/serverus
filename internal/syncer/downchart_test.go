package syncer_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"serverus/internal/config"
	"serverus/internal/downcharter"
)

func TestDownchartPropagates(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	a.addSong("One")
	ini := "[song]\nname = One\nartist = Band\nsong_length = 201000\ndiff_guitar = 4\n"
	if err := os.WriteFile(filepath.Join(a.root, "One", "song.ini"), []byte(ini), 0o644); err != nil {
		t.Fatal(err)
	}
	var chart strings.Builder
	chart.WriteString("[Song]\n{\n  Resolution = 192\n}\n[ExpertSingle]\n{\n")
	for i := range 64 {
		fmt.Fprintf(&chart, "  %d = N %d 0\n", i*96, i%5)
	}
	chart.WriteString("}\n")
	if err := os.WriteFile(filepath.Join(a.root, "One", "notes.chart"), []byte(chart.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	a.scan()
	b.sync()
	b.want("One")

	songs, _ := a.store.ListSongsByGame(ctx, game)
	a.admin("POST", fmt.Sprintf("/api/games/clone-hero/songs/%d/downchart", songs[0].ID), 200)
	b.sync()

	want, _ := a.store.ListSongsByGame(ctx, game)
	got, _ := b.store.ListSongsByGame(ctx, game)
	if len(got) != 1 || got[0].FileHash != want[0].FileHash || got[0].FileHash == songs[0].FileHash {
		t.Fatalf("B has %+v, A has %+v", got, want)
	}
	data, err := os.ReadFile(filepath.Join(b.root, "One", "notes.chart"))
	if err != nil || !strings.Contains(string(data), "[EasySingle]") {
		t.Errorf("B's chart: %v\n%s", err, data)
	}
	b.want("One")
	// B has what it needs to list the song's chart, and nothing left to generate.
	if got[0].DurationMS != 201000 || !strings.Contains(got[0].ChartTags, `"guitar":4`) {
		t.Errorf("B's metadata: %d %q", got[0].DurationMS, got[0].ChartTags)
	}
	survey, err := downcharter.Survey(filepath.Join(b.root, "One"))
	if err != nil || survey.Generatable || len(survey.Parts) != 1 || len(survey.Parts[0].Levels) != 4 {
		t.Errorf("B's chart survey: %+v, %v", survey, err)
	}
	a.sync() // the older copy must not come back
	a.want("One")
}
