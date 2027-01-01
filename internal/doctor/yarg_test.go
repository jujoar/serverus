package doctor

import (
	"context"
	"slices"
	"testing"
)

// YARG reads notes.midi and UltraStar's notes.txt, so they are not missing notes.
func TestYargChartsAreCharts(t *testing.T) {
	midi := "MThd\x00\x00\x00\x06\x00\x01\x00\x01\x01\xe0MTrk\x00\x00\x00\x18\x00\xff\x03\x0bPART GUITAR\x00\x90\x60\x64\x00\xff\x2f\x00"
	ultra := "#TITLE:Song\r\n#ARTIST:A\r\n#BPM:120,5\r\n: 0 4 60 La\r\nE\r\n"
	root := lib(t, map[string]string{
		"Midi/song.ini": ini("Midi", "A"), "Midi/notes.midi": midi, "Midi/song.ogg": "a",
		"Ultra/song.ini": ini("Ultra", "A"), "Ultra/Notes.TXT": "\ufeff" + ultra, "Ultra/song.ogg": "a",
		// Any other notes.txt is no chart, and a folder with just one is no song.
		"Readme/song.ini": ini("Readme", "A"), "Readme/notes.txt": "charted by me", "Readme/song.ogg": "a",
		"docs/notes.txt": ultra,
		// Without a song.ini, notes.midi is a song that lacks one.
		"Loose/notes.midi": midi,
	})
	report, err := Scan(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, s := range report.Broken {
		got[s.Path] = s.Reasons
	}
	want := map[string][]string{"Readme": {MissingNotes}, "Loose": {MissingIni, MissingAudio}}
	if len(got) != len(want) || report.Checked != 4 {
		t.Fatalf("broken %v of %d", got, report.Checked)
	}
	for path, reasons := range want {
		if !slices.Equal(got[path], reasons) {
			t.Errorf("%s: %v, want %v", path, got[path], reasons)
		}
	}
}
