package db

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"time"

	"serverus/internal/mesh"
	"serverus/internal/scores"
)

// playedAtFormat is how CURRENT_TIMESTAMP writes play_history.played_at.
const playedAtFormat = "2006-01-02 15:04:05"

// Every play of the last playsAlwaysKept stays, however many there are. Of the
// older ones, the newest keptPlays of each device stay.
const (
	playsAlwaysKept = 24 * time.Hour
	keptPlays       = 500
)

// Play is a row of the play_history table.
type Play struct {
	ID      int64
	SyncID  string
	GameID  string
	SongID  int64 // 0 (stored as NULL) if not in the library or since deleted
	Title   string
	Artist  string
	Charter string
	// DeviceID is the ID of the node it was played on; "" if not known.
	DeviceID   string
	DeviceName string
	PlayedAt   time.Time
	Score      string // JSON of the run; "" if not known
	NewBest    bool
	SourceGame string // scores.CloneHero, also if "", or scores.YARG
}

// RecordPlay stores a play, now unless p says when. ID and SyncID are set by the
// database.
func (d *DB) RecordPlay(ctx context.Context, p Play) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("record play of %q: %w", p.Title, err)
	}
	defer tx.Rollback()
	if err = insertPlay(ctx, tx, mesh.NewUUID(), p); err == nil {
		err = prunePlays(ctx, tx)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		return fmt.Errorf("record play of %q: %w", p.Title, err)
	}
	return nil
}

func insertPlay(ctx context.Context, tx *sql.Tx, syncID string, p Play) error {
	if p.PlayedAt.IsZero() {
		p.PlayedAt = time.Now()
	}
	_, err := tx.ExecContext(ctx, insertPlayQuery, playValues(syncID, p)...)
	return err
}

const insertPlayQuery = `
	INSERT INTO play_history (game_id, song_id, title, artist, charter, device_id, device_name,
		score, new_best, played_at, sync_id, updated_at, source_game)
	VALUES (?, NULLIF(?, 0), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

// playValues are the arguments of insertPlayQuery.
func playValues(syncID string, p Play) []any {
	return []any{p.GameID, p.SongID, p.Title, p.Artist, p.Charter, p.DeviceID, p.DeviceName,
		p.Score, p.NewBest, p.PlayedAt.UTC().Format(playedAtFormat), syncID, syncNow(),
		cmp.Or(p.SourceGame, scores.CloneHero)}
}

// prunePlays applies the retention rule. Rows from before device_id count with
// the device of their name, if only one has it.
func prunePlays(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
		WITH known AS (
			SELECT device_name, MIN(device_id) AS id FROM play_history WHERE device_id <> ''
			GROUP BY device_name HAVING COUNT(DISTINCT device_id) = 1
		), old AS (
			SELECT p.id, ROW_NUMBER() OVER (
				PARTITION BY p.game_id, COALESCE(NULLIF(p.device_id, ''), k.id, 'name:' || p.device_name)
				ORDER BY datetime(p.played_at) DESC, p.id DESC) AS n
			FROM play_history p LEFT JOIN known k ON k.device_name = p.device_name
			WHERE datetime(p.played_at) < datetime(?)
		)
		DELETE FROM play_history WHERE id IN (SELECT id FROM old WHERE n > ?)`,
		time.Now().Add(-playsAlwaysKept).UTC().Format(playedAtFormat), keptPlays)
	if err != nil {
		return fmt.Errorf("prune plays: %w", err)
	}
	return nil
}

const playColumns = `id, sync_id, game_id, COALESCE(song_id, 0), title, artist, charter,
	device_id, device_name, played_at, score, new_best, source_game`

// ListPlaysByGame returns up to limit plays, newest first; all of them if limit
// is 0. An empty deviceFilter matches every device.
func (d *DB) ListPlaysByGame(ctx context.Context, gameID, deviceFilter string, limit int) ([]Play, error) {
	if limit <= 0 {
		limit = -1
	}
	// id breaks ties: played_at only has one-second resolution.
	rows, err := d.db.QueryContext(ctx, `
		SELECT `+playColumns+` FROM play_history
		WHERE game_id = ? AND (? = '' OR device_name = ?)
		ORDER BY played_at DESC, id DESC LIMIT ?`, gameID, deviceFilter, deviceFilter, limit)
	if err != nil {
		return nil, fmt.Errorf("list plays for %q: %w", gameID, err)
	}
	return scanPlays(rows)
}

func scanPlays(rows *sql.Rows) ([]Play, error) {
	defer rows.Close()
	plays := []Play{}
	for rows.Next() {
		var p Play
		err := rows.Scan(&p.ID, &p.SyncID, &p.GameID, &p.SongID, &p.Title, &p.Artist, &p.Charter,
			&p.DeviceID, &p.DeviceName, &p.PlayedAt, &p.Score, &p.NewBest, &p.SourceGame)
		if err != nil {
			return nil, fmt.Errorf("scan play: %w", err)
		}
		plays = append(plays, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate plays: %w", err)
	}
	return plays, nil
}
