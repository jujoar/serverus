package server

import (
	"context"
	"time"

	"serverus/internal/config"
	"serverus/internal/launcher"
)

// How often running games are looked for. A game is played far longer than this.
const watchEvery = 15 * time.Second

// WithProgramWatch looks for running games until ctx ends, so that the program
// of a portable copy is learned without anyone opening Settings.
func WithProgramWatch(ctx context.Context) Option {
	return func(s *server) { s.watch = ctx }
}

func (s *server) watchPrograms(ctx context.Context) {
	ticker := time.NewTicker(watchEvery)
	defer ticker.Stop()
	for {
		for _, g := range launcher.Games {
			s.look(g)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// seenProgram is where the settings say the game was last seen.
func seenProgram(s *config.LaunchSettings, g launcher.Game) *string {
	if g == launcher.YARG {
		return &s.YargSeen
	}
	return &s.CloneHeroSeen
}

// look reports whether the game runs, and remembers where its program is.
func (s *server) look(g launcher.Game) bool {
	running, path := s.launcher.Observe(g, s.libraryDirs())
	live := s.cfg.Live()
	// Nothing is saved before setup, which is what creates the config file.
	if path == "" || path == *seenProgram(&live.LaunchSettings, g) || s.mode() == config.ModeUnconfigured {
		return running
	}
	err := s.storeSetting(func(c *config.Config) { *seenProgram(&c.LaunchSettings, g) = path },
		func(l *config.Live) { *seenProgram(&l.LaunchSettings, g) = path })
	if err != nil {
		s.logger.Warn("remember the program of a running game", "game", g, "err", err)
	} else {
		s.logger.Info("found a running game", "game", g, "path", path)
	}
	return running
}
