package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRedirect(t *testing.T) {
	handler := redirectHandler(8080)
	tests := []struct {
		host, target, want string // want "": rejected
	}{
		{"serverus.local", "/", "http://serverus.local:8080/"},
		{"serverus.local:80", "/a/b?x=1&y=%2F", "http://serverus.local:8080/a/b?x=1&y=%2F"},
		{"192.168.1.85", "//evil.com/x", "http://192.168.1.85:8080//evil.com/x"},
		{"[fe80::1]:80", "/", "http://[fe80::1]:8080/"},
		{"[::1]", "/", "http://[::1]:8080/"},
		{"", "/", ""},
		{"evil.com@serverus.local", "/", ""},
		{"serverus.local/evil", "/", ""},
		{`serverus.local\evil`, "/", ""},
		{"serverus local", "/", ""},
		{"serverus.local\r\nX-Evil: 1", "/", ""},
		{"serverus.local:abc", "/", ""},
		{"serverus.local:99999", "/", ""},
		{"a:b:c", "/", ""},
		{"[evil.com]:80", "/", ""},
		{"[::1", "/", ""},
	}
	for _, tt := range tests {
		r := httptest.NewRequest(http.MethodGet, "http://placeholder"+tt.target, nil)
		r.Host = tt.host
		w := httptest.NewRecorder()
		handler(w, r)
		wantStatus := http.StatusFound
		if tt.want == "" {
			wantStatus = http.StatusBadRequest
		}
		if got := w.Header().Get("Location"); w.Code != wantStatus || got != tt.want {
			t.Errorf("Host %q %q: %d %q, want %d %q", tt.host, tt.target, w.Code, got, wantStatus, tt.want)
		}
	}
}
