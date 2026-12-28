package downloader

import (
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"

	"serverus/internal/diskspace"
	"serverus/internal/downcharter"
	"serverus/internal/scanner"
)

// addDifficulties generates the missing difficulties of a just downloaded song,
// before it is indexed. It never fails the download: whatever happens, the song
// is whole, and the returned note says what was done.
func (w *Worker) addDifficulties(logger *slog.Logger, root, path string) (note string) {
	if w.Writable != nil && !w.Writable() {
		return "Kept the original chart: this node is read-only."
	}
	keep := func(err error) string {
		logger.Warn("downchart skipped", "path", path, "err", err)
		return "Kept the original chart: " + err.Error()
	}
	defer func() {
		if p := recover(); p != nil {
			note = keep(fmt.Errorf("downcharter panicked: %v", p))
		}
	}()
	defer scanner.Lock()() // or a running scan would hold the file open

	result, err := downcharter.Generate(path, nil)
	if err != nil {
		return keep(err)
	}
	if len(result.Changes) == 0 {
		return "No difficulties to generate."
	}
	info, err := os.Stat(path)
	if err != nil {
		return keep(err)
	}
	need := uint64(info.Size()) // a .sng is rewritten whole
	if info.IsDir() {
		need = 0
		for _, c := range result.Changes {
			need += uint64(len(c.Updated))
		}
	}
	if err := diskspace.CheckSpace(root, need); diskspace.IsDiskFull(err) {
		return keep(err)
	}
	staged, err := result.Stage(root)
	if err == nil {
		err = staged.Commit()
	}
	if err != nil {
		return keep(err)
	}
	return "Added difficulties: " + Summarize(result.Changes) + "."
}

// Summarize lists the generated difficulties, such as "guitar Hard, Easy; bass Easy".
func Summarize(changes []downcharter.Change) string {
	var byInstrument [2][]string
	for _, c := range changes {
		for _, n := range c.Counts {
			// A song may have both notes.chart and notes.mid.
			if !slices.Contains(byInstrument[n.Instrument], n.Level.String()) {
				byInstrument[n.Instrument] = append(byInstrument[n.Instrument], n.Level.String())
			}
		}
	}
	var parts []string
	for i, levels := range byInstrument {
		if len(levels) > 0 {
			parts = append(parts, downcharter.Instrument(i).String()+" "+strings.Join(levels, ", "))
		}
	}
	return strings.Join(parts, "; ")
}
