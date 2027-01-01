package setlists

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"strings"
	"sync"

	"serverus/internal/db"
)

// GameID is the game whose setlist files are kept.
const GameID = "clone-hero"

// Folder says whether setlist files can be kept on this computer.
type Folder string

const (
	FolderOK         Folder = "ok"
	FolderMissing    Folder = "missing" // as where Clone Hero has never run
	FolderUnwritable Folder = "unwritable"
)

// State is how a setlist's file stands.
type State string

const (
	StateSynced     State = "synced"
	StateChanged    State = "changed"    // edited outside Serverus, and left so
	StateUnreadable State = "unreadable" // not a setlist any more, and left so
	StateError      State = "error"      // could not be written
	StatePending    State = "pending"    // there is no folder to write it to
)

// File is the file of one setlist here.
type File struct {
	Name  string `json:"name"` // "" while it has none
	State State  `json:"state"`
}

// Report is what Apply found.
type Report struct {
	Dir    string
	Folder Folder
	Files  map[string]File // by setlist ID
}

// Manager writes the stored setlists to this computer's folder.
type Manager struct {
	store  *db.DB
	logger *slog.Logger
	// chosen is the folder set for this node, and standard the usual one.
	chosen, standard func() string
	mirror           func() bool // a read-only node follows its peers

	mu sync.Mutex // one change to the folder at a time
}

// NewManager returns a Manager of the folder that chosen names at each use, or
// standard while chosen is "". With both "" no files are kept.
func NewManager(store *db.DB, logger *slog.Logger, chosen, standard func() string, mirror func() bool) *Manager {
	if logger == nil {
		logger = slog.Default()
	}
	return &Manager{store: store, logger: logger, chosen: chosen, standard: standard, mirror: mirror}
}

// Dir is the folder in use.
func (m *Manager) Dir() string { return cmp.Or(m.chosen(), m.standard()) }

// DefaultDir is the folder used unless one is set.
func (m *Manager) DefaultDir() string { return m.standard() }

// Apply brings the files in step with the store.
func (m *Manager) Apply(ctx context.Context) (Report, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.apply(ctx)
}

// Refresh is Apply for callers with nothing to tell: a failure is only logged.
func (m *Manager) Refresh(ctx context.Context) {
	if _, err := m.Apply(ctx); err != nil && ctx.Err() == nil {
		m.logger.Warn("setlists not written", "err", err)
	}
}

func (m *Manager) apply(ctx context.Context) (Report, error) {
	report := Report{Dir: m.Dir(), Files: map[string]File{}}
	lists, err := m.store.ListSetlists(ctx, true)
	if err != nil {
		return report, err
	}
	rows, err := m.store.SetlistFiles(ctx)
	if err != nil {
		return report, err
	}
	var live []db.Setlist
	for _, s := range lists {
		if s.GameID == GameID && s.DeletedAt == "" {
			live = append(live, s)
		}
	}
	// A folder is only made once there is something to put in it.
	report.Folder = ready(report.Dir, len(live) > 0)
	if report.Folder != FolderOK || !isDir(report.Dir) {
		for _, s := range live {
			report.Files[s.ID] = File{State: StatePending}
		}
		return report, nil
	}

	claimed := map[string]string{} // lower-case file name to setlist ID
	// Deletions first, which frees their names.
	for _, s := range lists {
		row, ok := rows[s.ID]
		if !ok || s.DeletedAt == "" {
			continue
		}
		if row.Dir == report.Dir {
			if err := retire(join(report.Dir, row.Name)); err != nil {
				m.logger.Warn("setlist file not removed", "file", row.Name, "err", err)
				claimed[strings.ToLower(row.Name)] = s.ID
				continue // tried again next time
			}
		}
		if err := m.store.ForgetSetlistFile(ctx, s.ID); err != nil {
			return report, err
		}
	}
	for _, s := range live {
		if row, ok := rows[s.ID]; ok && row.Dir == report.Dir {
			claimed[strings.ToLower(row.Name)] = s.ID
		}
	}
	// Those with a file keep it before the others look for a name.
	slices.SortStableFunc(live, func(a, b db.Setlist) int {
		has := func(s db.Setlist) int {
			if rows[s.ID].Dir == report.Dir {
				return 0
			}
			return 1
		}
		return has(a) - has(b)
	})
	for _, s := range live {
		row := rows[s.ID]
		if row.Dir != report.Dir {
			row = db.SetlistFile{} // noted for another folder
		}
		report.Files[s.ID] = m.applyOne(ctx, report.Dir, s, row, claimed)
	}
	return report, nil
}
