package launcher

// Observe reports whether the game is running and, where it can be told, which
// program it runs: one that would be accepted to start it, or "".
//
// It finds the copies that are in none of the usual places, such as a portable
// one on another drive, which the caller remembers for when the game is closed.
func (l *Launcher) Observe(g Game, libraryDirs []string) (running bool, path string) {
	ids, err := l.Processes(g.Exe())
	if err != nil || len(ids) == 0 {
		return false, ""
	}
	if l.Image == nil {
		return true, ""
	}
	paths := make([]string, 0, len(ids))
	for _, id := range ids {
		if image, err := l.Image(id); err == nil {
			paths = append(paths, image)
		}
	}
	return true, firstUsable(g, paths, libraryDirs)
}
