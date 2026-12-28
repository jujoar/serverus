package server

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// Set here because the OS table can be wrong: some Windows registries serve .js
// as text/plain, which browsers refuse to run.
var uiTypes = map[string]string{
	".html":        "text/html; charset=utf-8",
	".js":          "text/javascript; charset=utf-8",
	".css":         "text/css; charset=utf-8",
	".json":        "application/json",
	".webmanifest": "application/manifest+json",
	".svg":         "image/svg+xml",
	".png":         "image/png",
}

// WithUI serves the built web app on every path outside /api.
func WithUI(ui fs.FS) Option {
	return func(s *server) { s.ui = ui }
}

// fallback handles the paths that no API route matches.
func (s *server) fallback(w http.ResponseWriter, r *http.Request) {
	api := r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/")
	if api || s.ui == nil || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	info, err := fs.Stat(s.ui, name)
	if err != nil || info.IsDir() || strings.HasPrefix(path.Base(name), ".") {
		// A missing file stays missing; any other path is a route of the app.
		if name != "" && path.Ext(name) != "" {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		name = "index.html"
		if _, err := fs.Stat(s.ui, name); err != nil {
			writeError(w, http.StatusServiceUnavailable, `the web UI is not built: run "npm run build" in web/, then rebuild Serverus`)
			return
		}
	}
	if contentType := uiTypes[path.Ext(name)]; contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	// Vite puts a content hash in asset names; everything else may change.
	cache := "no-cache"
	if strings.HasPrefix(name, "assets/") {
		cache = "public, max-age=31536000, immutable"
	}
	w.Header().Set("Cache-Control", cache)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFileFS(w, r, s.ui, name)
}
