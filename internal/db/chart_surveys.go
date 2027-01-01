package db

import (
	"context"
	"encoding/json"
	"fmt"
)

// ChartSurvey is what was found charted in a song, and the fingerprint and
// inspection version it is of.
type ChartSurvey struct {
	FileSize, ModTime int64
	Version           int
	// Parts lists the difficulties of each instrument, hardest first.
	Parts          map[string][]string
	NeedsDownchart bool
}

// SetChartSurvey stores the survey of a song, unless it is gone meanwhile.
func (d *DB) SetChartSurvey(ctx context.Context, songID int64, c ChartSurvey) error {
	parts, err := json.Marshal(c.Parts)
	if err != nil {
		return fmt.Errorf("store chart survey of song %d: %w", songID, err)
	}
	_, err = d.db.ExecContext(ctx, `
		INSERT INTO chart_surveys (song_id, file_size, mod_time, version, parts, needs_downchart)
		SELECT id, ?, ?, ?, ?, ? FROM songs WHERE id = ?
		ON CONFLICT(song_id) DO UPDATE SET
			file_size = excluded.file_size, mod_time = excluded.mod_time, version = excluded.version,
			parts = excluded.parts, needs_downchart = excluded.needs_downchart`,
		c.FileSize, c.ModTime, c.Version, string(parts), c.NeedsDownchart, songID)
	if err != nil {
		return fmt.Errorf("store chart survey of song %d: %w", songID, err)
	}
	return nil
}

// AllChartSurveys returns every stored survey by song ID.
func (d *DB) AllChartSurveys(ctx context.Context) (map[int64]ChartSurvey, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT song_id, file_size, mod_time, version, parts, needs_downchart FROM chart_surveys`)
	if err != nil {
		return nil, fmt.Errorf("chart surveys: %w", err)
	}
	defer rows.Close()
	out := map[int64]ChartSurvey{}
	for rows.Next() {
		var id int64
		var c ChartSurvey
		var parts string
		if err := rows.Scan(&id, &c.FileSize, &c.ModTime, &c.Version, &parts, &c.NeedsDownchart); err != nil {
			return nil, fmt.Errorf("chart surveys: %w", err)
		}
		if json.Unmarshal([]byte(parts), &c.Parts) == nil { // else read again
			out[id] = c
		}
	}
	return out, rows.Err()
}
