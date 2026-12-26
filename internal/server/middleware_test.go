package server

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serveLogged(t *testing.T, h http.HandlerFunc) (*httptest.ResponseRecorder, string) {
	t.Helper()
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	res := httptest.NewRecorder()
	logRequests(logger, recoverPanics(logger, h)).ServeHTTP(res, httptest.NewRequest("GET", "/x", nil))
	return res, buf.String()
}

func TestPanicRecovery(t *testing.T) {
	res, logs := serveLogged(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "999")
		panic("boom")
	})
	if res.Code != 500 || strings.TrimSpace(res.Body.String()) != `{"error":"internal server error"}` {
		t.Errorf("response = %d %q", res.Code, res.Body)
	}
	if res.Header().Get("Content-Length") != "" {
		t.Error("handler headers were kept")
	}
	for _, want := range []string{"level=ERROR", "panic=boom", "stack=", "status=500"} {
		if !strings.Contains(logs, want) {
			t.Errorf("logs miss %q: %s", want, logs)
		}
	}
}

func TestPanicAfterResponseStarted(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httptest.NewServer(logRequests(logger, recoverPanics(logger,
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, "partial")
			http.NewResponseController(w).Flush()
			panic("boom")
		}))))
	defer srv.Close()

	res, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if body, err := io.ReadAll(res.Body); err == nil {
		t.Errorf("truncated response read as complete: %q", body)
	}
}

func TestRequestLogging(t *testing.T) {
	tests := []struct {
		handler http.HandlerFunc
		want    []string
	}{
		{func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") },
			[]string{"level=INFO", "status=200"}},
		{func(w http.ResponseWriter, r *http.Request) {},
			[]string{"level=INFO", "status=200"}},
		{func(w http.ResponseWriter, r *http.Request) { writeError(w, 404, "no") },
			[]string{"level=WARN", "status=404"}},
		{func(w http.ResponseWriter, r *http.Request) { internalError(w, errors.New("disk-gone")) },
			[]string{"level=ERROR", "status=500", "err=disk-gone"}},
	}
	for _, tt := range tests {
		_, logs := serveLogged(t, tt.handler)
		for _, want := range append(tt.want, "method=GET", "path=/x", "duration_ms=") {
			if !strings.Contains(logs, want) {
				t.Errorf("logs miss %q: %s", want, logs)
			}
		}
	}
}
