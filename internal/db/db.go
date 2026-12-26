package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

const migrationsDir = "migrations"

// DB wraps a SQLite database connection.
type DB struct {
	db *sql.DB
}

// Song represents a scanned song entry in the songs table.
type Song struct {
	ID        int64
	GameID    string
	Title     string
	Artist    string
	Album     string
	Genre     string
	Year      string
	Charter   string
	FileType  string
	FilePath  string
	FileHash  string
	FileSize  int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Open opens a file-backed SQLite database, enables WAL mode, and applies migrations.
func Open(dbPath string) (*DB, error) {
	return openSQLite(dbPath, true)
}

// Memory opens an in-memory SQLite database and applies migrations for testing.
func Memory() (*DB, error) {
	return openSQLite(":memory:", false)
}

func openSQLite(dsn string, enableWAL bool) (*DB, error) {
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// Single connection keeps per-connection PRAGMAs consistent and prevents :memory: isolation issues.
	sqlDB.SetMaxOpenConns(1)

	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if _, err := sqlDB.Exec(`PRAGMA busy_timeout = 5000;`); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("set busy_timeout: %w", err)
	}
	if enableWAL {
		if _, err := sqlDB.Exec(`PRAGMA journal_mode = WAL;`); err != nil {
			sqlDB.Close()
			return nil, fmt.Errorf("enable WAL mode: %w", err)
		}
	}
	if err := applyMigrations(sqlDB); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("apply migrations: %w", err)
	}
	return &DB{db: sqlDB}, nil
}

// Close closes the underlying database connection.
func (d *DB) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

func applyMigrations(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return fmt.Errorf("bootstrap schema_migrations: %w", err)
	}

	entries, err := fs.ReadDir(migrationsFS, migrationsDir)
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		var count int
		if err := sqlDB.QueryRow(`SELECT COUNT(1) FROM schema_migrations WHERE version = ?`, name).Scan(&count); err != nil {
			return fmt.Errorf("check migration %q: %w", name, err)
		}
		if count > 0 {
			continue
		}

		raw, err := migrationsFS.ReadFile(path.Join(migrationsDir, name))
		if err != nil {
			return fmt.Errorf("read migration %q: %w", name, err)
		}
		sqlStr := strings.TrimSpace(string(raw))
		if sqlStr == "" {
			continue
		}

		tx, err := sqlDB.Begin()
		if err != nil {
			return fmt.Errorf("begin migration %q: %w", name, err)
		}
		if _, err := tx.Exec(sqlStr); err != nil {
			tx.Rollback()
			return fmt.Errorf("execute migration %q: %w", name, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations (version) VALUES (?)`, name); err != nil {
			tx.Rollback()
			return fmt.Errorf("record migration %q: %w", name, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %q: %w", name, err)
		}
	}
	return nil
}

// UpsertSong inserts a new song or updates metadata, hash, and size on (game_id, file_path) conflict.
func (d *DB) UpsertSong(ctx context.Context, s Song) error {
	const query = `
		INSERT INTO songs (
			game_id, title, artist, album, genre, year, charter,
			file_type, file_path, file_hash, file_size
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(game_id, file_path) DO UPDATE SET
			title = excluded.title,
			artist = excluded.artist,
			album = excluded.album,
			genre = excluded.genre,
			year = excluded.year,
			charter = excluded.charter,
			file_type = excluded.file_type,
			file_hash = excluded.file_hash,
			file_size = excluded.file_size,
			updated_at = CURRENT_TIMESTAMP`

	_, err := d.db.ExecContext(ctx, query,
		s.GameID, s.Title, s.Artist, s.Album, s.Genre, s.Year, s.Charter,
		s.FileType, s.FilePath, s.FileHash, s.FileSize,
	)
	if err != nil {
		return fmt.Errorf("upsert song %q: %w", s.FilePath, err)
	}
	return nil
}

// ListSongsByGame returns all songs registered for a given game_id.
func (d *DB) ListSongsByGame(ctx context.Context, gameID string) ([]Song, error) {
	rows, err := d.db.QueryContext(ctx, `
		SELECT id, game_id, title, artist, album, genre, year, charter,
		       file_type, file_path, file_hash, file_size, created_at, updated_at
		FROM songs
		WHERE game_id = ?
		ORDER BY title, artist, file_path`, gameID)
	if err != nil {
		return nil, fmt.Errorf("list songs for %q: %w", gameID, err)
	}
	defer rows.Close()

	songs := []Song{}
	for rows.Next() {
		var s Song
		err := rows.Scan(
			&s.ID, &s.GameID, &s.Title, &s.Artist, &s.Album, &s.Genre, &s.Year, &s.Charter,
			&s.FileType, &s.FilePath, &s.FileHash, &s.FileSize, &s.CreatedAt, &s.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan song: %w", err)
		}
		songs = append(songs, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate songs: %w", err)
	}
	return songs, nil
}

// PruneSongs deletes songs for gameID whose file_path is not present in keepPaths.
func (d *DB) PruneSongs(ctx context.Context, gameID string, keepPaths []string) (int64, error) {
	keep := make(map[string]struct{}, len(keepPaths))
	for _, p := range keepPaths {
		keep[p] = struct{}{}
	}

	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin prune tx: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `SELECT id, file_path FROM songs WHERE game_id = ?`, gameID)
	if err != nil {
		return 0, fmt.Errorf("query songs to prune: %w", err)
	}

	var staleIDs []int64
	for rows.Next() {
		var id int64
		var fp string
		if err := rows.Scan(&id, &fp); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan prune candidate: %w", err)
		}
		if _, ok := keep[fp]; !ok {
			staleIDs = append(staleIDs, id)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, fmt.Errorf("iterate prune candidates: %w", err)
	}
	rows.Close()

	var deleted int64
	for _, id := range staleIDs {
		res, err := tx.ExecContext(ctx, `DELETE FROM songs WHERE id = ?`, id)
		if err != nil {
			return 0, fmt.Errorf("delete stale song %d: %w", id, err)
		}
		n, _ := res.RowsAffected()
		deleted += n
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit prune tx: %w", err)
	}
	return deleted, nil
}
