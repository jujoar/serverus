// Package launcher starts the rhythm games installed on this computer. What it
// starts is only ever a file called as the game is: one found here, or one an
// admin of this computer has named. No request says what to run or how.
package launcher

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"

	"serverus/internal/process"
)

// Game is one of the games that can be started.
type Game string

// The games, as requests spell them.
const (
	CloneHero Game = "clone_hero"
	YARG      Game = "yarg"
)

// Games lists them in the order they are shown.
var Games = []Game{CloneHero, YARG}

var infos = map[Game]struct{ name, exe string }{
	CloneHero: {"Clone Hero", "Clone Hero.exe"},
	YARG:      {"YARG", "YARG.exe"},
}

// Valid reports whether g is a known game.
func (g Game) Valid() bool { return slices.Contains(Games, g) }

// Name is what the game is called.
func (g Game) Name() string { return infos[g].name }

// Exe is the file name of the game's program.
func (g Game) Exe() string { return infos[g].exe }

var (
	// ErrUnknownGame is returned for anything but one of Games.
	ErrUnknownGame = errors.New("unknown game")
	// ErrNotFound means that there is no program to start.
	ErrNotFound = errors.New("the game was not found on this computer")
)

// Settings are this computer's, as they are when a game is looked for.
type Settings struct {
	CloneHeroPath string // the admin's; empty: the detected one
	YARGPath      string
	YARGChannel   string   // "release", "nightly" or empty for the first installed
	InstallDirs   []string // Clone Hero's, from the registry
	LibraryDirs   []string // songs folders, which no program is started from
	// Where each game was last seen running, for when it is found nowhere else.
	CloneHeroSeen string
	YARGSeen      string
}

// Target is what starting a game would run.
type Target struct {
	Path     string   // empty if there is nothing to start
	Detected string   // the one found here, whatever the admin's says
	Problem  string   // the error code of the admin's path; empty if it is fine
	Args     []string // never from a request
}

// Result is what a launch did.
type Result struct {
	Running bool // it already was, so nothing was started
	Focused bool // and its window was brought to the front
}

// Launcher starts games. The functions are replaced by tests, which start none.
type Launcher struct {
	Env       func(string) string
	Processes func(exe string) ([]uint32, error)
	Start     func(path string, args []string) error
	Focus     func(processIDs []uint32) bool
	Image     func(processID uint32) (string, error) // the program a process runs; may be nil
	Drives    func() []string                        // the roots of the fixed drives; may be nil

	mu sync.Mutex // one launch at a time, so that two clicks start one game
}

// New returns the Launcher of this computer.
func New() *Launcher {
	return &Launcher{Env: os.Getenv, Processes: process.IDs, Start: start, Focus: focus,
		Image: process.Path, Drives: fixedDrives}
}

// Running reports whether the game is running on this computer.
func (l *Launcher) Running(g Game) bool {
	ids, err := l.Processes(g.Exe())
	return err == nil && len(ids) > 0
}

// Find says what starting the game would run. The admin's path, if there is
// one, is used or nothing is.
func (l *Launcher) Find(g Game, s Settings) Target {
	var t Target
	var override, downloads string
	switch g {
	case CloneHero:
		override = s.CloneHeroPath
		t.Detected = firstUsable(g, append(l.cloneHeroPaths(s), s.CloneHeroSeen), s.LibraryDirs)
	case YARG:
		override = s.YARGPath
		candidates, known := l.yargPaths(s)
		downloads = known
		t.Detected = firstUsable(g, append(candidates, s.YARGSeen), s.LibraryDirs)
	default:
		return t
	}
	if override == "" {
		t.Path = t.Detected
	} else if t.Problem = CheckExe(override, g, s.LibraryDirs); t.Problem == "" {
		t.Path = override
	}
	if g == YARG {
		if downloads == "" {
			downloads = installRoot(t.Path)
		}
		// Without it YARG does not find the songs its launcher installed.
		if downloads != "" {
			t.Args = []string{"-download-location", downloads}
		}
	}
	return t
}

// Launch starts the game, or brings it forward if it is running already: YARG
// would start a second time.
func (l *Launcher) Launch(g Game, s Settings) (Result, error) {
	if !g.Valid() {
		return Result{}, ErrUnknownGame
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	ids, err := l.Processes(g.Exe())
	if err != nil { // not knowing is no reason to start another
		return Result{}, fmt.Errorf("check for a running %s: %w", g.Name(), err)
	}
	if len(ids) > 0 {
		return Result{Running: true, Focused: l.Focus(ids)}, nil
	}
	t := l.Find(g, s)
	if t.Path == "" {
		return Result{}, ErrNotFound
	}
	if err := l.Start(t.Path, t.Args); err != nil {
		return Result{}, fmt.Errorf("start %s: %w", g.Name(), err)
	}
	return Result{}, nil
}
