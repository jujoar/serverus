package config

import (
	"slices"
	"sync"
)

// Live holds the settings that can change while the node runs. Everything else
// in Config is fixed until a restart.
type Live struct {
	NodeName string
	SyncMode string
	Peers    []string
}

// Outside Config, which is copied by value when saved.
var liveMu sync.RWMutex

// Live returns a copy of the changeable settings, with defaults applied.
func (cfg *Config) Live() Live {
	liveMu.RLock()
	defer liveMu.RUnlock()
	return Live{NodeName: cfg.NodeName, SyncMode: cfg.EffectiveSyncMode(), Peers: slices.Clone(cfg.Peers)}
}

// SetLive replaces the changeable settings of a running node.
func (cfg *Config) SetLive(l Live) {
	liveMu.Lock()
	defer liveMu.Unlock()
	cfg.NodeName, cfg.SyncMode, cfg.Peers = l.NodeName, l.SyncMode, slices.Clone(l.Peers)
}
