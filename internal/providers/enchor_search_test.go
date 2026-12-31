package providers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"testing"
	"time"
)

// sent is the request a search made, with its body as decoded JSON.
type sent struct {
	path string
	body map[string]any
}

// search runs q against a server that records the request and answers reply.
func runSearch(t *testing.T, q SearchQuery, status int, reply string) (sent, SearchPage, error) {
	t.Helper()
	var got sent
	p := testProvider(t, func(w http.ResponseWriter, r *http.Request) {
		got.path = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&got.body); err != nil {
			t.Error(err)
		}
		w.WriteHeader(status)
		io.WriteString(w, reply)
	})
	page, err := p.Search(context.Background(), q)
	return got, page, err
}

func wantSent(t *testing.T, got sent, path, body string) {
	t.Helper()
	var want map[string]any
	if err := json.Unmarshal([]byte(body), &want); err != nil {
		t.Fatal(err)
	}
	if got.path != path || !reflect.DeepEqual(got.body, want) {
		out, _ := json.Marshal(got.body)
		t.Errorf("sent %s %s\nwant %s %s", got.path, out, path, body)
	}
}

const common = `"per_page":25,"source":"api"`

func TestSearchDispatch(t *testing.T) {
	for name, tc := range map[string]struct {
		q          SearchQuery
		path, body string
	}{
		"keyword only": {SearchQuery{Keyword: " fire "}, "/v1/search",
			`{"search":"fire","page":1,` + common + `,"instrument":null,"difficulty":null,"drumType":null}`},
		"instrument, difficulty and sort keep the keyword": {
			SearchQuery{Keyword: "fire", Page: 3, Instrument: "bass", Difficulty: "easy", Sort: "modified", Descending: true}, "/v1/search",
			`{"search":"fire","page":3,` + common + `,"instrument":"bass","difficulty":"easy","drumType":null,"sort":{"type":"modifiedTime","direction":"desc"}}`},
		"no keyword means every chart": {SearchQuery{Instrument: "drums", Drums: "four_lane"}, "/v1/search",
			`{"search":"*","page":1,` + common + `,"instrument":"drums","difficulty":null,"drumType":"fourLane","drumsReviewed":false}`},
		"sort alone": {SearchQuery{Sort: "title"}, "/v1/search",
			`{"search":"*","page":1,` + common + `,"instrument":null,"difficulty":null,"drumType":null,"sort":{"type":"name","direction":"asc"}}`},
		"a feature needs the advanced search": {
			SearchQuery{Instrument: "guitar", Difficulty: "expert", Features: []string{"video_background", "lyrics", "solo_sections", "forced_notes", "tap_notes", "open_notes", "vocals"}}, "/v1/search/advanced",
			`{"page":1,` + common + `,"instrument":"guitar","difficulty":"expert","drumType":null,"hasVideoBackground":true,"hasLyrics":true,"hasSoloSections":true,"hasForcedNotes":true,"hasTapNotes":true,"hasOpenNotes":true,"hasVocals":true}`},
		"text filters and ranges": {
			SearchQuery{Page: 2, Title: TextFilter{Value: "One", Exact: true}, Artist: TextFilter{Value: " Metallica "}, Album: TextFilter{Value: "J"},
				Genre: TextFilter{Value: "Metal"}, Charter: TextFilter{Value: "H"}, MinLength: new(1.5), MaxLength: new(9.0),
				MinIntensity: new(0), MaxIntensity: new(6), MinYear: new(1980), MaxYear: new(1989)}, "/v1/search/advanced",
			`{"page":2,` + common + `,"instrument":null,"difficulty":null,"drumType":null,
			"name":{"value":"One","exact":true,"exclude":false},"artist":{"value":"Metallica","exact":false,"exclude":false},
			"album":{"value":"J","exact":false,"exclude":false},"genre":{"value":"Metal","exact":false,"exclude":false},
			"charter":{"value":"H","exact":false,"exclude":false},
			"minLength":1.5,"maxLength":9,"minIntensity":0,"maxIntensity":6,"minYear":1980,"maxYear":1989}`},
	} {
		t.Run(name, func(t *testing.T) {
			got, page, err := runSearch(t, tc.q, http.StatusCreated, `{"found":0,"data":[]}`)
			if err != nil || page.Keyword != "" || page.HasMore {
				t.Fatalf("%+v, %v", page, err)
			}
			wantSent(t, got, tc.path, tc.body)
		})
	}
}

// The advanced search takes no keyword, so it stands in for the title.
func TestSearchKeywordWithFilters(t *testing.T) {
	q := SearchQuery{Keyword: "fire", Features: []string{"lyrics"}}
	got, page, err := runSearch(t, q, 201, `{"data":[]}`)
	if err != nil || page.Keyword != "title" {
		t.Fatalf("%+v, %v", page, err)
	}
	wantSent(t, got, "/v1/search/advanced", `{"page":1,`+common+`,"instrument":null,"difficulty":null,"drumType":null,"hasLyrics":true,"name":{"value":"fire","exact":false,"exclude":false}}`)

	q.Title = TextFilter{Value: "One"}
	got, page, err = runSearch(t, q, 201, `{"data":[]}`)
	if err != nil || page.Keyword != "ignored" || got.body["search"] != nil || got.body["name"].(map[string]any)["value"] != "One" {
		t.Errorf("%+v, %+v, %v", got, page, err)
	}
}

func TestSearchPaging(t *testing.T) {
	reply := `{"found":51,"data":[{"md5":"` + testID + `","name":"Fire"}]}`
	for page, more := range map[int]bool{1: true, 2: true, 3: false} {
		got, res, err := runSearch(t, SearchQuery{Keyword: "x", Page: page}, 201, reply)
		if err != nil || res.HasMore != more || len(res.Results) != 1 || got.body["page"] != float64(page) {
			t.Errorf("page %d: more=%v, %v, sent %v", page, res.HasMore, err, got.body["page"])
		}
	}
	// Past the end there is nothing more, whatever the count says.
	if _, res, err := runSearch(t, SearchQuery{Keyword: "x", Page: 1}, 201, `{"found":99,"data":[]}`); err != nil || res.HasMore {
		t.Errorf("empty page: %+v, %v", res, err)
	}
}

func TestSearchErrors(t *testing.T) {
	q := SearchQuery{Features: []string{"lyrics"}}
	for status, want := range map[int]error{429: ErrSearchBusy, 503: ErrSearchBusy, 504: ErrSearchTimeout, 400: nil, 500: nil} {
		_, _, err := runSearch(t, q, status, `{"message":[]}`)
		if err == nil || (want != nil && !errors.Is(err, want)) {
			t.Errorf("HTTP %d: %v", status, err)
		}
		if want == nil && (errors.Is(err, ErrSearchBusy) || errors.Is(err, ErrSearchTimeout)) {
			t.Errorf("HTTP %d: %v", status, err)
		}
	}
	if _, _, err := runSearch(t, q, 201, `<html>`); err == nil {
		t.Error("want an error for a body that is not JSON")
	}

	release := make(chan struct{})
	p := testProvider(t, func(http.ResponseWriter, *http.Request) { <-release })
	defer close(release)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := p.Search(ctx, q); !errors.Is(err, ErrSearchTimeout) {
		t.Errorf("deadline: %v", err)
	}
}
