package server

import (
	"cmp"
	"encoding/json"
	"slices"

	"serverus/internal/db"
	"serverus/internal/scores"
)

// lineupKey names one game on one device.
func lineupKey(device, match string) string { return device + "\x00" + match }

// lineups gathers the players of each of YARG's games from the history, which
// has a row for each, read here or merged from a peer. keys are the devices of
// the plays. Rows from before v1.6 name no game and are left out.
func lineups(plays []db.Play, keys []string) map[string][]scores.Score {
	found := map[string][]scores.Score{}
	for i, p := range plays {
		var run scores.Score
		if p.SourceGame != scores.YARG || json.Unmarshal([]byte(p.Score), &run) != nil || run.Match == "" {
			continue
		}
		run.SourceGame = p.SourceGame
		key := lineupKey(keys[i], run.Match)
		found[key] = append(found[key], run)
	}
	for _, players := range found {
		slices.SortStableFunc(players, func(a, b scores.Score) int {
			return cmp.Or(b.Score-a.Score, cmp.Compare(a.Player, b.Player), a.InstrumentID-b.InstrumentID)
		})
	}
	return found
}
