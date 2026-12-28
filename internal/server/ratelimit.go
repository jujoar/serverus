package server

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// rateLimiter allows limit attempts per key in each fixed window.
type rateLimiter struct {
	limit  int
	window time.Duration
	now    func() time.Time // replaced in tests

	mu        sync.Mutex
	hits      map[string]*hitWindow
	nextSweep time.Time
}

type hitWindow struct {
	count int
	end   time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{limit: limit, window: window, now: time.Now, hits: map[string]*hitWindow{}}
}

// allow counts an attempt. When it is over the limit, allow also returns how
// long until the next one is accepted.
func (l *rateLimiter) allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	// Once per window, forget idle keys, so memory only holds recent clients.
	if !now.Before(l.nextSweep) {
		for k, h := range l.hits {
			if !now.Before(h.end) {
				delete(l.hits, k)
			}
		}
		l.nextSweep = now.Add(l.window)
	}
	h := l.hits[key]
	if h == nil || !now.Before(h.end) {
		h = &hitWindow{end: now.Add(l.window)}
		l.hits[key] = h
	}
	if h.count >= l.limit {
		return false, h.end.Sub(now)
	}
	h.count++
	return true, 0
}

// rateLimit answers 429 once the client's IP is over l's limit. Forwarding
// headers are ignored, because any client can forge them.
// ponytail: all clients of a reverse proxy or tunnel share one IP; add a
// trusted-proxy setting when remote access through one is supported.
func (s *server) rateLimit(l *rateLimiter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		ok, wait := l.allow(ip)
		if !ok {
			s.logger.Warn("rate limit exceeded", "ip", ip, "path", r.URL.Path)
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
			writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
			return
		}
		next(w, r)
	}
}
