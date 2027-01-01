package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"serverus/internal/mesh"
)

// ErrNoSetlist: there is no such setlist, or it has been deleted.
var ErrNoSetlist = errors.New("setlist not found")

// SetlistItem is one song of a setlist, in its place. It has an MD5, a SHA-1 or
// both: one imported from a game may be a song no node has matched yet.
type SetlistItem struct {
	MD5   string `json:"song_md5"`            // Clone Hero's: lower-case hex of the chart file
	SHA1  string `json:"song_sha1,omitempty"` // YARG's: upper-case hex
	Speed int    `json:"speed_pct"`
	// Title and Artist stand in while the song is not installed on a node.
	Title  string `json:"title,omitempty"`
	Artist string `json:"artist,omitempty"`
}

// Setlist is also how one travels between peers.
type Setlist struct {
	ID        string        `json:"id"`
	GameID    string        `json:"game_id"`
	Name      string        `json:"name"`
	UpdatedAt string        `json:"updated_at"` // syncTimeFormat
	UpdatedBy string        `json:"updated_by"`
	DeletedAt string        `json:"deleted_at,omitempty"`
	Items     []SetlistItem `json:"items"`
}

// Revision changes with every change to the setlist.
func (s Setlist) Revision() string { return s.UpdatedAt + "|" + s.UpdatedBy }

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// ListSetlists returns the setlists by name, with deleted ones if asked.
func (d *DB) ListSetlists(ctx context.Context, deleted bool) ([]Setlist, error) {
	where := `WHERE deleted_at = ''`
	if deleted {
		where = ""
	}
	return readSetlists(ctx, d.db, where)
}

// GetSetlist returns a setlist that has not been deleted, or ErrNoSetlist.
func (d *DB) GetSetlist(ctx context.Context, id string) (Setlist, error) {
	return oneSetlist(ctx, d.db, id)
}

func oneSetlist(ctx context.Context, q queryer, id string) (Setlist, error) {
	list, err := readSetlists(ctx, q, `WHERE id = ? AND deleted_at = ''`, id)
	if err != nil {
		return Setlist{}, err
	}
	if len(list) == 0 {
		return Setlist{}, ErrNoSetlist
	}
	return list[0], nil
}

func readSetlists(ctx context.Context, q queryer, where string, args ...any) ([]Setlist, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, game_id, name, updated_at, updated_by, deleted_at
		FROM setlists `+where+` ORDER BY name COLLATE NOCASE, id`, args...)
	if err != nil {
		return nil, fmt.Errorf("list setlists: %w", err)
	}
	list := []Setlist{}
	at := map[string]int{}
	// The one connection is free for the items only once these rows are closed.
	for rows.Next() {
		s := Setlist{Items: []SetlistItem{}}
		if err := rows.Scan(&s.ID, &s.GameID, &s.Name, &s.UpdatedAt, &s.UpdatedBy, &s.DeletedAt); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan setlist: %w", err)
		}
		at[s.ID] = len(list)
		list = append(list, s)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, fmt.Errorf("list setlists: %w", err)
	}
	items, err := q.QueryContext(ctx, `SELECT setlist_id, song_md5, COALESCE(song_sha1, ''),
		speed_pct, title, artist FROM setlist_items
		WHERE setlist_id IN (SELECT id FROM setlists `+where+`) ORDER BY setlist_id, position`, args...)
	if err != nil {
		return nil, fmt.Errorf("list setlist songs: %w", err)
	}
	defer items.Close()
	for items.Next() {
		var id string
		var item SetlistItem
		if err := items.Scan(&id, &item.MD5, &item.SHA1, &item.Speed, &item.Title, &item.Artist); err != nil {
			return nil, fmt.Errorf("scan setlist song: %w", err)
		}
		if i, ok := at[id]; ok {
			list[i].Items = append(list[i].Items, item)
		}
	}
	return list, items.Err()
}

func writeSetlist(ctx context.Context, tx *sql.Tx, s Setlist) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO setlists
		(id, game_id, name, updated_at, updated_by, deleted_at) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET game_id = excluded.game_id, name = excluded.name,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by,
			deleted_at = excluded.deleted_at`,
		s.ID, s.GameID, s.Name, s.UpdatedAt, s.UpdatedBy, s.DeletedAt); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM setlist_items WHERE setlist_id = ?`, s.ID); err != nil {
		return err
	}
	for i, item := range s.Items {
		if _, err := tx.ExecContext(ctx, `INSERT INTO setlist_items
			(setlist_id, position, song_md5, song_sha1, speed_pct, title, artist)
			VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, ?)`,
			s.ID, i, item.MD5, item.SHA1, item.Speed, item.Title, item.Artist); err != nil {
			return err
		}
	}
	return nil
}

// CreateSetlist adds a setlist as changed by the node nodeID.
func (d *DB) CreateSetlist(ctx context.Context, gameID, name, nodeID string, items []SetlistItem) (Setlist, error) {
	return d.CreateSetlistAs(ctx, "", gameID, name, nodeID, items)
}

// CreateSetlistAs is CreateSetlist with the ID an imported playlist has. A new
// one is made instead if id is "" or taken, also by a deleted setlist.
func (d *DB) CreateSetlistAs(ctx context.Context, id, gameID, name, nodeID string, items []SetlistItem) (Setlist, error) {
	s := Setlist{ID: id, GameID: gameID, Name: name, UpdatedAt: syncNow(), UpdatedBy: nodeID,
		Items: append([]SetlistItem{}, items...)}
	err := d.inTx(ctx, "create setlist", func(tx *sql.Tx) error {
		if s.ID != "" {
			var n int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(1) FROM setlists WHERE id = ?`, s.ID).Scan(&n); err != nil {
				return err
			}
			if n > 0 {
				s.ID = ""
			}
		}
		if s.ID == "" {
			s.ID = mesh.NewUUID()
		}
		return writeSetlist(ctx, tx, s)
	})
	if err != nil {
		return Setlist{}, err
	}
	return s, nil
}

// ChangeSetlist applies change to a setlist and stamps it. An error from change
// is returned wrapped, and nothing is saved.
func (d *DB) ChangeSetlist(ctx context.Context, id, nodeID string, change func(*Setlist) error) (Setlist, error) {
	var s Setlist
	err := d.inTx(ctx, "change setlist", func(tx *sql.Tx) (err error) {
		if s, err = oneSetlist(ctx, tx, id); err != nil {
			return err
		}
		if err := change(&s); err != nil {
			return err
		}
		s.UpdatedAt, s.UpdatedBy = laterThan(s.UpdatedAt), nodeID
		if s.DeletedAt != "" {
			s.DeletedAt = s.UpdatedAt
		}
		return writeSetlist(ctx, tx, s)
	})
	return s, err
}

// DeleteSetlist leaves a tombstone, which peers take over.
func (d *DB) DeleteSetlist(ctx context.Context, id, nodeID string) error {
	_, err := d.ChangeSetlist(ctx, id, nodeID, func(s *Setlist) error {
		s.DeletedAt, s.Items = "deleted", nil // stamped by ChangeSetlist
		return nil
	})
	return err
}

// laterThan is now, or just after prev where a clock that is behind would have a
// new change lose to the one it was made on.
func laterThan(prev string) string {
	now, last := time.Now(), parseSyncTime(prev)
	if !now.After(last) {
		now = last.Add(time.Nanosecond)
	}
	return formatSyncTime(now)
}
