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

// GameID is the game whose setlists are kept.
const GameID = "clone-hero"

// The games whose files the setlists are written as.
const (
	CloneHero = "clone-hero"
	YARG      = "yarg"
)

// Folder says whether setlist files can be kept in a folder of this computer.
type Folder string

const (
	FolderOK         Folder = "ok"
	FolderMissing    Folder = "missing" // as where the game has never run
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

// FolderReport is what Apply found in the folder of one game.
type FolderReport struct {
	Dir    string
	Folder Folder
	Files  map[string]File // by setlist ID
}

// Report is what Apply found: Clone Hero's folder, and YARG's.
type Report struct {
	FolderReport
	YARG FolderReport // Dir is "" where this computer has none
}

// Manager writes the stored setlists to this computer's folders.
type Manager struct {
	store  *db.DB
	logger *slog.Logger
	// chosen is Clone Hero's folder set for this node, and standard the usual one.
	chosen, standard func() string
	yarg             func() string // YARG's playlists folder
	mirror           func() bool   // a read-only node follows its peers

	mu     sync.Mutex // one change to the folders at a time
	lookup Lookup     // the library; nil until SetLibrary
	nodeID string
}

// NewManager returns a Manager of the folder that chosen names at each use, or
// standard while chosen is "". With both "" no files are kept.
func NewManager(store *db.DB, logger *slog.Logger, chosen, standard func() string, mirror func() bool) *Manager {
	if logger == nil {
		logger = slog.Default()
	}
	return &Manager{store: store, logger: logger, chosen: chosen, standard: standard, mirror: mirror,
		yarg: func() string { return "" }}
}

// SetYARG also keeps the setlists as playlists in the folder dir names at each
// use, none while that is "". It is to be called before the Manager is used.
func (m *Manager) SetYARG(dir func() string) { m.yarg = dir }

// Dir is Clone Hero's folder in use.
func (m *Manager) Dir() string { return cmp.Or(m.chosen(), m.standard()) }

// DefaultDir is Clone Hero's folder used unless one is set.
func (m *Manager) DefaultDir() string { return m.standard() }

// YARGDir is YARG's playlists folder in use, or "".
func (m *Manager) YARGDir() string { return m.yarg() }

// Apply brings the files in step with the store.
func (m *Manager) Apply(ctx context.Context) (Report, error) {
	m.heal(ctx)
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

func (m *Manager) apply(ctx context.Context) (report Report, err error) {
	lists, err := m.store.ListSetlists(ctx, true)
	if err != nil {
		return report, err
	}
	if report.FolderReport, err = m.applyFolder(ctx, cloneHeroFormat, m.Dir(), lists); err != nil {
		return report, err
	}
	report.YARG, err = m.applyFolder(ctx, yargFormat, m.YARGDir(), lists)
	return report, err
}

func (m *Manager) applyFolder(ctx context.Context, f format, dir string, lists []db.Setlist) (FolderReport, error) {
	report := FolderReport{Dir: dir, Files: map[string]File{}}
	rows, err := m.store.SetlistFiles(ctx, f.target)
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
	report.Folder = ready(dir, len(live) > 0)
	if report.Folder != FolderOK || !isDir(dir) {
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
		if row.Dir == dir {
			ours := func(data []byte) bool {
				return f.readable(data) && (f.is(data, s.ID) || digest(data) == row.Digest)
			}
			if err := retire(join(dir, row.Name), ours); err != nil {
				m.logger.Warn("setlist file not removed", "file", row.Name, "err", err)
				claimed[strings.ToLower(row.Name)] = s.ID
				continue // tried again next time
			}
		}
		if err := m.store.ForgetSetlistFile(ctx, s.ID, f.target); err != nil {
			return report, err
		}
	}
	for _, s := range live {
		if row, ok := rows[s.ID]; ok && row.Dir == dir {
			claimed[strings.ToLower(row.Name)] = s.ID
		}
	}
	// Those with a file keep it before the others look for a name.
	slices.SortStableFunc(live, func(a, b db.Setlist) int {
		has := func(s db.Setlist) int {
			if rows[s.ID].Dir == dir {
				return 0
			}
			return 1
		}
		return has(a) - has(b)
	})
	for _, s := range live {
		row := rows[s.ID]
		if row.Dir != dir {
			row = db.SetlistFile{} // noted for another folder
		}
		report.Files[s.ID] = m.applyOne(ctx, f, dir, s, row, claimed)
	}
	return report, nil
}
