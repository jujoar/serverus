package downcharter

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"

	"serverus/internal/sng"
)

// Fixtures are synthetic; no third-party charts are committed.

// chartFixture has a BOM, CRLF, an unknown section, an authored Hard guitar,
// an empty Medium section and an Expert bass.
func chartFixture() []byte {
	var expert strings.Builder
	for i := range 200 {
		fmt.Fprintf(&expert, "  %d = N %d %d\n", i*96, i%5, 0)
	}
	s := "\ufeff[Song]\n{\n  Resolution = 192\n  Name = \"x\"\n}\n" +
		"[SyncTrack]\n{\n  0 = TS 4\n  0 = B 120000\n}\n" +
		"[Events]\n{\n  0 = E \"section Intro\"\n}\n" +
		"[ExpertSingle]\n{\n" + expert.String() + "  0 = S 2 768\n  96 = E solo\n  960 = E soloend\n}\n" +
		"[HardSingle]\n{\n  0 = N 0 0\n  768 = N 1 0\n}\n" +
		"[MediumSingle]\n{\n  0 = S 2 10\n}\n" +
		"[ExpertDoubleBass]\n{\n  0 = N 0 500\n  768 = N 7 0\n}\n" +
		"[ExpertDrums]\n{\n  0 = N 32 0\n}\n"
	return []byte(strings.ReplaceAll(s, "\n", "\r\n"))
}

type tickEvent struct {
	tick int64
	b    []byte
}

func text(typ byte, s string) []byte { return append([]byte{0xff, typ, byte(len(s))}, s...) }

func noteEvents(pitch int, from, to int64) []tickEvent {
	return []tickEvent{{from, []byte{0x90, byte(pitch), 100}}, {to, []byte{0x80, byte(pitch), 0}}}
}

// midiTrack builds a chunk, using running status wherever it can.
func midiTrack(events []tickEvent) []byte {
	slices.SortStableFunc(events, func(a, b tickEvent) int { return cmp.Compare(a.tick, b.tick) })
	var body []byte
	var last int64
	var status byte
	for _, e := range events {
		body = appendVLQ(body, e.tick-last)
		last = e.tick
		b := e.b
		if b[0] < 0xf0 {
			if b[0] == status {
				b = b[1:]
			} else {
				status = b[0]
			}
		}
		body = append(body, b...)
	}
	body = append(body, 0, 0xff, 0x2f, 0)
	return append(binary.BigEndian.AppendUint32([]byte("MTrk"), uint32(len(body))), body...)
}

func midiData(tracks ...[]byte) []byte {
	out := []byte{'M', 'T', 'h', 'd', 0, 0, 0, 6, 0, 1, 0, byte(len(tracks)), 1, 0xe0} // 480 PPQ
	for _, t := range tracks {
		out = append(out, t...)
	}
	return out
}

func sysexEvent(diff, kind, on byte) []byte {
	return []byte{0xf0, 8, 'P', 'S', 0, 0, diff, kind, on, 0xf7}
}

// midiFixture is an Expert guitar with opens, animations, a hand position on
// note 59, a stray Easy force marker and a vocals track.
func midiFixture(enhanced bool) []byte {
	guitar := []tickEvent{{0, text(3, "PART GUITAR")}}
	if enhanced {
		guitar = append(guitar, tickEvent{0, text(1, "[ENHANCED_OPENS]")})
	}
	for i := range 160 {
		at := int64(i * 240)
		guitar = append(guitar, noteEvents(96+i%5, at, at+60)...)
		if i%8 == 0 {
			guitar = append(guitar, noteEvents(40, at, at+60)...)
		}
	}
	open := int64(160 * 240)
	if enhanced {
		guitar = append(guitar, noteEvents(95, open+960, open+1000)...)
	} else {
		guitar = append(guitar, noteEvents(59, 0, 480)...)
		guitar = append(guitar, noteEvents(96, open+960, open+1000)...)
		guitar = append(guitar, tickEvent{open + 960, sysexEvent(3, 1, 1)}, tickEvent{open + 1000, sysexEvent(3, 1, 0)})
	}
	guitar = append(guitar, noteEvents(65, 0, 240)...)
	guitar = append(guitar, noteEvents(116, 0, 1920)...)
	tempoTrack := midiTrack([]tickEvent{{0, []byte{0xff, 0x51, 3, 0x07, 0xa1, 0x20}}, {0, []byte{0xff, 0x58, 4, 4, 2, 24, 8}}})
	vocals := midiTrack(append([]tickEvent{{0, text(3, "PART VOCALS")}}, noteEvents(60, 0, 480)...))
	return midiData(tempoTrack, midiTrack(guitar), vocals)
}

// sngData packs files into a .sng with a fixed mask.
func sngData(meta map[string]string, names []string, files [][]byte) []byte {
	le := binary.LittleEndian
	var mask [16]byte
	for i := range mask {
		mask[i] = byte(i*37 + 5)
	}
	var pairs []byte
	keys := make([]string, 0, len(meta))
	for k := range meta {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		for _, s := range []string{k, meta[k]} {
			pairs = append(le.AppendUint32(pairs, uint32(len(s))), s...)
		}
	}
	out := le.AppendUint32([]byte("SNGPKG"), sng.Version)
	out = append(out, mask[:]...)
	out = le.AppendUint64(out, uint64(len(pairs)+8))
	out = append(le.AppendUint64(out, uint64(len(keys))), pairs...)

	indexLen := 8
	for _, n := range names {
		indexLen += 1 + len(n) + 16
	}
	out = le.AppendUint64(out, uint64(indexLen))
	out = le.AppendUint64(out, uint64(len(names)))
	offset := len(out) + indexLen - 8 + 8
	total := 0
	for i, n := range names {
		out = append(append(out, byte(len(n))), n...)
		out = le.AppendUint64(out, uint64(len(files[i])))
		out = le.AppendUint64(out, uint64(offset))
		offset += len(files[i])
		total += len(files[i])
	}
	out = le.AppendUint64(out, uint64(total))
	key := sng.Key(mask)
	for _, data := range files {
		masked := slices.Clone(data)
		key.XOR(masked, 0)
		out = append(out, masked...)
	}
	return out
}
