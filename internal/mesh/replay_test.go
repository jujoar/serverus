package mesh

import (
	"testing"
	"time"
)

func TestReplayCache(t *testing.T) {
	var c ReplayCache
	now := time.Unix(1_800_000_000, 0)
	if !c.Add("a", now) || !c.Add("b", now) {
		t.Fatal("new nonce rejected")
	}
	if c.Add("a", now) || c.Add("a", now.Add(2*MaxClockSkew)) {
		t.Error("replay accepted")
	}
	if !c.Add("c", now.Add(2*MaxClockSkew+2*time.Minute)) || len(c.expires) != 1 {
		t.Errorf("expired nonces kept: %d", len(c.expires))
	}
}
