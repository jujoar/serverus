package downcharter

import (
	"bytes"
	"slices"
	"testing"
)

func mustRewrite(t *testing.T, name string, data []byte, want []Level) []byte {
	t.Helper()
	out, counts, err := rewrite(name, data, options{cutoff: -1}, want)
	if err != nil || out == nil || len(counts) == 0 {
		t.Fatalf("rewrite: %v (counts %v)", err, counts)
	}
	again, _, err := rewrite(name, data, options{cutoff: -1}, want)
	if err != nil || !bytes.Equal(out, again) {
		t.Fatalf("output is not deterministic: %v", err)
	}
	if second, _, err := rewrite(name, out, options{cutoff: -1}, want); err != nil || second != nil {
		t.Fatalf("second run still writes: %v", err)
	}
	return out
}

func TestChartLossless(t *testing.T) {
	in := chartFixture()
	out := mustRewrite(t, "notes.chart", in, nil)

	before, _ := splitSections(in)
	after, err := splitSections(out)
	if err != nil {
		t.Fatal(err)
	}
	// Removing the new sections and restoring the replaced one gives the input.
	restored := bytes.Clone(out)
	for i := len(after) - 1; i >= 0; i-- {
		s := after[i]
		old := slices.IndexFunc(before, func(b section) bool { return b.name == s.name })
		var original []byte
		if old >= 0 {
			original = in[before[old].start:before[old].end]
		}
		if old < 0 || !bytes.Equal(original, out[s.start:s.end]) {
			restored = slices.Replace(restored, s.start, s.end, original...)
		}
	}
	if !bytes.Equal(restored, in) {
		t.Fatal("bytes outside the generated sections changed")
	}

	doc, _ := parseChart(out, options{})
	g, b := doc.inst[Guitar], doc.inst[Bass]
	if len(g.levels[Hard]) != 2 || len(g.levels[Medium]) == 0 || len(g.levels[Easy]) == 0 || len(b.levels[Easy]) == 0 {
		t.Fatalf("levels: guitar %d/%d/%d", len(g.levels[Hard]), len(g.levels[Medium]), len(g.levels[Easy]))
	}
	if len(starOf(doc.extra[Guitar][Easy])) != 1 || len(doc.extra[Guitar][Easy]) != 3 {
		t.Errorf("Easy did not copy the S and E lines: %v", doc.extra[Guitar][Easy])
	}
	if bytes.Contains(bytes.ReplaceAll(out, []byte("\r\n"), nil), []byte("\n")) {
		t.Error("mixed line endings")
	}

	// Only the chosen level is written.
	one := mustRewrite(t, "notes.chart", in, []Level{Easy})
	if bytes.Contains(one, []byte("[HardDoubleBass]")) || !bytes.Contains(one, []byte("[EasyDoubleBass]")) {
		t.Error("level selection ignored")
	}
}

// generatedEvent reports whether an event belongs to a written level.
func generatedEvent(e midiEvent) bool {
	if pitch, _, ok := e.noteEdge(); ok {
		return pitch >= 59 && pitch <= 90
	}
	diff, _, _, ok := phaseShift(e)
	return ok && diff < 3
}

// normal is a tick and the event with its status byte spelled out.
func normal(e midiEvent) string {
	raw := e.raw
	if e.running {
		raw = append([]byte{e.status}, raw...)
	}
	return string(appendVLQ(nil, e.tick)) + "|" + string(raw)
}

func TestMIDILossless(t *testing.T) {
	for _, enhanced := range []bool{true, false} {
		in := midiFixture(enhanced)
		out := mustRewrite(t, "notes.mid", in, nil)
		a, _ := readMIDI(in)
		b, err := readMIDI(out)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range []int{0, 1, 3} { // header, tempo, vocals
			if !bytes.Equal(a.chunks[i].raw, b.chunks[i].raw) {
				t.Errorf("chunk %d changed", i)
			}
		}
		kept := func(events []midiEvent) (s []string) {
			for _, e := range events {
				// The stray Easy force marker (65) goes; hand position 59 stays.
				pitch, _, note := e.noteEdge()
				if isEndOfTrack(e) || note && pitch == 65 || generatedEvent(e) && !(note && pitch == 59) {
					continue
				}
				s = append(s, normal(e))
			}
			return s
		}
		if x, y := kept(a.chunks[2].events), kept(b.chunks[2].events); !slices.Equal(x, y) {
			t.Errorf("enhanced=%v: original events changed: %d vs %d", enhanced, len(x), len(y))
		}

		doc, _ := parseMIDI(out, options{cutoff: -1})
		hard := doc.inst[Guitar].levels[Hard]
		if last := hard[len(hard)-1]; last.mask != openNote {
			t.Errorf("enhanced=%v: Hard lost the open note: %b", enhanced, last.mask)
		}
		var usedNote, usedSysex bool
		for _, e := range b.chunks[2].events {
			if pitch, on, ok := e.noteEdge(); ok && on && pitch == 83 {
				usedNote = true
			}
			if diff, _, _, ok := phaseShift(e); ok && diff == sysexByte(Hard) {
				usedSysex = true
			}
		}
		if usedNote != enhanced || usedSysex == enhanced {
			t.Errorf("enhanced=%v: open written as note=%v sysex=%v", enhanced, usedNote, usedSysex)
		}
	}
}

func TestOptions(t *testing.T) {
	o := readOptions(parseTags([]byte("[song]\r\nHOPO_Frequency = 100\r\nsustain_cutoff_threshold=0\r\nmultiplier_note=103\r\n")))
	if o.hopo != 100 || o.cutoff != 0 || o.starNote != 103 {
		t.Errorf("options %+v", o)
	}
	if got := hopoThreshold(480, true, readOptions(nil)); got != 161 {
		t.Errorf("mid threshold %d", got)
	}
	if got := hopoThreshold(192, false, readOptions(nil)); got != 65 {
		t.Errorf("chart threshold %d", got)
	}
}

func FuzzChart(f *testing.F) {
	f.Add(chartFixture())
	f.Fuzz(func(t *testing.T, data []byte) { rewrite("notes.chart", data, options{cutoff: -1}, nil) })
}

func FuzzMIDI(f *testing.F) {
	f.Add(midiFixture(true))
	f.Add(midiFixture(false))
	f.Fuzz(func(t *testing.T, data []byte) { rewrite("notes.mid", data, options{cutoff: -1}, nil) })
}

func FuzzSng(f *testing.F) {
	f.Add(sngData(map[string]string{"name": "x"}, []string{"notes.mid"}, [][]byte{midiFixture(true)}))
	f.Fuzz(func(t *testing.T, data []byte) {
		if pkg, err := openSng(bytes.NewReader(data), int64(len(data))); err == nil {
			var w bytes.Buffer
			if err := pkg.repack(&w, nil); err != nil || !bytes.Equal(w.Bytes(), data) {
				t.Fatalf("identity repack changed bytes: %v", err)
			}
		}
	})
}
