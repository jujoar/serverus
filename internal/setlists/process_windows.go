package setlists

import "serverus/internal/process"

// gameProcess is the program that loads setlists as it starts.
const gameProcess = "Clone Hero.exe"

// GameRunning reports whether Clone Hero is running on this computer.
func GameRunning() bool { return processRunning(gameProcess) }

func processRunning(name string) bool {
	ids, err := process.IDs(name)
	return err == nil && len(ids) > 0
}

// YargRunning reports whether YARG is running on this computer. It loads its
// playlists only as it starts.
func YargRunning() bool { return processRunning("YARG.exe") }
