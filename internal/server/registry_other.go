//go:build !windows

package server

// cloneHeroInstallDirs finds nothing: there is no registry outside Windows.
func cloneHeroInstallDirs() []string { return nil }
