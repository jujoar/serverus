package providers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func ptr[T any](v T) *T { return &v }

// richSong is trimmed from a real enchor.us result, unused fields included.
const richSong = `{
	"md5":"` + testID + `","albumArtMd5":"748b973571659a5f8ac7e319ba7c1801","name":"Fire","artist":"A",
	"album":"B","genre":"Metal","year":"2006","charter":"C","chartHash":"x=","song_length":327000,
	"delay":882,"chart_offset":0,"hasVideoBackground":false,"pro_drums":true,
	"diff_guitar":6,"diff_bass":-1,"diff_drums":-1,"diff_drums_real":4,"diff_keys":null,"diff_vocals":2,
	"notesData":{"instruments":["drums","bass","guitar"],"drumType":1,"effectiveLength":200000.5,
		"hasSoloSections":true,"hasLyrics":true,"hasVocals":true,"hasForcedNotes":false,
		"hasTapNotes":null,"hasOpenNotes":true,"has2xKick":true,"chartIssues":[],
		"noteCounts":[
			{"instrument":"drums","difficulty":"expert","count":5000},
			{"instrument":"bass","difficulty":"expert","count":1},
			{"instrument":"guitar","difficulty":"easy","count":500},
			{"instrument":"guitar","difficulty":"expert","count":3000},
			{"instrument":"guitar","difficulty":"hard","count":0}],
		"maxNps":[
			{"instrument":"guitar","difficulty":"expert","nps":26,"time":1.5},
			{"instrument":"guitar","difficulty":"easy","nps":null,"time":0},
			{"instrument":"drums","difficulty":"expert","nps":31.5,"time":9}]}}`

func search(t *testing.T, song string) SearchResult {
	t.Helper()
	p := testProvider(t, func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"data":[`+song+`]}`)
	})
	p.FilesBaseURL = "https://files.example"
	page, err := p.Search(context.Background(), SearchQuery{Keyword: "fire"})
	if err != nil || len(page.Results) != 1 {
		t.Fatalf("got %+v, %v", page, err)
	}
	return page.Results[0]
}

func TestSearchRichMetadata(t *testing.T) {
	got := search(t, richSong)
	if got.AlbumArtURL != "https://files.example/748b973571659a5f8ac7e319ba7c1801.jpg" {
		t.Errorf("art = %q", got.AlbumArtURL)
	}
	if got.DurationMS != 327000 || got.OffsetMS != 882 {
		t.Errorf("duration %d, offset %d", got.DurationMS, got.OffsetMS)
	}
	want := []Instrument{
		{Name: "guitar", Intensity: ptr(6), Tracks: []Track{
			{Difficulty: "expert", Notes: 3000, AvgNPS: ptr(15.0), MaxNPS: ptr(26.0)},
			{Difficulty: "easy", Notes: 500, AvgNPS: ptr(2.5)},
		}},
		{Name: "bass", Tracks: []Track{{Difficulty: "expert", Notes: 1}}},
		{Name: "drums", Intensity: ptr(4), Drums: "pro", Tracks: []Track{
			{Difficulty: "expert", Notes: 5000, AvgNPS: ptr(25.0), MaxNPS: ptr(31.5)},
		}},
		{Name: "vocals", Intensity: ptr(2)},
	}
	if !reflect.DeepEqual(got.Instruments, want) {
		gotJSON, _ := json.Marshal(got.Instruments)
		t.Errorf("instruments = %s", gotJSON)
	}
	wantFeatures := Features{SoloSections: ptr(true), Lyrics: ptr(true), ForcedNotes: ptr(false),
		OpenNotes: ptr(true), VideoBackground: ptr(false)}
	if !reflect.DeepEqual(got.Features, wantFeatures) {
		t.Errorf("features = %+v", got.Features)
	}
}

// Unknown values are left out of the JSON rather than sent as zero or false.
func TestSearchMissingMetadata(t *testing.T) {
	for name, song := range map[string]string{
		"absent": `{"md5":"` + testID + `","name":"Fire"}`,
		"null": `{"md5":"` + testID + `","name":"Fire","albumArtMd5":null,"year":null,"song_length":null,
			"delay":null,"chart_offset":null,"hasVideoBackground":null,"diff_guitar":null,"notesData":null}`,
		"bad art id": `{"md5":"` + testID + `","name":"Fire","albumArtMd5":"../x"}`,
	} {
		t.Run(name, func(t *testing.T) {
			body, err := json.Marshal(search(t, song))
			if err != nil {
				t.Fatal(err)
			}
			for _, key := range []string{"album_art_url", "duration_ms", "offset_ms", "instruments", "missing_difficulties"} {
				if strings.Contains(string(body), `"`+key+`"`) {
					t.Errorf("%s should be omitted: %s", key, body)
				}
			}
			if !strings.Contains(string(body), `"features":{}`) {
				t.Errorf("features should be empty: %s", body)
			}
		})
	}
}

func TestSearchResultJSON(t *testing.T) {
	body, err := json.Marshal(search(t, richSong))
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{
		`"offset_ms":882`,
		`{"name":"guitar","intensity":6,"tracks":[{"difficulty":"expert","notes":3000,"avg_nps":15,"max_nps":26}`,
		`{"name":"vocals","intensity":2}`,
		`"features":{"solo_sections":true,"lyrics":true,"forced_notes":false,"open_notes":true,"video_background":false}`,
	} {
		if !strings.Contains(string(body), part) {
			t.Errorf("missing %s in %s", part, body)
		}
	}
}

func TestOffsetMS(t *testing.T) {
	for name, tc := range map[string]struct {
		delay, chart *float64
		want         int
	}{
		"none":         {nil, nil, 0},
		"ini delay":    {ptr(882.0), ptr(2.0), 882},
		"chart offset": {ptr(0.0), ptr(2.4), 2400},
		"negative":     {ptr(-150.0), nil, -150},
	} {
		if got := offsetMS(tc.delay, tc.chart); got != tc.want {
			t.Errorf("%s: %d, want %d", name, got, tc.want)
		}
	}
}
