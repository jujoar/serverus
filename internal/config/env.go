package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// EnvOverride reads optional environment variables to override config.
func (cfg *Config) EnvOverride() {
	if level, _ := readEnv("SERVERUS_LOG_LEVEL"); level != "" {
		cfg.LogLevel = level
	}
	if file, ok := readEnv("SERVERUS_LOG_FILE"); ok { // set but empty disables the file
		cfg.LogFile = &file
	}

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
