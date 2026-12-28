package downcharter

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// chartDoc is a parsed notes.chart that can splice in generated sections.
type chartDoc struct {
	data     []byte
	tm       *timeMap
	sections []section
	inst     [2]chart
	extra    [2][4][]chartLine // S and E lines per section
}

func parseChart(data []byte, _ options) (*chartDoc, error) {
	sections, err := splitSections(data)
	if err != nil {
		return nil, err
	}
	d := &chartDoc{data: data, sections: sections}
	res := int64(192)
	var tempos []tempo
	var sigs []signature
	seen := map[string]bool{}
	for _, s := range sections {
		switch s.name {
		case "Song":
			for _, line := range s.lines {
				k, v, _ := strings.Cut(line, "=")
				if strings.TrimSpace(k) == "Resolution" {
					if res, err = strconv.ParseInt(strings.TrimSpace(v), 10, 64); err != nil {
						return nil, fmt.Errorf("bad resolution %q", v)
					}
				}
			}
		case "SyncTrack":
			for _, raw := range s.lines {
				l, err := parseLine(raw)
				if err != nil {
					return nil, err
				}
				if l.code != "B" && l.code != "TS" {
					continue
				}
				v, err := l.numbers(1)
				if err != nil {
					return nil, err
				}
				if l.code == "B" {
					if v[0] < 100 {
						return nil, fmt.Errorf("bad tempo %q", raw)
					}
					tempos = append(tempos, tempo{tick: l.tick, num: 60_000_000_000, den: v[0]})
					continue
				}
				exp := int64(2)
				if len(v) > 1 {
					exp = v[1]
				}
				if exp > 7 {
					return nil, fmt.Errorf("bad time signature %q", raw)
				}
				sigs = append(sigs, signature{tick: l.tick, num: v[0], den: 1 << exp})
			}
		}
		for inst := range d.inst {
			for l := Expert; l <= Easy; l++ {
				if s.name != l.String()+chartSuffixes[inst] {
					continue
				}
				if seen[s.name] {
					return nil, fmt.Errorf("%w: section %q appears twice", ErrUnsupported, s.name)
				}
				seen[s.name] = true
				ev, star, extra, err := chartEvents(s.lines)
				if err != nil {
					return nil, err
				}
				d.inst[inst].levels[l], d.extra[inst][l] = ev, extra
				// Expert comes first in the fallback order, so it wins.
				if l == Expert || l == Hard && len(d.inst[inst].levels[Expert]) == 0 {
					d.inst[inst].star = star
				}
			}
		}
	}
	d.tm, err = newTimeMap(res, tempos, sigs, tempo{num: 60_000_000_000, den: 120_000})
	if err != nil {
		return nil, err
	}
	// The Star Power of the source section counts, whatever the section order.
	for inst := range d.inst {
		if src, ok := d.inst[inst].source(); ok {
			d.inst[inst].star = starOf(d.extra[inst][src])
		}
	}
	return d, nil
}

func starOf(lines []chartLine) []span {
	var out []span
	for _, l := range lines {
		if v, err := l.numbers(2); l.code == "S" && err == nil && v[0] == 2 {
			out = append(out, span{l.tick, l.tick + v[1]})
		}
	}
	return out
}

func (d *chartDoc) charts() (*timeMap, *[2]chart) { return d.tm, &d.inst }

func (d *chartDoc) warnings() []string { return nil }

func (d *chartDoc) eol() string {
	if bytes.Contains(d.data, []byte("\r\n")) {
		return "\r\n"
	}
	return "\n"
}

// build renders one section: generated notes plus the source's S and E lines.
func (d *chartDoc) build(name string, notes []genNote, extra []chartLine) []byte {
	type line struct {
		tick int64
		text string
	}
	var lines []line
	for _, l := range extra {
		lines = append(lines, line{l.tick, l.raw})
	}
	for _, n := range notes {
		add := func(typ int, length int64) {
			lines = append(lines, line{n.tick, fmt.Sprintf("%d = N %d %d", n.tick, typ, length)})
		}
		if n.mask == openNote {
			add(7, n.length)
		}
		for f := range 5 {
			if n.mask&(1<<f) != 0 {
				add(f, n.length)
			}
		}
		if n.force {
			add(5, 0)
		}
	}
	slices.SortStableFunc(lines, func(a, b line) int { return cmp.Compare(a.tick, b.tick) })
	eol := d.eol()
	var b strings.Builder
	b.WriteString("[" + name + "]" + eol + "{" + eol)
	for _, l := range lines {
		b.WriteString("  " + l.text + eol)
	}
	b.WriteString("}" + eol)
	return []byte(b.String())
}

// render splices the generated levels: an empty section is replaced in place,
// a new one is appended. Every other byte is kept.
func (d *chartDoc) render(gen [2]map[Level][]genNote) ([]byte, error) {
	var appended []byte
	replace := map[int][]byte{} // section index
	for inst := range gen {
		source, _ := d.inst[inst].source()
		for l := Hard; l <= Easy; l++ {
			notes, ok := gen[inst][l]
			if !ok {
				continue
			}
			name := l.String() + chartSuffixes[inst]
			block := d.build(name, notes, d.extra[inst][source])
			if i := slices.IndexFunc(d.sections, func(s section) bool { return s.name == name }); i >= 0 {
				replace[i] = block
			} else {
				appended = append(appended, block...)
			}
		}
	}
	var out []byte
	pos := 0
	for i, s := range d.sections {
		if block, ok := replace[i]; ok {
			// Keep a BOM that precedes the first section.
			start := s.start + len(d.data[s.start:s.end]) - len(bytes.TrimPrefix(d.data[s.start:s.end], utf8BOM))
			out = append(append(out, d.data[pos:start]...), block...)
			pos = s.end
		}
	}
	out = append(out, d.data[pos:]...)
	if len(appended) > 0 && len(out) > 0 && out[len(out)-1] != '\n' {
		out = append(out, d.eol()...)
	}
	return append(out, appended...), nil
}
