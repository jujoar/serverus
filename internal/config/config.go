package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const (
	defaultPort     = 8080
	defaultLogLevel = "info"
	defaultLogFile  = "serverus.log"
)

// Mode represents application mode.
type Mode string

const (
	ModeUnconfigured Mode = "unconfigured"
	ModeServer       Mode = "server"
	ModeClient       Mode = "client"
)

// Config holds Serverus configuration.
type Config struct {
	Version string        `json:"version"`
	Mode    Mode          `json:"mode"`
	Server  *ServerConfig `json:"server,omitempty"`
	Client  *ClientConfig `json:"client,omitempty"`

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

// ServerConfig is for server-side mode.
type ServerConfig struct {
	Port      int               `json:"port"`
	Host      string            `json:"host"`
	SongsDirs map[string]string `json:"songs_dirs"` // e.g., "clone-hero": "C:/Games/Clone Hero/Songs"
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

	if cfg.Server != nil && (cfg.Server.Port == 0 || cfg.Server.Host == "") {
		cfg.Server.Port = defaultPort
		cfg.Server.Host = "localhost"
	}

	return &cfg, nil
}

// Save writes config to path. Parent directory is created if missing.
func Save(cfg *Config, path string) error {
	if cfg.Version == "" {
		cfg.Version = "dev"
	}
	if cfg.Mode == ModeUnconfigured {
		cfg.Server = &ServerConfig{
			Port: defaultPort,
			Host: "localhost",
		}
	}

	dir := getDir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create config directory %q: %w", dir, err)
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(cfg); err != nil {
		return fmt.Errorf("failed to encode config: %w", err)
	}

	return nil
}

// getDir returns the parent directory of a file path.
func getDir(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			return path[:i]
		}
	}
	return "."
}

// Default returns an unconfigured Config.
func Default() *Config {
	return &Config{
		Version:  "dev",
		Mode:     ModeUnconfigured,
		LogLevel: defaultLogLevel,
		Server:   &ServerConfig{Port: defaultPort, Host: "localhost"},
		Client:   &ClientConfig{}, // Client config exists but can be null-like if not set
	}
}

// IsConfigured returns true if config has a non-unconfigured mode.
func (cfg *Config) IsConfigured() bool {
	return cfg.Mode != ModeUnconfigured
}
