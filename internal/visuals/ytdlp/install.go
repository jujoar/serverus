package ytdlp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"serverus/internal/diskspace"
)

const tempPrefix = ".serverus-tool-"

// The states of an install.
const (
	JobIdle    = "idle"
	JobRunning = "running"
	JobDone    = "done"
	JobFailed  = "failed"
)

// Job is the install or update under way, or the last one.
type Job struct {
	State string `json:"state"`
	Step  string `json:"step,omitempty"` // yt-dlp or deno
	Bytes int64  `json:"bytes"`
	Total int64  `json:"total"` // 0 if unknown
	Code  string `json:"code,omitempty"`
}

// Errors that refuse a change, each with the code the UI words.
var (
	ErrBusy        = errors.New("the tools are in use")
	ErrUnsupported = errors.New("Serverus cannot install the tools on this system")
	ErrNotManaged  = errors.New("Serverus did not install yt-dlp")
)

// Code is the code of an error of this package.
func Code(err error) string {
	switch {
	case errors.Is(err, ErrBusy):
		return "tools_busy"
	case errors.Is(err, ErrUnsupported):
		return "tools_unsupported"
	case errors.Is(err, ErrNotManaged):
		return "tools_not_managed"
	case errors.Is(err, ErrChecksum):
		return "tools_checksum"
	case diskspace.IsDiskFull(err):
		return "tools_disk_full"
	case errors.Is(err, errRelease):
		return "tools_download"
	}
	return "tools_failed"
}

// Job is the state of the install.
func (m *Manager) Job() Job {
	m.mu.Lock()
	defer m.mu.Unlock()
	job := m.job
	if job.State == "" {
		job.State = JobIdle
	}
	return job
}

// Installing reports whether an install is running.
func (m *Manager) Installing() bool { return m.Job().State == JobRunning }

// Use waits for an install to end, then keeps the tools from being changed until
// release is called.
func (m *Manager) Use(ctx context.Context) (release func(), err error) {
	for {
		m.mu.Lock()
		if m.job.State != JobRunning {
			m.inUse++
			m.mu.Unlock()
			return func() {
				m.mu.Lock()
				defer m.mu.Unlock()
				m.inUse--
			}, nil
		}
		m.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func (m *Manager) change(apply func(*Job)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	apply(&m.job)
}

// Install downloads what is missing, in the background. With update it instead
// replaces Serverus's own yt-dlp with the latest. done is called at its end.
func (m *Manager) Install(ctx context.Context, update bool, done func(error)) error {
	if !m.supported() {
		return ErrUnsupported
	}
	if update && !isFile(m.exe("yt-dlp")) {
		return ErrNotManaged
	}
	needYtDlp := update || !m.ytdlp(ctx).Installed
	needRuntime := !update && !m.jsRuntime(ctx).Installed

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.job.State == JobRunning || m.inUse > 0 {
		return ErrBusy
	}
	m.job = Job{State: JobRunning}
	go func() {
		// Not the request's context: the install goes on without the page.
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		err := m.install(ctx, needYtDlp, needRuntime)
		m.change(func(j *Job) {
			j.State = JobDone
			if err != nil {
				j.State, j.Code = JobFailed, Code(err)
			}
		})
		done(err)
	}()
	return nil
}

func (m *Manager) install(ctx context.Context, needYtDlp, needRuntime bool) error {
	if err := os.MkdirAll(m.Dir, 0o755); err != nil {
		return err
	}
	m.sweep()
	step := func(name string) func(int64, int64) {
		m.change(func(j *Job) { j.Step, j.Bytes, j.Total = name, 0, 0 })
		return func(done, total int64) { m.change(func(j *Job) { j.Bytes, j.Total = done, total }) }
	}
	if needYtDlp {
		if err := m.installYtDlp(ctx, step("yt-dlp")); err != nil {
			return fmt.Errorf("install yt-dlp: %w", err)
		}
	}
	if needRuntime {
		if err := m.installDeno(ctx, step("deno")); err != nil {
			return fmt.Errorf("install Deno: %w", err)
		}
	}
	return nil
}

func (m *Manager) installYtDlp(ctx context.Context, progress func(int64, int64)) error {
	latest, err := m.latest(ctx, "yt-dlp/yt-dlp")
	if err != nil {
		return err
	}
	target := m.exe("yt-dlp")
	if isFile(target) && m.ytdlp(ctx).Version == latest.Tag {
		return nil // up to date
	}
	name := "yt-dlp.exe"
	if m.GOARCH == "arm64" {
		name = "yt-dlp_arm64.exe"
	}
	tmp, err := m.fetch(ctx, latest, name, "SHA2-256SUMS", progress)
	if err != nil {
		return err
	}
	defer os.Remove(tmp) // gone already after the rename
	return os.Rename(tmp, target)
}

func (m *Manager) installDeno(ctx context.Context, progress func(int64, int64)) error {
	latest, err := m.latest(ctx, "denoland/deno")
	if err != nil {
		return err
	}
	arch := "x86_64"
	if m.GOARCH == "arm64" {
		arch = "aarch64"
	}
	name := "deno-" + arch + "-pc-windows-msvc.zip"
	archive, err := m.fetch(ctx, latest, name, name+".sha256sum", progress)
	if err != nil {
		return err
	}
	defer os.Remove(archive)
	return extractOne(archive, filepath.Base(m.exe("deno")), m.exe("deno"))
}
