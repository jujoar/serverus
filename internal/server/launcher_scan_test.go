package server

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"

	"serverus/internal/config"
	"serverus/internal/launcher"
)

const scanURL = "/api/launcher/scan"

func TestRescanIsForAdmins(t *testing.T) {
	s := launchSetup(t)
	wantStatus(t, send(s.h, "POST", scanURL, "", ""), http.StatusUnauthorized)
	wantStatus(t, send(s.h, "POST", scanURL, s.user, ""), http.StatusForbidden)
	wantStatus(t, send(s.h, "GET", scanURL, s.admin, ""), http.StatusMethodNotAllowed)
	if view := decode[launcherView](t, send(s.h, "POST", scanURL, s.admin, ""), 200); len(view.Games) != 2 {
		t.Errorf("scan %+v", view)
	}
}

func TestRunningGameIsRemembered(t *testing.T) {
	s := launchSetup(t)
	portable := filepath.Join(s.games, "Clone Hero.exe")
	if view := decode[launcherView](t, send(s.h, "POST", scanURL, s.admin, ""), 200); view.Games[0].Detected != "" {
		t.Fatalf("found while closed: %+v", view.Games[0])
	}
	s.fake.Image = func(uint32) (string, error) { return portable, nil }
	s.fake.Processes = func(exe string) ([]uint32, error) {
		if exe == "Clone Hero.exe" {
			return []uint32{42}, nil
		}
		return nil, nil
	}
	view := decode[launcherView](t, send(s.h, "POST", scanURL, s.admin, ""), 200)
	if got := view.Games[0]; got.Detected != portable || !got.Running || !got.Available || got.Path != "" {
		t.Errorf("while running: %+v", got)
	}
	if view.Games[1].Detected != "" {
		t.Errorf("the other game: %+v", view.Games[1])
	}
	saved, err := config.Load(s.configPath)
	if err != nil || saved.CloneHeroSeen != portable || saved.YargSeen != "" || saved.NodeName != "PC" {
		t.Errorf("file %+v, %v", saved, err)
	}

	s.fake.Processes = func(string) ([]uint32, error) { return nil, nil }
	view = decode[launcherView](t, send(s.h, "POST", scanURL, s.admin, ""), 200)
	if got := view.Games[0]; got.Detected != portable || got.Running {
		t.Errorf("after it closed: %+v", got)
	}
}

func TestNothingIsSavedBeforeSetup(t *testing.T) {
	s := launchSetup(t)
	s.fake.Image = func(uint32) (string, error) { return filepath.Join(s.games, "Clone Hero.exe"), nil }
	s.fake.Processes = func(string) ([]uint32, error) { return []uint32{42}, nil }
	srv := &server{cfg: &config.Config{Mode: config.ModeUnconfigured}, launcher: s.fake, configPath: s.configPath}
	if !srv.look(launcher.CloneHero) {
		t.Error("not seen running")
	}
	if saved, err := config.Load(s.configPath); err != nil || saved.CloneHeroSeen != "" {
		t.Errorf("file %+v, %v", saved, err)
	}
}

func TestProgramWatchEndsWithItsContext(t *testing.T) {
	s := launchSetup(t)
	looked := 0
	s.fake.Processes = func(string) ([]uint32, error) { looked++; return nil, nil }
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	srv := &server{cfg: s.cfg, launcher: s.fake}
	srv.watchPrograms(ctx) // looks once, and returns
	if looked != 2 {
		t.Errorf("looked %d times", looked)
	}
}
