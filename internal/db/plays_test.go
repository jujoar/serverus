package db

import "testing"

func TestPlaysAndSongDeletion(t *testing.T) {
	d, ctx := memory(t)
	err := d.UpsertSong(ctx, Song{GameID: "clone-hero", Title: "Canción", Artist: "Ángel",
		Charter: "Bob", FileType: "sng", FilePath: "a.sng", FileHash: "h"})
	if err != nil {
		t.Fatal(err)
	}

	song, ok, err := d.FindSongByMetadata(ctx, "clone-hero", " CANCIÓN ", "ángel", "BOB")
	if err != nil || !ok {
		t.Fatalf("find: %v, %v", ok, err)
	}
	if _, ok, _ := d.FindSongByMetadata(ctx, "clone-hero", "canción", "ángel", ""); !ok {
		t.Error("empty charter should match any")
	}
	for _, q := range [][3]string{{"canción", "ángel", "alice"}, {"canción", "other", ""}} {
		if _, ok, _ := d.FindSongByMetadata(ctx, "clone-hero", q[0], q[1], q[2]); ok {
			t.Errorf("unexpected match for %v", q)
		}
	}

	for _, p := range []Play{
		{SongID: song.ID, Title: "first", DeviceName: "pc"},
		{Title: "second", DeviceName: "deck"},
		{SongID: song.ID, Title: "third", DeviceName: "pc"},
	} {
		p.GameID = "clone-hero"
		if err := d.RecordPlay(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	all, err := d.ListPlaysByGame(ctx, "clone-hero", "", 0)
	if err != nil || len(all) != 3 || all[0].Title != "third" || all[0].SongID != song.ID ||
		all[1].SongID != 0 || all[0].PlayedAt.IsZero() {
		t.Errorf("all = %+v, %v", all, err)
	}
	if pc, _ := d.ListPlaysByGame(ctx, "clone-hero", "pc", 1); len(pc) != 1 || pc[0].Title != "third" {
		t.Errorf("pc = %+v", pc)
	}

	if _, ok, err := d.DeleteSong(ctx, "beat-saber", song.ID); ok || err != nil {
		t.Errorf("delete with wrong game: %v, %v", ok, err)
	}
	path, ok, err := d.DeleteSong(ctx, "clone-hero", song.ID)
	if err != nil || !ok || path != "a.sng" {
		t.Fatalf("delete = %q, %v, %v", path, ok, err)
	}
	after, err := d.ListPlaysByGame(ctx, "clone-hero", "", 0)
	if err != nil || len(after) != 3 || after[0].SongID != 0 || after[2].SongID != 0 {
		t.Errorf("history after delete = %+v, %v", after, err)
	}
}
