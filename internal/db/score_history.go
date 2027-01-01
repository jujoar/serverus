package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ScoreChart is what was last seen of one chart in Clone Hero's score file.
type ScoreChart struct {
	MD5    string
	Plays  int
	Scores string // JSON
}

// RecentPlay is one time a chart was seen to have been played.
type RecentPlay struct {
	ID       int64
	MD5      string
	PlayedAt int64 // Unix milliseconds
	Plays    int
	Score    string // JSON; empty if no run was new or better
}

// ScoreSnapshot returns the file last compared and what it held; path is "" if
// none ever was.
func (d *DB) ScoreSnapshot(ctx context.Context) (path string, charts map[string]ScoreChart, err error) {
	err = d.db.QueryRowContext(ctx, `SELECT path FROM score_source WHERE id = 1`).Scan(&path)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, fmt.Errorf("score snapshot: %w", err)
	}
	rows, err := d.db.QueryContext(ctx, `SELECT chart_md5, plays, scores FROM score_snapshot`)
	if err != nil {
		return "", nil, fmt.Errorf("score snapshot: %w", err)
	}
	defer rows.Close()
	charts = map[string]ScoreChart{}
	for rows.Next() {
		var c ScoreChart
		if err := rows.Scan(&c.MD5, &c.Plays, &c.Scores); err != nil {
			return "", nil, fmt.Errorf("score snapshot: %w", err)
		}
		charts[c.MD5] = c
	}
	return path, charts, rows.Err()
}

// SaveScoreSnapshot stores the charts that changed and what was played, in one
// step. fresh starts the snapshot over, as for another file.
func (d *DB) SaveScoreSnapshot(ctx context.Context, path string, fresh bool, charts []ScoreChart, played []RecentPlay) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("save score snapshot: %w", err)
	}
	defer tx.Rollback()
	exec := func(query string, args ...any) {
		if err == nil {
			_, err = tx.ExecContext(ctx, query, args...)
		}
	}
	if fresh {
		exec(`DELETE FROM score_snapshot`)
	}
	exec(`INSERT INTO score_source (id, path) VALUES (1, ?)
		ON CONFLICT(id) DO UPDATE SET path = excluded.path`, path)
	for _, c := range charts {
		exec(`INSERT INTO score_snapshot (chart_md5, plays, scores) VALUES (?, ?, ?)
			ON CONFLICT(chart_md5) DO UPDATE SET plays = excluded.plays, scores = excluded.scores`,
			c.MD5, c.Plays, c.Scores)
	}
	for _, p := range played {
		exec(`INSERT INTO recent_plays (chart_md5, played_at, plays, score) VALUES (?, ?, ?, ?)`,
			p.MD5, p.PlayedAt, p.Plays, p.Score)
	}
	if len(played) > 0 {
		// The retention rule of play_history; this log is of one device.
		exec(`DELETE FROM recent_plays WHERE id IN (SELECT id FROM recent_plays WHERE played_at < ?
			ORDER BY played_at DESC, id DESC LIMIT -1 OFFSET ?)`,
			time.Now().Add(-playsAlwaysKept).UnixMilli(), keptPlays)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		return fmt.Errorf("save score snapshot: %w", err)
	}
	return nil
}

// RecentPlays lists the plays seen since tracking began, newest first.
func (d *DB) RecentPlays(ctx context.Context) ([]RecentPlay, error) {
	return d.recentPlays(ctx, `ORDER BY played_at DESC, id DESC`)
}

func (d *DB) recentPlays(ctx context.Context, clause string) ([]RecentPlay, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT id, chart_md5, played_at, plays, score FROM recent_plays `+clause)
	if err != nil {
		return nil, fmt.Errorf("recent plays: %w", err)
	}
	defer rows.Close()
	var out []RecentPlay
	for rows.Next() {
		var p RecentPlay
		if err := rows.Scan(&p.ID, &p.MD5, &p.PlayedAt, &p.Plays, &p.Score); err != nil {
			return nil, fmt.Errorf("recent plays: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
