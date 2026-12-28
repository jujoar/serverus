package server

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRateLimit(t *testing.T) {
	now := time.Now()
	l := newRateLimiter(2, time.Minute)
	l.now = func() time.Time { return now }
	s := &server{logger: slog.New(slog.DiscardHandler)}
	h := s.rateLimit(l, func(http.ResponseWriter, *http.Request) {})
	hit := func(addr string, status int, retryAfter string) {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/auth/login", nil)
		req.RemoteAddr = addr
		req.Header.Set("X-Forwarded-For", "203.0.113.9") // must not matter
		rec := httptest.NewRecorder()
		h(rec, req)
		if rec.Code != status || rec.Header().Get("Retry-After") != retryAfter {
			t.Fatalf("%s: got %d, Retry-After %q", addr, rec.Code, rec.Header().Get("Retry-After"))
		}
		if status == 429 && !strings.Contains(rec.Body.String(), `"error"`) {
			t.Fatalf("not a JSON error: %s", rec.Body)
		}
	}

	hit("10.0.0.1:1000", 200, "")
	hit("10.0.0.1:1001", 200, "") // the port is not part of the key
	hit("10.0.0.1:1002", 429, "60")
	hit("10.0.0.2:1000", 200, "")
	now = now.Add(59500 * time.Millisecond)
	hit("10.0.0.1:1000", 429, "1") // rounded up
	now = now.Add(500 * time.Millisecond)
	hit("10.0.0.1:1000", 200, "")
	if len(l.hits) != 1 {
		t.Fatalf("idle IPs were not swept: %d entries", len(l.hits))
	}
}

func TestAuthRoutesAreRateLimited(t *testing.T) {
	h, _ := setupQueue(t)
	for path, limit := range map[string]int{"/api/auth/login": 10, "/api/auth/register": 5} {
		for i := range limit + 1 {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("POST", path, strings.NewReader("{}")))
			if limited := rec.Code == http.StatusTooManyRequests; limited != (i == limit) {
				t.Fatalf("%s attempt %d: got %d", path, i+1, rec.Code)
			}
		}
	}
}
