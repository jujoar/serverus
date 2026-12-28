package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"serverus/internal/config"
)

func TestUI(t *testing.T) {
	// A fake build, so that the test does not depend on npm.
	built := fstest.MapFS{
		"index.html":           {Data: []byte("<!doctype html>app")},
		"manifest.webmanifest": {Data: []byte(`{"name":"Serverus"}`)},
		"assets/index-abc.js":  {Data: []byte("run()")},
		".gitkeep":             {},
	}
	handler := New(config.Default(), nil, WithUI(built))
	unbuilt := New(config.Default(), nil, WithUI(fstest.MapFS{".gitkeep": {}}))

	const jsonType, htmlType = "application/json", "text/html; charset=utf-8"
	tests := []struct {
		handler           http.Handler
		method, path      string
		status            int
		contentType, body string
	}{
		{handler, "GET", "/", 200, htmlType, "app"},
		{handler, "GET", "/setup", 200, htmlType, "app"},
		{handler, "GET", "/assets", 200, htmlType, "app"}, // no directory listing
		{handler, "HEAD", "/", 200, htmlType, ""},
		{handler, "GET", "/manifest.webmanifest", 200, "application/manifest+json", "Serverus"},
		{handler, "GET", "/assets/index-abc.js", 200, "text/javascript; charset=utf-8", "run()"},
		{handler, "GET", "/assets/gone.js", 404, jsonType, "not found"},
		{handler, "GET", "/api/does-not-exist", 404, jsonType, "not found"},
		{handler, "GET", "/api", 404, jsonType, "not found"},
		{handler, "POST", "/", 404, jsonType, "not found"},
		{unbuilt, "GET", "/", 503, jsonType, "npm run build"},
		{unbuilt, "GET", "/api/health", 200, jsonType, "ok"},
	}
	for _, tt := range tests {
		w := httptest.NewRecorder()
		tt.handler.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
		if w.Code != tt.status || w.Header().Get("Content-Type") != tt.contentType || !strings.Contains(w.Body.String(), tt.body) {
			t.Errorf("%s %s: %d %q %q", tt.method, tt.path, w.Code, w.Header().Get("Content-Type"), w.Body)
		}
	}
}
