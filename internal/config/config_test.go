package config

import (
	"os"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()
	if cfg.Version != "dev" {
		t.Errorf("Expected Version='dev', got=%q", cfg.Version)
	}
	if cfg.Mode != ModeUnconfigured {
		t.Errorf("Expected Mode=unconfigured, got=%q", cfg.Mode)
	}
	if cfg.Server == nil || cfg.Server.Port != defaultPort {
		t.Error("Server defaults not applied")
	}
	if cfg.Client == nil {
		t.Error("Client config should exist")
	}
}

func TestLoadFromFile(t *testing.T) {
	tmp, err := os.CreateTemp("", "serverus-config-*.json")
	if err != nil {
		t.Fatalf("os.CreateTemp: %v", err)
	}
	defer os.Remove(tmp.Name())

	write := `{
  "version": "1.0",
  "mode": "server",
  "server": {
    "port": 9000,
    "host": "127.0.0.1",
    "songs_dirs": {
      "clone-hero": "C:/Games/CloneHero/Songs"
    }
  },
  "client": {
    "server_url": "http://192.168.1.10:9000",
    "songs_dirs": {
      "clone-hero": "D:/MySync"
    }
  }
}`

	if _, err := tmp.WriteString(write); err != nil {
		t.Fatalf("write: %v", err)
	}
	tmp.Close()

	cfg, err := Load(tmp.Name())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Mode != ModeServer {
		t.Errorf("Mode=server expected, got=%q", cfg.Mode)
	}
	if cfg.Server.Port != 9000 {
		t.Errorf("Server port 9000 expected, got=%d", cfg.Server.Port)
	}

	client := cfg.Client
	if client == nil {
		t.Fatal("Client config missing")
	}
	if client.ServerURL != "http://192.168.1.10:9000" {
		t.Errorf("Client URL expected, got=%q", client.ServerURL)
	}

	if !cfg.IsConfigured() {
		t.Error("IsConfigured should be true")
	}
}
