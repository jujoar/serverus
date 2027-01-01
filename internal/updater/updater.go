// Package updater finds new releases on GitHub and installs them, after
// checking them against the release's SHA256SUMS.txt.
package updater

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"
)

// States of an installation.
const (
	StateIdle        = "idle"
	StateDownloading = "downloading"
	StateInstalling  = "installing" // the installer, or the file swap, is at work
	StateRestarting  = "restarting"
	StateFailed      = "failed"
)

const (
	firstCheck = 15 * time.Second
	checkEvery = 24 * time.Hour
)

// Options is what a Service needs; zero fields take their defaults.
type Options struct {
	Current string
	Exe     string
	Args    []string // the flags to start the new version with
	Quit    func()   // shuts Serverus down, so that Relaunch can start it again
	// Restore gives more flags for the new version, which bring back what the
	// restart closes. It is read just before that; nil: none.
	Restore func() []string

	Endpoint  string
	Client    *http.Client
	AllowURL  func(*url.URL) bool // where assets may be downloaded from
	TempDir   string
	Supported bool // this computer can install updates
	Start     func(name string, args ...string) (wait func() error, err error)
}

// Status is what the UI shows.
type Status struct {
	Current    string    `json:"current"`
	Installed  bool      `json:"installed"` // by the installer, rather than portable
	Supported  bool      `json:"supported"`
	CheckedAt  time.Time `json:"checked_at,omitzero"` // the last successful check
	CheckError string    `json:"check_error,omitempty"`
	Latest     *Release  `json:"latest,omitempty"`
	Available  bool      `json:"available"`
	State      string    `json:"state"`
	Progress   int       `json:"progress"` // percent downloaded
	Error      string    `json:"error,omitempty"`
}

// Service checks for releases and installs them.
type Service struct {
	ctx  context.Context
	opts Options

	checking sync.Mutex // one check at a time; guards etag
	etag     string
	jobs     sync.WaitGroup

	mu       sync.Mutex // guards status, relaunch and restore
	status   Status
	relaunch bool
	restore  []string // what Options.Restore gave
}

// New returns a Service whose installations stop with ctx.
func New(ctx context.Context, opts Options) *Service {
	if opts.Endpoint == "" {
		opts.Endpoint = DefaultEndpoint
	}
	if opts.AllowURL == nil {
		opts.AllowURL = func(u *url.URL) bool { return u.Scheme == "https" && u.Host == "github.com" }
		opts.Supported = runtime.GOOS == "windows" && runtime.GOARCH == "amd64" // what is released
	}
	if opts.Client == nil {
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.ResponseHeaderTimeout = 30 * time.Second
		// GitHub redirects downloads to its file servers, which must be HTTPS too.
		opts.Client = &http.Client{Transport: transport, CheckRedirect: httpsOnly}
	}
	if opts.TempDir == "" {
		opts.TempDir = os.TempDir()
	}
	if opts.Start == nil {
		opts.Start = func(name string, args ...string) (func() error, error) {
			cmd := exec.Command(name, args...)
			return cmd.Wait, cmd.Start()
		}
	}
	return &Service{ctx: ctx, opts: opts, status: Status{Current: opts.Current, State: StateIdle,
		Installed: Installed(opts.Exe), Supported: opts.Supported}}
}

// Status returns a snapshot.
func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

func (s *Service) update(change func(*Status)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	change(&s.status)
}

// Check asks GitHub for the newest release. A failure keeps what was known.
func (s *Service) Check(ctx context.Context) error {
	s.checking.Lock()
	defer s.checking.Unlock()
	release, etag, err := s.fetch(ctx, s.Status().Latest, s.etag)
	if err != nil {
		s.update(func(st *Status) { st.CheckError = Code(err) })
		return err
	}
	s.etag = etag
	s.update(func(st *Status) {
		st.Latest, st.CheckedAt, st.CheckError = release, time.Now().UTC(), ""
		st.Available = release != nil && newer(release.Version, st.Current)
	})
	return nil
}

// Run checks shortly after the start and then daily, while enabled says so,
// until ctx is canceled.
func (s *Service) Run(ctx context.Context, enabled func() bool) {
	timer := time.NewTimer(firstCheck)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		if enabled() {
			if err := s.Check(ctx); err != nil && ctx.Err() == nil {
				slog.Warn("update check failed", "err", err)
			}
		}
		timer.Reset(checkEvery)
	}
}
