package syncer

import (
	"testing"

	"serverus/internal/db"
)

func TestUnhashedSongsAreNotOffered(t *testing.T) {
	got := AppendWire([]Song{}, []db.Song{{FilePath: "pending.sng"}, {FilePath: "ready.sng", FileHash: "h"}})
	if len(got) != 1 || got[0].Path != "ready.sng" {
		t.Fatalf("offered %+v", got)
	}
}
