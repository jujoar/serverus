package scanner

import (
	"testing"
)

func TestChartTags(t *testing.T) {
	meta := map[string]string{
		"song_length": " 245000 ", "diff_guitar": "4", "diff_bass": "-1", "diff_drums_real": "3",
		"diff_keys": "x", "diff_rhythm": "0", "pro_drums": "True", "diff_vocals": "100",
	}
	want := `{"intensity":{"drums":3,"guitar":4,"rhythm":0},"drums":"pro"}`
	if got := chartTags(meta); got != want {
		t.Errorf("tags: %s", got)
	}
	if got := duration(meta); got != 245000 {
		t.Errorf("duration: %d", got)
	}
	// diff_drums wins over diff_drums_real.
	if got := chartTags(map[string]string{"diff_drums": "1", "diff_drums_real": "5", "five_lane_drums": "1"}); got != `{"intensity":{"drums":1},"drums":"five_lane"}` {
		t.Errorf("drums: %s", got)
	}
	for _, bad := range []string{"", "-5", "abc", "999999999999"} {
		if got := duration(map[string]string{"song_length": bad}); got != 0 {
			t.Errorf("duration %q: %d", bad, got)
		}
	}
	if got := chartTags(map[string]string{"name": "x"}); got != "" {
		t.Errorf("no tags: %q", got)
	}
}
