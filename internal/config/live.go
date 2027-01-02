package config

import (
	"slices"
	"sync"
)

// Live holds the settings that can change while the node runs. Everything else
// in Config is fixed until a restart.
type Live struct {
	NodeName   string
	SyncMode   string
	LaunchMode string
	DeleteMode string
	// DisableUpdateCheck stops the automatic check for new releases.
	DisableUpdateCheck bool
	RhythmVerse        bool
	ScoreDataPath      string
	SetlistsDir        string
	CustomDir          string
	YargPlaylistsDir   string
	YargChannel        string
	YargScoresPath     string
	Peers              []string
	LaunchSettings
	MediaSync
}

// Outside Config, which is copied by value when saved.
var liveMu sync.RWMutex

// Live returns a copy of the changeable settings, with defaults applied.
func (cfg *Config) Live() Live {
	liveMu.RLock()
	defer liveMu.RUnlock()
	return Live{NodeName: cfg.NodeName, SyncMode: cfg.EffectiveSyncMode(), LaunchMode: cfg.LaunchMode,
		DeleteMode: cfg.DeleteMode, DisableUpdateCheck: cfg.DisableUpdateCheck,
		RhythmVerse: cfg.RhythmVerse, ScoreDataPath: cfg.ScoreDataPath, SetlistsDir: cfg.SetlistsDir, CustomDir: cfg.CustomDir,
		YargPlaylistsDir: cfg.YargPlaylistsDir, YargChannel: cfg.YargChannel, YargScoresPath: cfg.YargScoresPath,
		Peers: slices.Clone(cfg.Peers), LaunchSettings: cfg.LaunchSettings, MediaSync: cfg.MediaSync}
}

// SetLive replaces the changeable settings of a running node.
func (cfg *Config) SetLive(l Live) {
	liveMu.Lock()
	defer liveMu.Unlock()
	cfg.NodeName, cfg.SyncMode, cfg.LaunchMode, cfg.Peers = l.NodeName, l.SyncMode, l.LaunchMode, slices.Clone(l.Peers)
	cfg.DeleteMode, cfg.DisableUpdateCheck = l.DeleteMode, l.DisableUpdateCheck
	cfg.RhythmVerse, cfg.ScoreDataPath, cfg.SetlistsDir = l.RhythmVerse, l.ScoreDataPath, l.SetlistsDir
	cfg.CustomDir = l.CustomDir
	cfg.YargPlaylistsDir, cfg.YargChannel, cfg.YargScoresPath = l.YargPlaylistsDir, l.YargChannel, l.YargScoresPath
	cfg.LaunchSettings, cfg.MediaSync = l.LaunchSettings, l.MediaSync
}
