package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const defaultPort = 8080

// Mode represents application mode.
type Mode string

const (
	ModeUnconfigured Mode = "unconfigured"
	ModeServer       Mode = "server"
	ModeClient       Mode = "client"
)

// Config holds Serverus configuration.
type Config struct {
	Version   string                `json:"version"`
	Mode      Mode                  `json:"mode"`
	Server    *ServerConfig         `json:"server,omitempty"`
	Client    *ClientConfig         `json:"client,omitempty"`
}

// ServerConfig is for server-side mode.
type ServerConfig struct {
	Port        int                    `json:"port"`
	Host        string                 `json:"host"`
	SongsDirs   map[string]string      `json:"songs_dirs"` // e.g., "clone-hero": "C:/Games/Clone Hero/Songs"
}

// ClientConfig is for client-side mode.
type ClientConfig struct {
	ServerURL  string                  `json:"server_url"`
	SongsDirs  map[string]string       `json:"songs_dirs"` // per-game local sync folders (e.g., "clone-hero": "C:/MySyncFolder")
}

// Load reads config from path. If file does not exist, returns unconfigured state.
func Load(path string) (*Config, error) {
	if path == "" {
		return nil, fmt.Errorf("config path cannot be empty")
	}

	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return &Config{Version: "dev", Mode: ModeUnconfigured}, nil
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
		Version: "dev",
		Mode:    ModeUnconfigured,
		Server:  &ServerConfig{Port: defaultPort, Host: "localhost"},
		Client:  &ClientConfig{}, // Client config exists but can be null-like if not set
	}
}

// EnvOverride reads optional environment variables to override config.
func (cfg *Config) EnvOverride() {
	if cfg.Server == nil {
		return
	}

	envPort, _ := readEnv("SERVERUS_PORT")
	if envPort != "" {
		port, err := parseInt(envPort)
		if err == nil && port > 0 {
			cfg.Server.Port = port
		}
	}

	envHost, _ := readEnv("SERVERUS_HOST")
	if envHost != "" {
		cfg.Server.Host = envHost
	}

	envSongsDirs, _ := readEnv("SERVERUS_SONGS_DIRS")
	if envSongsDirs != "" && cfg.Server.SongsDirs == nil {
		cfg.Server.SongsDirs = make(map[string]string)
	} else if envSongsDirs != "" {
		loadJSONMap(envSongsDirs, &cfg.Server.SongsDirs)
	}

	if cfg.Client == nil {
		cfg.Client = &ClientConfig{}
	}

	envServerURL, _ := readEnv("SERVERUS_SERVER_URL")
	if envServerURL != "" {
		cfg.Client.ServerURL = envServerURL
	}

	envSongsDirs, _ = readEnv("SERVERUS_SONGS_DIRS") // Also for client (same var name per design)
	if envSongsDirs != "" && cfg.Client.SongsDirs == nil {
		cfg.Client.SongsDirs = make(map[string]string)
	} else if envSongsDirs != "" {
		loadJSONMap(envSongsDirs, &cfg.Client.SongsDirs)
	}
}

func readEnv(name string) (string, bool) {
	v, ok := os.LookupEnv(name)
	return v, ok
}

func parseInt(v string) (int, error) {
	if len(v) > 10 { // guard against huge numbers
		return 0, fmt.Errorf("value too large")
	}
	n, err := strconv.Atoi(v)
	return n, err
}

func loadJSONMap(jsonStr string, dst *map[string]string) {
	if jsonStr == "" || dst == nil || *dst == nil {
		return
	}
	var tmp map[string]string
	decoder := json.NewDecoder(strings.NewReader(jsonStr))
	if err := decoder.Decode(&tmp); err != nil {
		return
	}
	for k, v := range tmp {
		(*dst)[k] = v
	}
}

// IsConfigured returns true if config has a non-unconfigured mode.
func (cfg *Config) IsConfigured() bool {
	return cfg.Mode != ModeUnconfigured
}
