package scanner

import "sync"

// Indexing phases reported by Progress; empty when no scan runs.
const (
	PhaseMetadata = "metadata"
	PhaseHashing  = "hashing"
)

// Indexing is the live state of a scan. After a scan it keeps the last counts.
type Indexing struct {
	Active bool   `json:"active"`
	Phase  string `json:"phase"`
	Hashed int    `json:"hashed"` // songs ready to sync
	Total  int    `json:"total"`
}

// Status is the indexing state of a game.
type Status struct {
	GameID   string   `json:"game_id"`
	Indexing Indexing `json:"indexing"`
}

var (
	progressMu sync.Mutex
	statuses   = map[string]Indexing{}
)

// Progress returns the latest scan status of gameID.
func Progress(gameID string) Status {
	progressMu.Lock()
	defer progressMu.Unlock()
	return Status{GameID: gameID, Indexing: statuses[gameID]}
}

func update(gameID string, change func(*Indexing)) {
	progressMu.Lock()
	defer progressMu.Unlock()
	s := statuses[gameID]
	change(&s)
	statuses[gameID] = s
}

func startProgress(gameID string) {
	update(gameID, func(s *Indexing) { *s = Indexing{Active: true, Phase: PhaseMetadata} })
}

func setPhase(gameID, phase string, hashed, total int) {
	update(gameID, func(s *Indexing) { s.Phase, s.Hashed, s.Total = phase, hashed, total })
}

func songDone(gameID string) {
	update(gameID, func(s *Indexing) { s.Hashed++ })
}

func endProgress(gameID string) {
	update(gameID, func(s *Indexing) { s.Active, s.Phase = false, "" })
}
