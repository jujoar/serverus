package server

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"serverus/internal/db"
	"serverus/internal/providers"
	"serverus/internal/visuals/sheets"
)

// The two views of the catalog.
const (
	viewVideos = "videos" // timecodes of song videos
	viewLinks  = "links"  // packs, highways, backgrounds and linked sheets
)

type catalogEntry struct {
	sheets.Item
	Sheet    string `json:"sheet"` // the name of the sheet it is from
	Host     string `json:"host"`
	HostName string `json:"host_name,omitempty"`
	Folder   bool   `json:"folder,omitempty"` // a shared folder
	// Song is the library song of a timecode, with its video if it has one.
	Song *manifestSong `json:"song,omitempty"`
	// CharterMatch: the song is by the charter the timecode was made for.
	// OtherChart: another entry is, so this one is likely not for this copy.
	CharterMatch bool `json:"charter_match,omitempty"`
	OtherChart   bool `json:"other_chart,omitempty"`

	songID int64
}

// catalogLibrary is the library as timecodes are matched against it.
func (s *server) catalogLibrary(ctx context.Context) (sheets.Library, []db.Song, error) {
	songs, err := s.store.ListSongsByGame(ctx, "clone-hero")
	if err != nil {
		return sheets.Library{}, nil, err
	}
	plainSongs(songs)
	matchable := make([]sheets.Song, len(songs))
	for i, song := range songs {
		matchable[i] = sheets.Song{ID: song.ID, Title: song.Title, Artist: song.Artist, Charter: song.Charter,
			Folder: song.FileType == "folder"}
	}
	return sheets.NewLibrary(matchable), songs, nil
}

// matches reports whether every word of the search is in one of the texts.
func matches(words []string, texts ...string) bool {
	all := providers.Fold(strings.Join(texts, " "))
	return !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(all, w) })
}

// listCatalog lists one page of a view. view is "videos" or "links"; q searches;
// owned=1 keeps the timecodes of songs in the library, target the links of one
// kind.
func (s *server) listCatalog(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	view := viewLinks
	if params.Get("view") == viewVideos {
		view = viewVideos
	}
	stored, err := s.store.CatalogItems(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	have, err := s.store.CatalogSheets(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	names, sheetViews := map[string]string{}, []catalogSheetView{}
	// An uploaded file, from before the built-in sheets, is not part of it.
	have = slices.DeleteFunc(have, func(c db.CatalogSheet) bool { return c.URL == "" })
	var updated time.Time
	for _, c := range have {
		names[c.ID] = c.Name
		builtin := builtinRank(c.ID) < len(builtinSheets)
		if c.RefreshedAt.After(updated) {
			updated = c.RefreshedAt
		}
		sheetViews = append(sheetViews, catalogSheetView{ID: c.ID, Name: c.Name, URL: c.URL,
			Layout: c.Layout, Items: c.Items, Builtin: builtin, RefreshedAt: c.RefreshedAt})
	}
	// Built-in sheets that were never read.
	unread := 0
	for _, b := range builtinSheets {
		if _, ok := names[b.id]; !ok {
			unread++
		}
	}
	stored = slices.DeleteFunc(stored, func(i db.CatalogItem) bool { _, ok := names[i.SheetID]; return !ok })
	slices.SortStableFunc(stored, func(a, b db.CatalogItem) int { return builtinRank(a.SheetID) - builtinRank(b.SheetID) })
	library, songs, err := s.catalogLibrary(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}

	words := strings.Fields(providers.Fold(params.Get("q")))
	target, ownedOnly := params.Get("target"), params.Get("owned") == "1"
	entries := []catalogEntry{}
	videos, links, owned := 0, 0, 0
	charted := map[int64]bool{} // songs with an entry by their own charter
	listed := map[string]bool{} // links, which sheets repeat from each other
	for _, row := range stored {
		e := catalogEntry{Sheet: names[row.SheetID]}
		if json.Unmarshal([]byte(row.Data), &e.Item) != nil {
			continue
		}
		if row.Kind == sheets.KindTimecode {
			videos++
			if song, charter, ok := library.Find(e.Artist, e.Title, e.Charter); ok {
				owned++
				e.songID, e.CharterMatch = song.ID, charter
				charted[song.ID] = charted[song.ID] || charter
			}
			if view != viewVideos || (ownedOnly && e.songID == 0) || !matches(words, e.Title, e.Artist, e.Charter) {
				continue
			}
		} else {
			key := linkKey(e.URL)
			if ref, ok := sheets.Source(e.URL); listed[key] || ok && names[ref.ID] != "" {
				continue // listed already, or a sheet the catalog has
			}
			listed[key] = true
			links++
			if view != viewLinks || (target != "" && e.Target != target) ||
				!matches(words, e.Title, e.Section, e.Credit, e.Notes, e.Tab) {
				continue
			}
		}
		entries = append(entries, e)
	}
	if view == viewVideos { // syncs of one song together, its charter's first
		rank := func(e catalogEntry) int {
			if e.CharterMatch {
				return 0
			}
			return 1
		}
		slices.SortStableFunc(entries, func(a, b catalogEntry) int {
			return cmp.Or(cmp.Compare(providers.Fold(a.Artist), providers.Fold(b.Artist)),
				cmp.Compare(providers.Fold(a.Title), providers.Fold(b.Title)), rank(a)-rank(b))
		})
	}

	size := defaultPageSize
	if n, err := strconv.Atoi(params.Get("page_size")); err == nil && slices.Contains(pageSizes, n) {
		size = n
	}
	total := len(entries)
	page, _ := strconv.Atoi(params.Get("page"))
	page = max(1, min(page, (total+size-1)/size))
	entries = entries[min((page-1)*size, total):min(page*size, total)]
	if err := s.describeEntries(r.Context(), entries, songs, charted); err != nil {
		internalError(w, err)
		return
	}
	answer := map[string]any{"sheets": sheetViews, "view": view, "items": entries, "unread": unread,
		"page": page, "page_size": size, "total": total, "videos": videos, "links": links, "owned": owned}
	if !updated.IsZero() {
		answer["updated_at"] = updated
	}
	writeJSON(w, http.StatusOK, answer)
}

// describeEntries fills in what only the listed page needs.
func (s *server) describeEntries(ctx context.Context, entries []catalogEntry, songs []db.Song,
	charted map[int64]bool) error {
	byID := make(map[int64]db.Song, len(songs))
	for _, song := range songs {
		byID[song.ID] = song
	}
	var listed []*manifestSong
	for i := range entries {
		e := &entries[i]
		e.Host, e.HostName = sheets.Classify(e.URL)
		e.Folder = sheets.IsFolder(e.URL)
		if e.songID != 0 {
			e.OtherChart = !e.CharterMatch && charted[e.songID]
			row := listedSong(byID[e.songID])
			e.Song = &row
			listed = append(listed, &row)
		}
	}
	root := s.songsDirs()["clone-hero"]
	if len(listed) == 0 || root == "" {
		return nil
	}
	describeVideos(root, byID, listed)
	_, err := s.describeCharts(ctx, root, songs, listed)
	return err
}
