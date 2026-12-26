package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLogSettings(t *testing.T) {
	tests := []struct {
		name, json, level, file string
	}{
		{"old config", `{"mode":"server"}`, "info", "serverus.log"},
		{"custom", `{"log_level":"debug","log_file":"a.log"}`, "debug", "a.log"},
		{"file disabled", `{"log_file":""}`, "info", ""},
	}
	for _, tt := range tests {
		path := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(path, []byte(tt.json), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		// A save and reload must not change the settings.
		if err := Save(path, *cfg); err != nil {
			t.Fatal(err)
		}
		if cfg, err = Load(path); err != nil {
			t.Fatal(err)
		}
		if cfg.LogLevel != tt.level || cfg.LogFilePath() != tt.file {
			t.Errorf("%s: got %q %q", tt.name, cfg.LogLevel, cfg.LogFilePath())
		}
	}
}

func TestLogEnvOverride(t *testing.T) {
	t.Setenv("SERVERUS_LOG_LEVEL", "error")
	t.Setenv("SERVERUS_LOG_FILE", "")
	cfg := &Config{LogLevel: "info"} // no Server section
	cfg.EnvOverride()
	if cfg.LogLevel != "error" || cfg.LogFilePath() != "" {
		t.Errorf("got %q %q", cfg.LogLevel, cfg.LogFilePath())
	}
}
