package updater

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"serverus/internal/diskspace"
)

const (
	portableName = "Serverus.exe"
	tempPattern  = "serverus-update-"
)

// Installed reports whether the installer put exe where it is.
func Installed(exe string) bool {
	for _, mark := range []string{"unins000.exe", "installed.ini"} {
		if _, err := os.Stat(filepath.Join(filepath.Dir(exe), mark)); err == nil {
			return true
		}
	}
	return false
}

// Install downloads, verifies and applies the newest release in the background;
// Status follows it. busy says whether transfers are running, which a restart
// would cut off.
func (s *Service) Install(ctx context.Context, busy func(context.Context) (bool, error)) error {
	if !s.opts.Supported {
		return coded(CodeUnsupported, errors.New("updates cannot be installed on this computer"))
	}
	if err := idle(ctx, busy); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.status.State != StateIdle && s.status.State != StateFailed:
		return coded(CodeInProgress, errors.New("an update is already being installed"))
	case !s.status.Available:
		return coded(CodeUpToDate, errors.New("there is no newer version"))
	}
	release := s.status.Latest
	s.status.State, s.status.Progress, s.status.Error = StateDownloading, 0, ""
	s.jobs.Go(func() {
		if err := s.install(release, busy); err != nil {
			slog.Error("update failed", "version", release.Version, "err", err)
			s.update(func(st *Status) { st.State, st.Error = StateFailed, Code(err) })
		}
	})
	return nil
}

func idle(ctx context.Context, busy func(context.Context) (bool, error)) error {
	active, err := busy(ctx)
	if err != nil {
		return err
	}
	if active {
		return coded(CodeBusy, errors.New("downloads or sync transfers are in progress"))
	}
	return nil
}

func (s *Service) install(release *Release, busy func(context.Context) (bool, error)) (err error) {
	name := portableName
	if s.Status().Installed {
		name = "Serverus-Setup-" + release.Version + ".exe"
	}
	dir, err := os.MkdirTemp(s.opts.TempDir, tempPattern+"*")
	if err != nil {
		return err
	}
	// The files of a failed update go at once; a running installer keeps its own.
	defer func() {
		if err != nil {
			os.RemoveAll(dir)
		}
	}()

	sumsPath := filepath.Join(dir, sumsName)
	if _, err := s.download(s.ctx, release, sumsName, sumsPath, maxSums, nil); err != nil {
		return err
	}
	sums, err := os.ReadFile(sumsPath)
	if err != nil {
		return err
	}
	want, ok := checksum(sums, name)
	if !ok {
		return coded(CodeBadRelease, fmt.Errorf("%s does not list %s", sumsName, name))
	}
	if size := release.assets[name].Size; size > 0 {
		if err := diskspace.CheckSpace(dir, uint64(size)); err != nil {
			return coded(CodeDiskFull, err)
		}
	}
	file := filepath.Join(dir, name)
	got, err := s.download(s.ctx, release, name, file, maxAsset, func(percent int) {
		s.update(func(st *Status) { st.Progress = percent })
	})
	if err != nil {
		return err
	}
	if got != want {
		return coded(CodeChecksum, fmt.Errorf("SHA-256 of %s is %s, want %s", name, got, want))
	}
	// Something may have started while it downloaded.
	if err := idle(s.ctx, busy); err != nil {
		return err
	}
	s.update(func(st *Status) { st.State = StateInstalling })
	s.remember()
	slog.Info("installing update", "version", release.Version, "installed", s.Status().Installed)
	if s.Status().Installed {
		return s.runInstaller(file)
	}
	if err := swap(s.opts.Exe, file); err != nil {
		return err
	}
	os.RemoveAll(dir)
	s.mu.Lock()
	s.status.State, s.relaunch = StateRestarting, true
	s.mu.Unlock()
	s.opts.Quit()
	return nil
}

// runInstaller starts the setup, which closes this process, replaces it and
// starts the new one (see scripts/installer.iss). Serverus keeps running until
// then, so a declined Windows prompt leaves it as it was. If the setup ends
// while this process is still here, it has not updated.
func (s *Service) runInstaller(setup string) error {
	log, err := filepath.Abs("update-setup.log") // in the data folder
	if err != nil {
		return err
	}
	args := []string{"/SP-", "/SILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/CLOSEAPPLICATIONS",
		"/DIR=" + filepath.Dir(s.opts.Exe), "/LOG=" + log}
	for _, a := range s.relaunchArgs() {
		args = append(args, "/SERVERUSARG="+a)
	}
	wait, err := s.opts.Start(setup, args...)
	if err != nil {
		return coded(CodeInstaller, err)
	}
	err = wait()
	return coded(CodeInstaller, errors.Join(errors.New("the installer ended without updating"), err))
}

// remember keeps what the restart is about to close.
func (s *Service) remember() {
	if s.opts.Restore == nil {
		return
	}
	restore := s.opts.Restore()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.restore = restore
}

// restartArgs are the flags of this run, and those that restore its window.
func (s *Service) restartArgs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append(s.opts.Args[:len(s.opts.Args):len(s.opts.Args)], s.restore...)
}

// relaunchArgs are restartArgs, and the flag that keeps the new process from
// opening another window of the browser.
func (s *Service) relaunchArgs() []string {
	return append(s.restartArgs(), AfterUpdateFlag)
}

// AfterUpdateFlag is passed to the version that an update starts.
const AfterUpdateFlag = "-after-update"

// Wait returns once no installation is running.
func (s *Service) Wait() { s.jobs.Wait() }
