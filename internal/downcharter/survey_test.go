package downcharter

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
)

// expertOnly is a chart with Expert guitar, and drums on two difficulties.
func expertOnly() []byte {
	var b strings.Builder
	b.WriteString("[Song]\n{\n  Resolution = 192\n}\n[ExpertSingle]\n{\n")
	for i := range 64 {
		fmt.Fprintf(&b, "  %d = N %d 0\n", i*96, i%5)
	}
	b.WriteString("}\n[ExpertDrums]\n{\n  0 = N 32 0\n}\n[EasyDrums]\n{\n  0 = N 0 0\n}\n")
	// Only flags and Star Power: nothing to play.
	b.WriteString("[HardKeyboard]\n{\n  0 = N 5 0\n  0 = S 2 10\n}\n")
	return []byte(b.String())
}

func writeSong(t *testing.T, files map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// described renders an overview as "guitar:EHMX drums:XE +".
func described(t *testing.T, path string) string {
	t.Helper()
	got, err := Survey(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range got.Parts {
		levels := ""
		for _, l := range p.Levels {
			levels += map[Level]string{Expert: "X", Hard: "H", Medium: "M", Easy: "E"}[l]
		}
		out = append(out, p.Name+":"+levels)
	}
	if got.Generatable {
		out = append(out, "+")
	}
	return strings.Join(out, " ")
}

// generateAll commits everything the generator can add.
func generateAll(t *testing.T, path string) {
	t.Helper()
	result, err := Generate(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	staged, err := result.Stage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := staged.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestSurveyChart(t *testing.T) {
	folder := writeSong(t, map[string][]byte{"notes.chart": expertOnly()})
	if got := described(t, folder); got != "guitar:X drums:XE +" {
		t.Errorf("folder: %q", got)
	}
	generateAll(t, folder)
	// Drums stay as they are: the generator only writes guitar and bass.
	if got := described(t, folder); got != "guitar:XHME drums:XE" {
		t.Errorf("generated: %q", got)
	}

	sng := filepath.Join(t.TempDir(), "song.sng")
	data := sngData(map[string]string{"name": "Song"}, []string{"notes.chart"}, [][]byte{expertOnly()})
	if err := os.WriteFile(sng, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := described(t, sng); got != "guitar:X drums:XE +" {
		t.Errorf(".sng: %q", got)
	}
	generateAll(t, sng)
	if got := described(t, sng); got != "guitar:XHME drums:XE" {
		t.Errorf("generated .sng: %q", got)
	}
}

// What the generator refuses is listed, but never offered.
func TestSurveyUnsupported(t *testing.T) {
	padded := filepath.Join(t.TempDir(), "song.sng")
	data := sngData(nil, []string{"notes.chart"}, [][]byte{expertOnly()})
	if err := os.WriteFile(padded, append(data, 0, 0, 0, 0), 0o644); err != nil {
		t.Fatal(err)
	}
	units := utf16.Encode([]rune("\ufeff" + string(expertOnly())))
	wide := make([]byte, 0, 2*len(units))
	for _, u := range units {
		wide = append(wide, byte(u), byte(u>>8))
	}
	twice := append(expertOnly(), "[ExpertSingle]\n{\n}\n"...)
	for name, path := range map[string]string{
		"padded .sng": padded,
		"UTF-16":      writeSong(t, map[string][]byte{"notes.chart": wide}),
		"duplicate":   writeSong(t, map[string][]byte{"notes.chart": twice}),
	} {
		if got := described(t, path); got != "guitar:X drums:XE" {
			t.Errorf("%s: %q", name, got)
		}
		if result, err := Generate(path, nil); err == nil {
			t.Errorf("%s: the generator accepts it: %+v", name, result)
		}
	}
	drums := writeSong(t, map[string][]byte{"notes.chart": []byte("[ExpertDrums]\n{\n  0 = N 1 0\n}\n")})
	if got := described(t, drums); got != "drums:X" {
		t.Errorf("drums only: %q", got)
	}
	if _, err := Survey(writeSong(t, map[string][]byte{"song.ini": []byte("name=x")})); err == nil {
		t.Error("a song with no notes has nothing to survey")
	}
}

func TestSurveyMIDI(t *testing.T) {
	folder := writeSong(t, map[string][]byte{"notes.mid": midiFixture(false)})
	if got := described(t, folder); got != "guitar:X vocals: +" {
		t.Errorf("midi: %q", got)
	}
	generateAll(t, folder)
	if got := described(t, folder); got != "guitar:XHME vocals:" {
		t.Errorf("generated midi: %q", got)
	}
	result, err := Generate(folder, nil)
	if err != nil || len(result.Changes) != 0 || slices.Contains(partNames, "") {
		t.Errorf("nothing should be left: %+v, %v", result, err)
	}
}
