package config

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
)

const (
	defaultPort     = 8080
	defaultHost     = "0.0.0.0" // reachable from the LAN and the VPN
	defaultLogLevel = "info"
	defaultLogFile  = "serverus.log"
)

// Mode represents application mode.
type Mode string

const (
	ModeUnconfigured Mode = "unconfigured"
	ModeServer       Mode = "server"
	ModeClient       Mode = "client"
	ModeNode         Mode = "node" // an equal peer in a mesh network
)

// IsActiveNode reports whether the mode serves a library: node, or the older server.
func (m Mode) IsActiveNode() bool { return m == ModeServer || m == ModeNode }

// Sync modes. A read-only node receives changes and never publishes its own.
const (
	SyncReadWrite = "read_write"
	SyncReadOnly  = "read_only"
)

// ValidSyncMode reports whether mode is a known sync mode.
func ValidSyncMode(mode string) bool { return mode == SyncReadWrite || mode == SyncReadOnly }

// Launch modes: a browser tab, a window of its own, or that window fullscreen.
const (
	LaunchBrowser = "browser"
	LaunchApp     = "app"
	LaunchKiosk   = "kiosk"
)

// LaunchModes lists the known launch modes.
var LaunchModes = []string{LaunchBrowser, LaunchApp, LaunchKiosk}

// Delete modes: what deleting a song does with its files on this computer.
const (
	DeleteRecycle   = "recycle" // to the Windows Recycle Bin
	DeletePermanent = "permanent"
)

// Config holds Serverus configuration.
type Config struct {
	Version string        `json:"version"`
	Mode    Mode          `json:"mode"`
	Server  *ServerConfig `json:"server,omitempty"`
	Client  *ClientConfig `json:"client,omitempty"`

	// Mesh identity and membership; empty until a network is created or joined.
	NodeID      string   `json:"node_id,omitempty"`
	NodeName    string   `json:"node_name,omitempty"`
	NetworkID   string   `json:"network_id,omitempty"`
	NetworkName string   `json:"network_name,omitempty"`
	NetworkKey  string   `json:"network_key,omitempty"` // base64url secret; never log it
	SyncMode    string   `json:"sync_mode,omitempty"`   // empty: read_write
	Peers       []string `json:"peers,omitempty"`       // static or VPN peer base URLs

	DiscoveryPort int `json:"discovery_port,omitempty"` // LAN discovery UDP port; 0: default

	// LaunchMode is how Serverus opens its UI on this computer; empty: browser.
	LaunchMode string `json:"launch_mode,omitempty"`

	// DeleteMode is what deleting a song does here; empty: recycle.
	DeleteMode string `json:"delete_mode,omitempty"`
	// DisableUpdateCheck stops the automatic check for new releases.
	DisableUpdateCheck bool `json:"disable_update_check,omitempty"`
	// RhythmVerse offers searching rhythmverse.co, whose endpoints are unofficial.
	RhythmVerse bool `json:"rhythmverse_search,omitempty"`
	// ScoreDataPath is Clone Hero's scoredata.bin where it is not in the usual
	// place; empty: the default.
	ScoreDataPath string `json:"score_data_path,omitempty"`
	// SetlistsDir is Clone Hero's setlists folder where it is not in the usual
	// place; empty: the default.
	SetlistsDir string `json:"setlists_dir,omitempty"`
	// CustomDir is Clone Hero's Custom folder, of highways and backgrounds, where
	// it is not in the usual place; empty: the default.
	CustomDir string `json:"custom_dir,omitempty"`
	// YargPlaylistsDir is YARG's playlists folder where it is not the detected one;
	// empty: that of YargChannel, "release" or "nightly", or of the first found.
	YargPlaylistsDir string `json:"yarg_playlists_dir,omitempty"`
	YargChannel      string `json:"yarg_channel,omitempty"`
	// YargScoresPath is YARG's scores.db where it is not the detected one; empty: as
	// for the playlists.
	YargScoresPath string `json:"yarg_scores_path,omitempty"`

	LaunchSettings
	MediaSync

	LogLevel string  `json:"log_level,omitempty"` // debug, info, warn or error
	LogFile  *string `json:"log_file,omitempty"`  // nil: default; "": no file
}

// LogFilePath returns the log file to write, or "" for none.
func (cfg *Config) LogFilePath() string {
	if cfg.LogFile == nil {
		return defaultLogFile
	}
	return *cfg.LogFile
}

// HasNetwork reports whether the node belongs to a mesh network.
func (cfg *Config) HasNetwork() bool { return cfg.NetworkID != "" && cfg.NetworkKey != "" }

// EffectiveSyncMode is SyncMode with its default applied.
func (cfg *Config) EffectiveSyncMode() string { return cmp.Or(cfg.SyncMode, SyncReadWrite) }

// ServerConfig is for server-side mode.
type ServerConfig struct {
	Port      int               `json:"port"`
	Host      string            `json:"host"`
	SongsDirs map[string]string `json:"songs_dirs"` // e.g., "clone-hero": "C:/Games/Clone Hero/Songs"
	LocalPlay *LocalPlayConfig  `json:"local_play,omitempty"`
}

// LocalPlayConfig records the songs played on the server's own machine.
type LocalPlayConfig struct {
	DeviceName      string `json:"device_name"`       // empty: the hostname
	CurrentSongFile string `json:"current_song_file"` // Clone Hero's currentsong.txt; empty disables
}

// Device is the name plays on this machine are recorded under. c may be nil.
func (c *LocalPlayConfig) Device() string {
	if c != nil && c.DeviceName != "" {
		return c.DeviceName
	}
	if host, err := os.Hostname(); err == nil && host != "" {
		return host
	}
	return "server"
}

// ClientConfig is for client-side mode.
type ClientConfig struct {
	ServerURL string            `json:"server_url"`
	SongsDirs map[string]string `json:"songs_dirs"` // per-game local sync folders (e.g., "clone-hero": "C:/MySyncFolder")
}

// Load reads config from path. If file does not exist, returns unconfigured state.
func Load(path string) (*Config, error) {
	if path == "" {
		return nil, fmt.Errorf("config path cannot be empty")
	}

	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return &Config{Version: "dev", Mode: ModeUnconfigured, LogLevel: defaultLogLevel}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	var cfg Config
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("failed to decode config: %w", err)
	}

	if cfg.Version == "" {
		cfg.Version = "dev"
	}

	if cfg.LogLevel == "" {
		cfg.LogLevel = defaultLogLevel
	}

	// Ensure required fields
	if cfg.Mode == "" {
		cfg.Mode = ModeUnconfigured
	}

	// A typo must not silently turn a read-only mirror into a publisher.
	if !ValidSyncMode(cfg.EffectiveSyncMode()) {
		return nil, fmt.Errorf("invalid sync_mode %q", cfg.SyncMode)
	}

	if cfg.Server != nil {
		cfg.Server.Port = cmp.Or(cfg.Server.Port, defaultPort)
		cfg.Server.Host = cmp.Or(cfg.Server.Host, defaultHost)
	}

	return &cfg, nil
}

// Default returns an unconfigured Config.
func Default() *Config {
	return &Config{
		Version:  "dev",
		Mode:     ModeUnconfigured,
		LogLevel: defaultLogLevel,
		Server:   &ServerConfig{Port: defaultPort, Host: defaultHost},
		Client:   &ClientConfig{}, // Client config exists but can be null-like if not set
		SyncMode: SyncReadWrite,
	}
}

// IsConfigured returns true if config has a non-unconfigured mode.
func (cfg *Config) IsConfigured() bool {
	return cfg.Mode != ModeUnconfigured
}
