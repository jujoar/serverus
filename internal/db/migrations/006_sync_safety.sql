-- modified_at is when a song's content last changed, unlike updated_at, which
-- every rescan bumps. Deletions are compared against it.
ALTER TABLE songs ADD COLUMN modified_at TEXT NOT NULL DEFAULT '';
UPDATE songs SET modified_at = strftime('%Y-%m-%dT%H:%M:%f', updated_at) || '000000Z';

CREATE TABLE pending_bulk_deletes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source TEXT NOT NULL CHECK (source IN ('local', 'peer')),
    peer_node_id TEXT NOT NULL DEFAULT '',
    song_keys_json TEXT NOT NULL,
    song_count INTEGER NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'cancelled')),
    created_at TEXT NOT NULL
);
