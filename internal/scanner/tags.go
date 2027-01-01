package scanner

import (
	"encoding/json"
	"strconv"
	"strings"

	"serverus/internal/db"
)

// The song.ini rating of each instrument, under the names the search sources
// use. The first of an instrument wins.
var ratingKeys = []struct{ key, instrument string }{
	{"diff_guitar", "guitar"}, {"diff_guitar_coop", "guitarcoop"}, {"diff_rhythm", "rhythm"},
	{"diff_bass", "bass"}, {"diff_drums", "drums"}, {"diff_drums_real", "drums"},
	{"diff_keys", "keys"}, {"diff_vocals", "vocals"}, {"diff_guitarghl", "guitarghl"},
	{"diff_guitar_coop_ghl", "guitarcoopghl"}, {"diff_rhythm_ghl", "rhythmghl"}, {"diff_bassghl", "bassghl"},
}

const (
	maxRating   = 99
	maxDuration = 24 * 60 * 60 * 1000 // ms; longer is a mistake
)

// duration is the song_length of the metadata in milliseconds, 0 if unset.
func duration(meta map[string]string) int64 {
	ms, err := strconv.ParseInt(strings.TrimSpace(meta["song_length"]), 10, 64)
	if err != nil || ms < 0 || ms > maxDuration {
		return 0
	}
	return ms
}

// chartTags keeps the chart ratings of the metadata, as JSON of db.ChartTags.
// A rating of -1, which means not charted, is left out.
func chartTags(meta map[string]string) string {
	tags := db.ChartTags{Intensity: map[string]int{}}
	for _, k := range ratingKeys {
		n, err := strconv.Atoi(strings.TrimSpace(meta[k.key]))
		if _, set := tags.Intensity[k.instrument]; !set && err == nil && n >= 0 && n <= maxRating {
			tags.Intensity[k.instrument] = n
		}
	}
	on := func(key string) bool {
		v := strings.TrimSpace(meta[key])
		return v == "1" || strings.EqualFold(v, "true")
	}
	switch {
	case on("five_lane_drums"):
		tags.Drums = "five_lane"
	case on("pro_drums"):
		tags.Drums = "pro"
	}
	if len(tags.Intensity) == 0 && tags.Drums == "" {
		return ""
	}
	data, err := json.Marshal(tags)
	if err != nil {
		return ""
	}
	return string(data)
}
