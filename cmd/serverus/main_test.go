package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"serverus/internal/config"
)

func TestLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	cfg, err := loadConfig(path)
	if err != nil || cfg.Mode != config.ModeUnconfigured || cfg.Server.Port != 8080 || cfg.Server.Host != "localhost" {
		t.Fatalf("missing file: %+v, %v", cfg, err)
	}

	load := func(json string) (*config.Config, error) {
		if err := os.WriteFile(path, []byte(json), 0o644); err != nil {
			t.Fatal(err)
		}
		return loadConfig(path)
	}
	cfg, err = load(`{"mode":"client","server":{"port":9000,"host":"0.0.0.0","songs_dirs":{"clone-hero":"x"}}}`)
	if err != nil || len(cfg.Server.SongsDirs) != 0 {
		t.Errorf("client mode must not expose songs: %+v, %v", cfg, err)
	}
	if _, err := load(`{"mode":"Server"}`); err == nil {
		t.Error("unknown mode accepted")
	}
}

func TestServeAndShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	}()

	res, err := http.Get("http://" + ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("serve: %v", err)
	}
}
