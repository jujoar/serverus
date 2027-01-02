package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"serverus/internal/db"
	"serverus/internal/visuals/drive"
	"serverus/internal/visuals/mega"
	"serverus/internal/visuals/sheets"
)

// builtinSheet is a community sheet every node starts with.
type builtinSheet struct{ id, name, url string }

// builtinSheets are the community sheets of the catalog, the one whose entry
// wins when two list the same link first. Their authors are credited in the app.
var builtinSheets = []builtinSheet{
	// sage2001's newer sheet of the packs, which the older one points to.
	{"1HUCCMtnH6StbZMPa2Tj2EZF9ubrlIIPiofH6a4UQ-0I", "Wasting Disk Space Since 2021 (sage2001)",
		"https://docs.google.com/spreadsheets/d/1HUCCMtnH6StbZMPa2Tj2EZF9ubrlIIPiofH6a4UQ-0I"},
	// thardwardy's original. Downloading is turned off on it, so its web view is read.
	{"1mKjWQptErA6qolvxx-EYQUl1mECp1_7Q4BEd3zZb69w", "Performance Mode Videos for Clone Hero (thardwardy)",
		"https://docs.google.com/spreadsheets/u/0/d/1mKjWQptErA6qolvxx-EYQUl1mECp1_7Q4BEd3zZb69w/htmlview"},
	// moocartoons' timecodes, which both link.
	{"1QJ7wotWFoNNSwzIIIAGRcf4WAaYz1pXjhljYSk5h9DI", "Music Video Time Codes (moocartoons)",
		"https://docs.google.com/spreadsheets/d/1QJ7wotWFoNNSwzIIIAGRcf4WAaYz1pXjhljYSk5h9DI"},
}

// builtinRank is a sheet's place among the built-in ones; those added come after.
func builtinRank(id string) int {
	if i := slices.IndexFunc(builtinSheets, func(b builtinSheet) bool { return b.id == id }); i >= 0 {
		return i
	}
	return len(builtinSheets)
}

// linkKey is what a link points to, however it is written.
func linkKey(raw string) string {
	if ref, ok := drive.Parse(raw); ok {
		return "drive:" + ref.ID
	}
	if link, ok := mega.Parse(raw); ok {
		return "mega:" + link.ID + "/" + link.Sub + "/" + link.File
	}
	if ref, ok := sheets.Source(raw); ok {
		return "sheet:" + ref.ID
	}
	return raw
}

type refreshFailure struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

// sheetProblem words why a sheet could not be read: a status, a code the UI
// words, and a message.
func sheetProblem(err error) (status int, code, message string) {
	switch {
	case errors.Is(err, sheets.ErrPrivate):
		return http.StatusUnprocessableEntity, "catalog_private", sheets.ErrPrivate.Error()
	case errors.Is(err, sheets.ErrFetch):
		return http.StatusBadGateway, "catalog_fetch", sheets.ErrFetch.Error()
	case errors.Is(err, sheets.ErrTooLarge):
		return http.StatusUnprocessableEntity, "catalog_too_large", sheets.ErrTooLarge.Error()
	case errors.Is(err, sheets.ErrNotSheet):
		return http.StatusUnprocessableEntity, "catalog_not_xlsx", sheets.ErrNotSheet.Error()
	case errors.Is(err, errNoEntries):
		return http.StatusUnprocessableEntity, "catalog_empty", errNoEntries.Error()
	}
	return http.StatusInternalServerError, "", "internal error"
}

var errNoEntries = errors.New("no links or timecodes were found")

// readSheet downloads a sheet and stores its entries. One that cannot be read,
// or holds none, leaves what was there.
func (s *server) readSheet(ctx context.Context, ref sheets.Ref, address, name string) (catalogSheetView, error) {
	tabs, title, err := sheets.Load(ctx, s.sheetClient, ref)
	if err != nil {
		return catalogSheetView{}, err
	}
	if name == "" {
		name = title
	}
	if name == "" {
		name = "Google Sheet " + ref.ID[:8]
	}
	items, layout := sheets.Items(ref.ID, tabs)
	if len(items) == 0 {
		return catalogSheetView{}, errNoEntries
	}
	stored := make([]db.CatalogItem, len(items))
	for i, item := range items {
		raw, err := json.Marshal(item)
		if err != nil {
			return catalogSheetView{}, err
		}
		stored[i] = db.CatalogItem{ID: item.ID, Kind: item.Kind, Data: string(raw)}
	}
	sheet := db.CatalogSheet{ID: ref.ID, Name: name, URL: address, Layout: layout}
	if err := s.store.SaveCatalogSheet(context.WithoutCancel(ctx), sheet, stored); err != nil {
		return catalogSheetView{}, err
	}
	s.logger.Info("catalog sheet read", "sheet", name, "layout", layout, "entries", len(items))
	return catalogSheetView{ID: sheet.ID, Name: name, URL: address, Layout: layout, Items: len(items),
		Builtin: builtinRank(sheet.ID) < len(builtinSheets), RefreshedAt: time.Now().UTC()}, nil
}

// refreshCatalog reads every sheet again, the built-in ones and those added;
// only ever on request. A sheet that fails keeps its entries.
func (s *server) refreshCatalog(w http.ResponseWriter, r *http.Request) {
	s.catalogMu.Lock()
	defer s.catalogMu.Unlock()
	have, err := s.store.CatalogSheets(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	list := slices.Clone(builtinSheets)
	for _, c := range have {
		if c.URL != "" && builtinRank(c.ID) == len(builtinSheets) {
			list = append(list, builtinSheet{c.ID, c.Name, c.URL})
		}
	}
	failed, read := []refreshFailure{}, 0
	for _, sheet := range list {
		ref, ok := sheets.Source(sheet.url)
		if !ok {
			continue
		}
		if _, err := s.readSheet(r.Context(), ref, sheet.url, sheet.name); err != nil {
			s.logger.Warn("catalog sheet not refreshed", "sheet", sheet.name, "err", err)
			_, code, _ := sheetProblem(err)
			failed = append(failed, refreshFailure{sheet.name, code})
			continue
		}
		read++
	}
	writeJSON(w, http.StatusOK, map[string]any{"read": read, "failed": failed})
}
