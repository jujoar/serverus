package providers

import (
	"slices"
	"testing"
)

// chart is a result with one guitar part of the given rating and levels.
func chart(provider, title string, intensity int, levels ...string) SearchResult {
	var tracks []Track
	for _, l := range levels {
		tracks = append(tracks, Track{Difficulty: l})
	}
	return SearchResult{ProviderID: provider, Title: title, Artist: "Band", Charter: "Someone",
		Instruments: []Instrument{{Name: "guitar", Intensity: &intensity, Tracks: tracks}}}
}

func names(results []SearchResult) (out []string) {
	for _, r := range results {
		out = append(out, r.ProviderID+" "+r.Title)
	}
	return out
}

func TestMergeLeavesOutOnlyEqualCharts(t *testing.T) {
	first := []SearchResult{chart("enchor", "<b>One</b>", 4, "expert", "hard")}
	same := chart("rhythmverse", "one", 4, "hard", "expert")
	if got := Merge(first, []SearchResult{same}, "", false); len(got) != 1 || got[0].ProviderID != "enchor" || got[0].MatchKey == "" {
		t.Errorf("equal charts: %v", names(got))
	}
	noCharter, unrated, unknown := same, same, same
	noCharter.Charter = "Unknown Charter"
	unrated.Instruments = []Instrument{{Name: "guitar", Tracks: same.Instruments[0].Tracks}}
	unknown.Instruments = []Instrument{{Name: "guitar", Intensity: same.Instruments[0].Intensity}}
	extra := chart("rhythmverse", "one", 4, "hard", "expert")
	extra.Instruments = append(extra.Instruments, Instrument{Name: "vocals"})
	for name, other := range map[string]SearchResult{
		"another rating": chart("rhythmverse", "one", 5, "hard", "expert"),
		"expert only":    chart("rhythmverse", "one", 4, "expert"),
		"more levels":    chart("rhythmverse", "one", 4, "easy", "hard", "expert"),
		"more parts":     extra,
		"2x bass":        chart("rhythmverse", "one (2x Bass)", 4, "hard", "expert"),
		"no charter":     noCharter,
		"unrated":        unrated,
		"levels unknown": unknown,
	} {
		if got := Merge(slices.Clone(first), []SearchResult{other}, "", false); len(got) != 2 {
			t.Errorf("%s was merged away", name)
		}
	}
}

func TestMergeOrder(t *testing.T) {
	a := []SearchResult{chart("e", "b", 1, "expert"), chart("e", "d", 1, "expert")}
	b := []SearchResult{chart("r", "a", 1, "expert"), chart("r", "c", 1, "expert"), chart("r", "e", 1, "expert")}
	for name, c := range map[string]struct {
		sort       string
		descending bool
		a, b       []SearchResult
		want       []string
	}{
		"turns":      {"", false, a, b, []string{"e b", "r a", "e d", "r c", "r e"}},
		"by title":   {"title", false, a, b, []string{"r a", "e b", "r c", "e d", "r e"}},
		"descending": {"title", true, []SearchResult{a[1], a[0]}, []SearchResult{b[2], b[1], b[0]}, []string{"r e", "e d", "r c", "e b", "r a"}},
		"none first": {"title", false, nil, b, []string{"r a", "r c", "r e"}},
	} {
		if got := names(Merge(slices.Clone(c.a), slices.Clone(c.b), c.sort, c.descending)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}

func TestCleanTitle(t *testing.T) {
	for in, want := range map[string]string{
		"VOGUE (feat. Tame Impala & FKA Twigs)":           "VOGUE",
		"Go Easy (from GTAVI: The Album)":                 "Go Easy",
		"Flower (feat. SZA) [From GTAVI: Original Score]": "Flower",
		"Paranoid - 2009 Remaster":                        "Paranoid",
		"Creep - Radio Edit":                              "Creep",
		"Rein Me In (with Olivia Dean)":                   "Rein Me In",
		"(Don't Fear) The Reaper":                         "(Don't Fear) The Reaper",
		"Toxicity":                                        "Toxicity",
		"Run - Boy":                                       "Run - Boy",
		"(Remastered)":                                    "(Remastered)",
		"The Trooper (1998 Remastered Version) - Live at Donington": "The Trooper",
		"Stuck in the Middle With You":                              "Stuck in the Middle With You",
	} {
		if got := CleanTitle(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
