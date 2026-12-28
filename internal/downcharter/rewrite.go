package downcharter

import (
	"fmt"
	"slices"
	"strings"
)

// notesDoc is a parsed notes file of either format.
type notesDoc interface {
	charts() (*timeMap, *[2]chart)
	warnings() []string
	render(gen [2]map[Level][]genNote) ([]byte, error)
}

func isMIDI(name string) bool { return strings.EqualFold(name, "notes.mid") }

func parseNotes(name string, data []byte, o options) (notesDoc, error) {
	if len(data) > maxNotesSize {
		return nil, fmt.Errorf("%w: %s exceeds 16 MiB", ErrUnsupported, name)
	}
	var doc notesDoc
	var err error
	if isMIDI(name) {
		doc, err = parseMIDI(data, o)
	} else {
		doc, err = parseChart(data, o)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return doc, nil
}

// Count is the number of notes written for one instrument and level.
type Count struct {
	Instrument Instrument `json:"instrument"`
	Level      Level      `json:"level"`
	Notes      int        `json:"notes"`
}

// rewrite generates the wanted missing levels (all if want is nil) of one notes
// file. It returns nil data when there is nothing to write.
func rewrite(name string, data []byte, o options, want []Level) ([]byte, []Count, error) {
	doc, err := parseNotes(name, data, o)
	if err != nil {
		return nil, nil, err
	}
	tm, charts := doc.charts()
	for inst := range charts {
		if s, ok := charts[inst].source(); ok && len(charts[inst].levels[s]) > maxEvents {
			return nil, nil, fmt.Errorf("%w: %s has too many notes", ErrUnsupported, name)
		}
	}
	var gen [2]map[Level][]genNote
	var counts []Count
	for inst := range charts {
		missing := charts[inst].missing()
		if want != nil {
			missing = slices.DeleteFunc(missing, func(l Level) bool { return !slices.Contains(want, l) })
		}
		if len(missing) == 0 {
			continue
		}
		all := generate(tm, &charts[inst], isMIDI(name), o)
		gen[inst] = map[Level][]genNote{}
		for _, l := range missing {
			gen[inst][l] = all[l]
			counts = append(counts, Count{Instrument(inst), l, len(all[l])})
		}
	}
	if counts == nil {
		return nil, nil, nil
	}
	out, err := doc.render(gen)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", name, err)
	}
	if err := check(name, out, o, charts, gen); err != nil {
		return nil, nil, fmt.Errorf("%s: check failed: %w", name, err)
	}
	return out, counts, nil
}

// check re-parses the output: authored levels must be unchanged and every
// generated level must read back as planned.
func check(name string, out []byte, o options, before *[2]chart, gen [2]map[Level][]genNote) error {
	doc, err := parseNotes(name, out, o)
	if err != nil {
		return err
	}
	_, after := doc.charts()
	for inst := range before {
		for l := Expert; l <= Easy; l++ {
			got := after[inst].levels[l]
			notes, generated := gen[inst][l]
			if !generated {
				if !slices.Equal(got, before[inst].levels[l]) {
					return fmt.Errorf("%w: %s %s would change", ErrUnsupported, Instrument(inst), l)
				}
				continue
			}
			same := len(got) == len(notes) && len(notes) > 0
			for i := 0; same && i < len(notes); i++ {
				same = got[i].tick == notes[i].tick && got[i].mask == notes[i].mask
			}
			if !same {
				return fmt.Errorf("%w: %s %s does not read back as generated", ErrUnsupported, Instrument(inst), l)
			}
		}
	}
	return nil
}
