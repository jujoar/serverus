package downcharter

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// chartLine is a "tick = CODE values" line; raw is its text without the ending.
type chartLine struct {
	tick   int64
	code   string
	values []string
	raw    string
}

// section is a [Name] block and its byte span, closing line included.
type section struct {
	name       string
	start, end int
	lines      []string
}

var utf8BOM = []byte("\ufeff")

// splitSections locates every section without normalising any byte.
func splitSections(data []byte) ([]section, error) {
	if bytes.IndexByte(data, 0) >= 0 {
		return nil, fmt.Errorf("%w: UTF-16 or binary .chart", ErrUnsupported)
	}
	var out []section
	var cur section
	state := 0 // 0 outside, 1 after [Name], 2 inside braces
	for pos := 0; pos < len(data); {
		end := len(data)
		if i := bytes.IndexByte(data[pos:], '\n'); i >= 0 {
			end = pos + i + 1
		}
		line := strings.TrimSpace(string(bytes.TrimPrefix(data[pos:end], utf8BOM)))
		switch {
		case line == "":
		case state == 0 && strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]"):
			cur, state = section{name: line[1 : len(line)-1], start: pos}, 1
		case state == 1 && line == "{":
			state = 2
		case state == 2 && line == "}":
			cur.end, state = end, 0
			out = append(out, cur)
		case state == 2:
			cur.lines = append(cur.lines, line)
		default:
			return nil, fmt.Errorf("unexpected .chart line at byte %d", pos)
		}
		pos = end
	}
	if state != 0 {
		return nil, fmt.Errorf("unterminated .chart section %q", cur.name)
	}
	return out, nil
}

func parseLine(raw string) (chartLine, error) {
	left, right, ok := strings.Cut(raw, "=")
	f := strings.Fields(right)
	tick, err := strconv.ParseInt(strings.TrimSpace(left), 10, 64)
	if !ok || err != nil || len(f) == 0 || tick < 0 || tick > maxTick {
		return chartLine{}, fmt.Errorf("bad .chart line %q", raw)
	}
	return chartLine{tick: tick, code: f[0], values: f[1:], raw: raw}, nil
}

// numbers reads the integer values of a line, requiring at least n of them.
func (l chartLine) numbers(n int) ([]int64, error) {
	var out []int64
	for _, v := range l.values {
		x, err := strconv.ParseInt(v, 10, 64)
		if err != nil || x < 0 || x > 1<<40 {
			break
		}
		out = append(out, x)
	}
	if len(out) < n {
		return nil, fmt.Errorf("bad .chart line %q", l.raw)
	}
	return out, nil
}

// chartEvents groups the note lines of one section by tick.
func chartEvents(lines []string) (events []event, star []span, extra []chartLine, err error) {
	byTick := map[int64]*event{}
	for _, raw := range lines {
		l, err := parseLine(raw)
		if err != nil {
			return nil, nil, nil, err
		}
		if l.code == "S" || l.code == "E" {
			extra = append(extra, l)
		}
		if l.code != "N" && l.code != "S" {
			continue
		}
		v, err := l.numbers(2)
		if err != nil || v[1] > maxTick {
			return nil, nil, nil, fmt.Errorf("bad .chart line %q", raw)
		}
		if l.code == "S" {
			if v[0] == 2 {
				star = append(star, span{l.tick, l.tick + v[1]})
			}
			continue
		}
		e := byTick[l.tick]
		if e == nil {
			e = &event{tick: l.tick}
			byTick[l.tick] = e
		}
		switch {
		case v[0] <= 4:
			e.mask |= 1 << v[0]
			e.length = max(e.length, v[1])
		case v[0] == 5:
			e.flip = true
		case v[0] == 6:
			e.tap = true
		case v[0] == 7:
			e.mask |= openNote
			e.length = max(e.length, v[1])
		}
	}
	for _, e := range byTick {
		if e.mask != 0 {
			events = append(events, *e)
		}
	}
	slices.SortFunc(events, func(a, b event) int { return cmp.Compare(a.tick, b.tick) })
	return events, star, extra, nil
}
