package downcharter

// InstrumentReport lists the difficulties of one instrument in one notes file.
type InstrumentReport struct {
	Instrument Instrument `json:"instrument"`
	Authored   []Level    `json:"authored"`
	Missing    []Level    `json:"missing"`          // the levels that can be generated
	Source     *Level     `json:"source,omitempty"` // nil if neither Expert nor Hard exists
}

// FileReport describes one notes file.
type FileReport struct {
	Name        string             `json:"name"` // notes.chart or notes.mid
	Instruments []InstrumentReport `json:"instruments"`
	Warnings    []string           `json:"warnings,omitempty"`
}

// Report is the result of Inspect.
type Report struct {
	Kind  string       `json:"kind"` // KindFolder or KindSng
	Files []FileReport `json:"files"`
}

// Inspect reports which difficulties a song has and which can be generated.
// It only reads.
func Inspect(songPath string) (*Report, error) {
	src, err := load(songPath)
	if err != nil {
		return nil, err
	}
	r := &Report{Kind: src.kind}
	for _, f := range src.files {
		doc, err := parseNotes(f.name, f.data, src.opts)
		if err != nil {
			return nil, err
		}
		file := FileReport{Name: f.name, Warnings: doc.warnings()}
		_, charts := doc.charts()
		for inst := range charts {
			ir := InstrumentReport{Instrument: Instrument(inst), Authored: []Level{}, Missing: []Level{}}
			for l := Expert; l <= Easy; l++ {
				if len(charts[inst].levels[l]) > 0 {
					ir.Authored = append(ir.Authored, l)
				}
			}
			ir.Missing = append(ir.Missing, charts[inst].missing()...)
			if s, ok := charts[inst].source(); ok {
				ir.Source = &s
			}
			file.Instruments = append(file.Instruments, ir)
		}
		r.Files = append(r.Files, file)
	}
	return r, nil
}
