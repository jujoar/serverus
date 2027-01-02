package server

import (
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"

	"serverus/internal/media"
	"serverus/internal/recycle"
	"serverus/internal/visuals"
)

const maxVisualUpload = 8 << 30

// A variable so that tests never read the visuals of whoever runs them.
var defaultUserHome = func() string {
	home, _ := os.UserHomeDir()
	return home
}

// customDir is Clone Hero's Custom folder on this computer; "" if unknown.
func (s *server) customDir() string {
	if dir := s.cfg.Live().CustomDir; dir != "" {
		return dir
	}
	return visuals.DefaultDir(s.songsDirs()["clone-hero"], defaultUserHome())
}

type visualView struct {
	visuals.Item
	URL string `json:"url"`
}

func viewVisual(c visuals.Category, item visuals.Item) visualView {
	return visualView{item, "/api/visuals/file/" + string(c) + "/" + url.PathEscape(item.ID) +
		"?v=" + strconv.FormatInt(item.Modified.UnixNano(), 36)}
}

// listVisuals lists the visuals of every category. It names no local path, as
// every user may see it.
func (s *server) listVisuals(w http.ResponseWriter, _ *http.Request) {
	root := s.customDir()
	categories := map[visuals.Category][]visualView{}
	for _, c := range visuals.Categories {
		items, err := visuals.List(root, c)
		if err != nil {
			internalError(w, err)
			return
		}
		views := make([]visualView, len(items))
		for i, item := range items {
			views[i] = viewVisual(c, item)
		}
		categories[c] = views
	}
	folder := "missing"
	if visuals.Exists(root) {
		folder = "ok"
	}
	writeJSON(w, http.StatusOK, map[string]any{"folder": folder, "categories": categories})
}

// writeVisualMissing answers an item that cannot be resolved.
func writeVisualMissing(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, visuals.ErrUnsafe):
		writeError(w, http.StatusBadRequest, "unsafe file name")
	case errors.Is(err, fs.ErrNotExist):
		writeErrorCode(w, http.StatusNotFound, "visual_missing", "file not found")
	default:
		internalError(w, err)
	}
}

// visualFile streams a visual, with Range support for video previews. The file
// is open only while being read, so that it can be deleted meanwhile.
func (s *server) visualFile(w http.ResponseWriter, r *http.Request) {
	c := visuals.Category(r.PathValue("category"))
	if !slices.Contains(visuals.Categories, c) {
		writeError(w, http.StatusNotFound, "unknown category")
		return
	}
	full, info, err := visuals.Resolve(s.customDir(), c, r.PathValue("name"))
	if err != nil {
		writeVisualMissing(w, err)
		return
	}
	a := media.File(full, info)
	serveMedia(w, r, visuals.ContentType(info.Name()), "private, max-age=3600", assetTag(a), a.ModTime, a.Open())
}

// uploadVisual adds one file to a category, streamed to disk as it arrives.
func (s *server) uploadVisual(c visuals.Category) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		root := s.customDir()
		if root == "" {
			writeErrorCode(w, http.StatusConflict, "custom_missing", "the Custom folder is unknown")
			return
		}
		parts, ok := uploadReader(w, r, maxVisualUpload)
		if !ok || !roomFor(w, r, root) {
			return
		}
		part, ok := filePart(w, parts)
		if !ok {
			return
		}
		s.importing.Add(1) // an update must not restart the server now
		defer s.importing.Add(-1)
		id, err := visuals.Save(root, c, part.FileName(), part)
		if err != nil {
			s.writeUploadError(w, err)
			return
		}
		_, info, err := visuals.Resolve(root, c, id)
		if err != nil {
			internalError(w, err)
			return
		}
		items, err := visuals.List(root, c)
		if err != nil {
			internalError(w, err)
			return
		}
		item := visuals.Item{ID: id, Name: id, Kind: visuals.Kind(info.Name()), Size: info.Size(), Modified: info.ModTime()}
		if i := slices.IndexFunc(items, func(i visuals.Item) bool { return i.ID == id }); i >= 0 {
			item = items[i]
		}
		s.logger.Info("visual added", "category", c, "id", id, "size", item.Size)
		writeJSON(w, http.StatusCreated, viewVisual(c, item))
	}
}

// deleteVisual removes a visual the way this node deletes songs.
func (s *server) deleteVisual(c visuals.Category) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("name")
		full, _, err := visuals.Resolve(s.customDir(), c, id)
		if err != nil {
			writeVisualMissing(w, err)
			return
		}
		switch err := s.discard(visuals.Doomed(id, full)); {
		case errors.Is(err, recycle.ErrUnavailable) || errors.Is(err, recycle.ErrFailed):
			writeRecycleError(w, err)
		case err != nil && !errors.Is(err, fs.ErrNotExist):
			internalError(w, err)
		default:
			s.logger.Info("visual deleted", "category", c, "id", id)
			writeJSON(w, http.StatusOK, map[string]string{"id": id})
		}
	}
}
