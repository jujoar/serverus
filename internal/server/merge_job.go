package server

import (
	"archive/zip"
	"context"
	"errors"
	"io/fs"
	"net/http"
	"sync"

	"serverus/internal/diskspace"
	"serverus/internal/recycle"
	"serverus/internal/scanner"
	"serverus/internal/visuals"
)

// The states of a merge job.
const (
	mergeIdle    = "idle"
	mergeRunning = "running"
	mergeDone    = "done"
	mergeFailed  = "failed"
)

type mergeJob struct {
	State      string          `json:"state"`
	Done       int             `json:"done"`
	Total      int             `json:"total"`
	Bytes      int64           `json:"bytes"`
	TotalBytes int64           `json:"total_bytes"`
	Result     *visuals.Result `json:"result,omitempty"`
	Code       string          `json:"code,omitempty"` // why it failed
}

// merges holds the one previewed pack and the one job of a node. The zero value
// is ready.
type merges struct {
	mu      sync.Mutex
	pending *mergeSource
	job     mergeJob
}

func (m *merges) running() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.job.State == mergeRunning
}

// hold keeps a preview, dropping the one before it.
func (m *merges) hold(src *mergeSource) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pending.discard()
	m.pending = src
}

func (m *merges) status() mergeJob {
	m.mu.Lock()
	defer m.mu.Unlock()
	job := m.job
	if job.State == "" {
		job.State = mergeIdle
	}
	return job
}

func (m *merges) update(change func(*mergeJob)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	change(&m.job)
}

// begin takes the preview of token and marks a job running; it returns an error
// code if it cannot.
func (m *merges) begin(token string, overwrite bool) (*mergeSource, string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch {
	case m.job.State == mergeRunning:
		return nil, "merge_busy"
	case m.pending == nil || m.pending.token != token:
		return nil, "merge_expired"
	}
	src := m.pending
	m.pending = nil
	m.job = mergeJob{State: mergeRunning, Total: len(src.plan.Matches), TotalBytes: src.plan.Bytes(overwrite)}
	return src, ""
}

// claim marks the job of an unpreviewed pack as running; false if one is.
func (m *merges) claim(src *mergeSource) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.job.State == mergeRunning {
		return false
	}
	m.job = mergeJob{State: mergeRunning, Total: len(src.plan.Matches), TotalBytes: src.plan.Bytes(false)}
	return true
}

// applyMerge starts extracting a previewed pack. It can take long, so it runs on
// its own and mergeStatus tells how far it is.
func (s *server) applyMerge(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) {
		return
	}
	var req struct {
		Token     string `json:"token"`
		Overwrite bool   `json:"overwrite"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	root, ok := s.mergeTarget(w)
	if !ok {
		return
	}
	src, code := s.merges.begin(req.Token, req.Overwrite)
	if code != "" {
		writeErrorCode(w, http.StatusConflict, code, "preview the file again")
		return
	}
	s.importing.Add(1) // an update must not restart the server now
	go func() {
		defer s.importing.Add(-1)
		s.finishMerge(src, root, req.Overwrite)
	}()
	writeJSON(w, http.StatusAccepted, s.merges.status())
}

func mergeCode(err error) string {
	switch {
	case errors.Is(err, recycle.ErrUnavailable) || errors.Is(err, recycle.ErrFailed):
		return recycleCode(err)
	case diskspace.IsDiskFull(err):
		return "visual_disk_full"
	case errors.Is(err, fs.ErrNotExist) || errors.Is(err, errSongChanged):
		return "song_changed"
	}
	return "merge_failed"
}

// merge extracts the videos of a pack and indexes the songs they went into.
func (s *server) merge(src *mergeSource, root string, overwrite bool) (result visuals.Result, err error) {
	defer src.discard() // after the archive is closed
	zr, err := zip.OpenReader(src.path)
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return result, err
	}
	defer zr.Close()
	result, err = visuals.Apply(context.Background(), &zr.Reader, src.plan, overwrite, visuals.Applier{
		TempDir: root,
		Folder:  func(m visuals.Match) (string, error) { return songFolder(root, m.Path) },
		Discard: s.discard,
		Lock:    scanner.Lock,
		Progress: func(done int, bytes int64) {
			s.merges.update(func(j *mergeJob) { j.Done, j.Bytes = done, bytes })
		},
	})
	for i := range result.Failures {
		f := &result.Failures[i]
		f.Code = mergeCode(f.Err)
		plain(&f.Title)
		s.logger.Warn("video not merged", "title", f.Title, "err", f.Err)
	}
	// Also after a failure: what was added before it is there.
	if result.Added > 0 {
		if _, scanErr := scanner.ScanAndSync(context.Background(), s.store, "clone-hero", root); scanErr != nil {
			s.logger.Error("index merged videos", "err", scanErr)
		}
		s.triggerSync()
	}
	return result, err
}

// finishMerge merges a claimed pack and records how it ended.
func (s *server) finishMerge(src *mergeSource, root string, overwrite bool) (result visuals.Result, err error) {
	err = errors.New("merge stopped")
	defer func() {
		if p := recover(); p != nil {
			s.logger.Error("panic in merge", "panic", p)
		}
		s.merges.update(func(j *mergeJob) {
			j.State, j.Result = mergeDone, &result
			if err != nil {
				j.State, j.Code = mergeFailed, mergeCode(err)
			}
		})
	}()
	result, err = s.merge(src, root, overwrite)
	if err != nil {
		s.logger.Error("merge failed", "err", err)
	}
	s.logger.Info("videos merged", "added", result.Added, "skipped", result.Skipped, "failed", result.Failed)
	return result, err
}

func (s *server) mergeStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.merges.status())
}

// discardMerge drops a preview that will not be applied.
func (s *server) discardMerge(w http.ResponseWriter, _ *http.Request) {
	s.merges.hold(nil)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
