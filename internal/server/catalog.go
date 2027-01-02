package server

import (
	"net/http"
	"strings"
	"time"

	"serverus/internal/visuals/sheets"
)

const maxCatalogSheets = 50

type catalogSheetView struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	Layout      string    `json:"layout"`
	Items       int       `json:"items"`
	Builtin     bool      `json:"builtin,omitempty"` // comes with Serverus
	RefreshedAt time.Time `json:"refreshed_at"`
}

// writeSheetError words why a sheet could not be read.
func (s *server) writeSheetError(w http.ResponseWriter, err error) {
	status, code, message := sheetProblem(err)
	if code == "" {
		internalError(w, err)
		return
	}
	s.logger.Warn("sheet not read", "err", err)
	writeErrorCode(w, status, code, message)
}

// addCatalogSheet takes the address of another public Google Sheet.
func (s *server) addCatalogSheet(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) {
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	address := strings.TrimSpace(req.URL)
	ref, ok := sheets.Source(address)
	if !ok {
		writeErrorCode(w, http.StatusBadRequest, "catalog_url", "not a Google Sheets address")
		return
	}
	if builtinRank(ref.ID) < len(builtinSheets) {
		writeErrorCode(w, http.StatusConflict, "catalog_builtin", "that sheet is already part of the catalog")
		return
	}
	s.catalogMu.Lock()
	defer s.catalogMu.Unlock()
	have, err := s.store.CatalogSheets(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	if len(have) >= maxCatalogSheets {
		writeErrorCode(w, http.StatusConflict, "catalog_full", "too many sheets: remove one first")
		return
	}
	view, err := s.readSheet(r.Context(), ref, address, "")
	if err != nil {
		s.writeSheetError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *server) deleteCatalogSheet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("sheetId")
	if builtinRank(id) < len(builtinSheets) {
		writeErrorCode(w, http.StatusConflict, "catalog_builtin", "that sheet is part of the catalog")
		return
	}
	found, err := s.store.DeleteCatalogSheet(r.Context(), id)
	switch {
	case err != nil:
		internalError(w, err)
	case !found:
		writeError(w, http.StatusNotFound, "sheet not found")
	default:
		writeJSON(w, http.StatusOK, map[string]string{"id": id})
	}
}
