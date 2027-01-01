package db

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"unicode/utf8"
)

// Limits on a setlist a peer sends.
const (
	maxSetlistItems = 10000
	maxSetlistText  = 1000 // bytes of a name, title or artist
)

// mergeSetlists takes over each peer setlist that is newer than this node's, as
// a whole. One that is not well formed is left out.
func mergeSetlists(ctx context.Context, tx *sql.Tx, list []Setlist) error {
	for _, s := range list {
		s, ok := cleanSetlist(s)
		if !ok {
			continue
		}
		var at, by string
		err := tx.QueryRowContext(ctx, `SELECT updated_at, updated_by FROM setlists WHERE id = ?`, s.ID).Scan(&at, &by)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		// Times compare as text. The node ID settles a tie alike on every node.
		if err == nil && (s.UpdatedAt < at || (s.UpdatedAt == at && s.UpdatedBy <= by)) {
			continue
		}
		if err := writeSetlist(ctx, tx, s); err != nil {
			return err
		}
	}
	return nil
}

func cleanSetlist(s Setlist) (Setlist, bool) {
	text := func(v string) bool { return len(v) <= maxSetlistText && utf8.ValidString(v) }
	updated := parseSyncTime(s.UpdatedAt)
	if s.ID == "" || len(s.ID) > 64 || s.GameID == "" || len(s.GameID) > 64 || len(s.UpdatedBy) > 64 ||
		updated.IsZero() || strings.TrimSpace(s.Name) == "" || !text(s.Name) || len(s.Items) > maxSetlistItems {
		return s, false
	}
	s.UpdatedAt = formatSyncTime(updated)
	if s.DeletedAt != "" {
		s.DeletedAt, s.Items = formatSyncTime(parseSyncTime(s.DeletedAt)), nil
		return s, s.DeletedAt != ""
	}
	items := make([]SetlistItem, len(s.Items))
	for i, item := range s.Items {
		item.MD5 = strings.ToLower(item.MD5)
		if _, err := hex.DecodeString(item.MD5); err != nil || len(item.MD5) != 32 ||
			len(item.SHA1) > 40 || !text(item.Title) || !text(item.Artist) {
			return s, false
		}
		// The range Clone Hero has.
		item.Speed = min(max(item.Speed, 5), 5000)
		items[i] = item
	}
	s.Items = items
	return s, true
}

// SetlistFile is the file of a setlist on this computer.
type SetlistFile struct {
	SetlistID string
	Dir       string
	Name      string // the file name inside Dir
	Digest    string // of the file as last written or imported
	Revision  string // of the setlist then
}

// SetlistFiles returns the files by setlist ID.
func (d *DB) SetlistFiles(ctx context.Context) (map[string]SetlistFile, error) {
	files, err := collect(ctx, d, `SELECT setlist_id, dir, file_name, digest, revision FROM setlist_files`,
		func(f *SetlistFile) []any {
			return []any{&f.SetlistID, &f.Dir, &f.Name, &f.Digest, &f.Revision}
		})
	out := make(map[string]SetlistFile, len(files))
	for _, f := range files {
		out[f.SetlistID] = f
	}
	return out, err
}

// SetSetlistFile notes which file a setlist has.
func (d *DB) SetSetlistFile(ctx context.Context, f SetlistFile) error {
	_, err := d.db.ExecContext(ctx, `INSERT OR REPLACE INTO setlist_files
		(setlist_id, dir, file_name, digest, revision) VALUES (?, ?, ?, ?, ?)`,
		f.SetlistID, f.Dir, f.Name, f.Digest, f.Revision)
	return err
}

// ForgetSetlistFile drops what was noted of a setlist's file.
func (d *DB) ForgetSetlistFile(ctx context.Context, setlistID string) error {
	_, err := d.db.ExecContext(ctx, `DELETE FROM setlist_files WHERE setlist_id = ?`, setlistID)
	return err
}
