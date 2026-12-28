package db

import (
	"context"
	"fmt"
	"time"

	"serverus/internal/mesh"
)

const defaultPlayLimit = 50

// Play is a row of the play_history table.
type Play struct {
	ID         int64
	GameID     string
	SongID     int64 // 0 (stored as NULL) if not in the library or since deleted
	Title      string
	Artist     string
	Charter    string
	DeviceName string
	PlayedAt   time.Time
}

// RecordPlay stores a play. ID and PlayedAt of p are set by the database.
func (d *DB) RecordPlay(ctx context.Context, p Play) error {
	_, err := d.db.ExecContext(ctx, `
		INSERT INTO play_history (game_id, song_id, title, artist, charter, device_name, sync_id, updated_at)
		VALUES (?, NULLIF(?, 0), ?, ?, ?, ?, ?, ?)`,
		p.GameID, p.SongID, p.Title, p.Artist, p.Charter, p.DeviceName, mesh.NewUUID(), syncNow())
	if err != nil {
		return fmt.Errorf("record play of %q: %w", p.Title, err)
	}
	return nil
}

// ListPlaysByGame returns up to limit plays, newest first. An empty
// deviceFilter matches every device.
func (d *DB) ListPlaysByGame(ctx context.Context, gameID, deviceFilter string, limit int) ([]Play, error) {
	if limit <= 0 {
		limit = defaultPlayLimit
	}
	// id breaks ties: CURRENT_TIMESTAMP only has one-second resolution.
	rows, err := d.db.QueryContext(ctx, `
		SELECT id, game_id, COALESCE(song_id, 0), title, artist, charter, device_name, played_at
		FROM play_history
		WHERE game_id = ? AND (? = '' OR device_name = ?)
		ORDER BY played_at DESC, id DESC LIMIT ?`, gameID, deviceFilter, deviceFilter, limit)
	if err != nil {
		return nil, fmt.Errorf("list plays for %q: %w", gameID, err)
	}
	defer rows.Close()

	plays := []Play{}
	for rows.Next() {
		var p Play
		err := rows.Scan(&p.ID, &p.GameID, &p.SongID, &p.Title, &p.Artist, &p.Charter,
			&p.DeviceName, &p.PlayedAt)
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
