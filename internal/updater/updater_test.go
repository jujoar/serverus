package updater

import (
	"context"
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestPortableSwapAndRelaunch(t *testing.T) {
	f := newFixture(t, newGitHub(t, "v1.3.0"), false)
	status := f.install(t, notBusy)
	if status.State != StateRestarting || status.Installed || status.Progress != 100 || !f.quit {
		t.Fatalf("status = %+v, quit %v", status, f.quit)
	}
	if read(t, f.exe) != "new portable exe" || read(t, f.exe+oldSuffix) != "old exe" ||
		read(t, f.exe+newSuffix) != "<missing>" || len(f.leftovers()) != 0 {
		t.Fatalf("files: exe %q, leftovers %v", read(t, f.exe), f.leftovers())
	}
	if len(f.started) != 0 {
		t.Fatal("started before shutting down")
	}
	if err := f.Relaunch(); err != nil {
		t.Fatal(err)
	}
	want := []string{"-no-browser=true", "-kiosk=true", "-after-update"}
	if len(f.started) != 1 || f.started[0].name != f.exe || !slices.Equal(f.started[0].args, want) {
		t.Fatalf("started = %+v", f.started)
	}
	if err := f.Relaunch(); err != nil || len(f.started) != 1 {
		t.Fatal("relaunched twice")
	}

	Cleanup(f.exe, f.opts.TempDir, 1, 0)
	if read(t, f.exe+oldSuffix) != "<missing>" {
		t.Error(".old was not removed")
	}
}

func TestRelaunchFailureRestoresTheOldVersion(t *testing.T) {
	f := newFixture(t, newGitHub(t, "v1.3.0"), false)
	f.install(t, notBusy)
	f.fail = 1
	if err := f.Relaunch(); err == nil {
		t.Fatal("no error")
	}
	if read(t, f.exe) != "old exe" || len(f.started) != 2 || slices.Contains(f.started[1].args, AfterUpdateFlag) {
		t.Fatalf("exe %q, started %+v", read(t, f.exe), f.started)
	}
}

func TestRejectsBadDownloads(t *testing.T) {
	for name, c := range map[string]struct {
		sums, code string
	}{
		"tampered digest": {fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte("other")), portableName), CodeChecksum},
		"no entry":        {fmt.Sprintf("%x  Other.exe\n", sha256.Sum256(nil)), CodeBadRelease},
		"malformed entry": {"abc  " + portableName + "\n", CodeBadRelease},
	} {
		gh := newGitHub(t, "v1.3.0")
		gh.sums = c.sums
		f := newFixture(t, gh, false)
		status := f.install(t, notBusy)
		if status.State != StateFailed || status.Error != c.code || f.quit {
			t.Errorf("%s: %+v", name, status)
		}
		if read(t, f.exe) != "old exe" || read(t, f.exe+oldSuffix) != "<missing>" || len(f.leftovers()) != 0 {
			t.Errorf("%s: left %v", name, f.leftovers())
		}
	}

	gh := newGitHub(t, "v1.3.0")
	delete(gh.files, portableName)
	if status := newFixture(t, gh, false).install(t, notBusy); status.Error != CodeBadRelease {
		t.Errorf("missing asset: %+v", status)
	}
}

func TestBusyGuard(t *testing.T) {
	f := newFixture(t, newGitHub(t, "v1.3.0"), false)
	f.check(t)
	busy := func(context.Context) (bool, error) { return true, nil }
	before := len(f.gh.requests)
	if err := f.Install(ctx, busy); Code(err) != CodeBusy || len(f.gh.requests) != before {
		t.Fatalf("busy: %v", err)
	}
	// A transfer that starts while the update downloads stops it too.
	calls := 0
	later := func(context.Context) (bool, error) { calls++; return calls > 1, nil }
	status := f.install(t, later)
	if status.State != StateFailed || status.Error != CodeBusy || read(t, f.exe) != "old exe" {
		t.Fatalf("became busy: %+v", status)
	}
	// A failed update can be tried again.
	if status := f.install(t, notBusy); status.State != StateRestarting {
		t.Fatalf("retry: %+v", status)
	}
}

func TestInstalledDetection(t *testing.T) {
	for mark, want := range map[string]bool{"": false, "unins000.exe": true, "installed.ini": true, "config.json": false} {
		dir := t.TempDir()
		if mark != "" {
			write(t, filepath.Join(dir, mark), "")
		}
		if got := Installed(filepath.Join(dir, portableName)); got != want {
			t.Errorf("Installed with %q = %v", mark, got)
		}
	}
}

func TestInstalledModeRunsTheSetup(t *testing.T) {
	f := newFixture(t, newGitHub(t, "v1.3.0"), true)
	status := f.install(t, notBusy)
	// The fake setup ends while Serverus still runs, as when Windows' prompt is declined.
	if status.State != StateFailed || status.Error != CodeInstaller || !status.Installed || f.quit {
		t.Fatalf("status = %+v", status)
	}
	if len(f.started) != 1 || filepath.Base(f.started[0].name) != "Serverus-Setup-1.3.0.exe" {
		t.Fatalf("started = %+v", f.started)
	}
	args := f.started[0].args
	for _, want := range []string{"/SP-", "/SILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/CLOSEAPPLICATIONS",
		"/DIR=" + filepath.Dir(f.exe), "/SERVERUSARG=-no-browser=true", "/SERVERUSARG=-kiosk=true",
		"/SERVERUSARG=-after-update"} {
		if !slices.Contains(args, want) {
			t.Errorf("no %s in %v", want, args)
		}
	}
	if read(t, f.exe) != "old exe" || len(f.leftovers()) != 0 {
		t.Errorf("left %v", f.leftovers())
	}
}

// What the restart closes comes back: Restore's flags reach the new version.
func TestRestoreFlagsReachTheNewVersion(t *testing.T) {
	window := func() []string { return []string{"-reopen-window=kiosk"} }
	portable := newFixture(t, newGitHub(t, "v1.3.0"), false)
	portable.opts.Restore = window
	portable.install(t, notBusy)
	if err := portable.Relaunch(); err != nil {
		t.Fatal(err)
	}
	want := []string{"-no-browser=true", "-kiosk=true", "-reopen-window=kiosk", "-after-update"}
	if len(portable.started) != 1 || !slices.Equal(portable.started[0].args, want) {
		t.Errorf("portable started = %+v", portable.started)
	}

	installed := newFixture(t, newGitHub(t, "v1.3.0"), true)
	installed.opts.Restore = window
	installed.install(t, notBusy)
	if !slices.Contains(installed.started[0].args, "/SERVERUSARG=-reopen-window=kiosk") {
		t.Errorf("setup args = %v", installed.started[0].args)
	}
}
