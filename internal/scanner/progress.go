package scanner

import "sync"

// Scan phases reported by Progress.
const (
	PhaseIdle        = "idle"
	PhaseDiscovering = "discovering"
	PhaseScanning    = "scanning"
	PhaseSyncing     = "syncing"
)

// Status is the live state of a game's scan. After a scan it keeps the last counts.
type Status struct {
	GameID    string `json:"game_id"`
	Running   bool   `json:"running"`
	Phase     string `json:"phase"`
	Processed int    `json:"processed"`
	Total     int    `json:"total"`
	Percent   int    `json:"percent"` // 0-100
}

var (
	progressMu sync.Mutex
	statuses   = map[string]Status{}
)

// Progress returns the latest scan status of gameID.
func Progress(gameID string) Status {
	progressMu.Lock()
	defer progressMu.Unlock()
	if s, ok := statuses[gameID]; ok {
		return s
	}
	return Status{GameID: gameID, Phase: PhaseIdle}
}

func update(gameID string, change func(*Status)) {
	progressMu.Lock()
	defer progressMu.Unlock()
	s := statuses[gameID]
	s.GameID = gameID
	change(&s)
	statuses[gameID] = s
}

func startProgress(gameID string) {
	update(gameID, func(s *Status) { *s = Status{GameID: gameID, Running: true, Phase: PhaseDiscovering} })
}

func setTotal(gameID string, total int) {
	update(gameID, func(s *Status) { s.Phase, s.Total = PhaseScanning, total })
}

func songDone(gameID string) {
	update(gameID, func(s *Status) {
		s.Processed++
		s.Percent = s.Processed * 100 / s.Total
	})
}

func setPhase(gameID, phase string) {
	update(gameID, func(s *Status) { s.Phase = phase })
}

// endProgress marks the scan stopped; only a successful one reads as 100%.
func endProgress(gameID string, ok bool) {
	update(gameID, func(s *Status) {
		s.Running, s.Phase = false, PhaseIdle
		if ok {
			s.Percent = 100
		}
	})
}
