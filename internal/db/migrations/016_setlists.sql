-- Setlists, which sync between peers as a whole: the newest updated_at wins. A
-- deleted one stays as a tombstone, without its items.
CREATE TABLE setlists (
    id TEXT PRIMARY KEY, -- UUID, the same on every node
    game_id TEXT NOT NULL,
    name TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    updated_by TEXT NOT NULL DEFAULT '', -- node ID; settles equal times
    deleted_at TEXT NOT NULL DEFAULT ''
);
CREATE TABLE setlist_items (
    setlist_id TEXT NOT NULL REFERENCES setlists(id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    song_md5 TEXT NOT NULL, -- of the chart, as Clone Hero names it; lower-case
    song_sha1 TEXT, -- reserved for YARG
    speed_pct INTEGER NOT NULL DEFAULT 100,
    title TEXT NOT NULL DEFAULT '', -- shown while the song is not installed here
    artist TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (setlist_id, position)
);
-- The .setlist file each setlist has on this computer. Never synced.
CREATE TABLE setlist_files (
    setlist_id TEXT PRIMARY KEY,
    dir TEXT NOT NULL,
    file_name TEXT NOT NULL,
    digest TEXT NOT NULL, -- SHA-256 of the file as last written or imported
    revision TEXT NOT NULL -- of the setlist then
);
