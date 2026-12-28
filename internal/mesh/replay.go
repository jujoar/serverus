package mesh

import (
	"sync"
	"time"
)

// ReplayCache remembers the nonces of accepted requests for as long as their
// timestamps could still pass. The zero value is ready to use. It is kept in
// memory, so a restart forgets them.
type ReplayCache struct {
	mu        sync.Mutex
	expires   map[string]time.Time
	nextPrune time.Time
}

// Add records nonce and reports whether it is new. Call it only for requests
// that passed VerifyRequest, so that outsiders cannot grow the cache.
func (c *ReplayCache) Add(nonce string, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.expires == nil {
		c.expires = map[string]time.Time{}
	}
	if now.After(c.nextPrune) {
		for n, at := range c.expires {
			if now.After(at) {
				delete(c.expires, n)
			}
		}
		c.nextPrune = now.Add(time.Minute)
	}
	if at, ok := c.expires[nonce]; ok && !now.After(at) {
		return false
	}
	// A timestamp MaxClockSkew ahead stays acceptable for twice that long.
	c.expires[nonce] = now.Add(2 * MaxClockSkew)
	return true
}
