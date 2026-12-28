-- song_requests and account_requests already have updated_at.
ALTER TABLE users ADD COLUMN sync_id TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN updated_at TEXT NOT NULL DEFAULT '';
ALTER TABLE song_requests ADD COLUMN sync_id TEXT NOT NULL DEFAULT '';
ALTER TABLE account_requests ADD COLUMN sync_id TEXT NOT NULL DEFAULT '';
ALTER TABLE play_history ADD COLUMN sync_id TEXT NOT NULL DEFAULT '';
ALTER TABLE play_history ADD COLUMN updated_at TEXT NOT NULL DEFAULT '';

-- Partial, so that rows awaiting the backfill do not collide.
CREATE UNIQUE INDEX idx_users_sync_id ON users(sync_id) WHERE sync_id <> '';
CREATE UNIQUE INDEX idx_song_requests_sync_id ON song_requests(sync_id) WHERE sync_id <> '';
CREATE UNIQUE INDEX idx_account_requests_sync_id ON account_requests(sync_id) WHERE sync_id <> '';
CREATE UNIQUE INDEX idx_play_history_sync_id ON play_history(sync_id) WHERE sync_id <> '';

CREATE TABLE tombstones (
    entity_type TEXT NOT NULL,
    entity_key TEXT NOT NULL,
    deleted_at TEXT NOT NULL,
    deleted_by_node TEXT NOT NULL,
    PRIMARY KEY (entity_type, entity_key)
);

CREATE TABLE peers (
    node_id TEXT PRIMARY KEY,
    name TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL,
    sync_mode TEXT NOT NULL DEFAULT 'read_write',
    last_seen_at TEXT NOT NULL DEFAULT '',
    last_sync_at TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'unknown'
);

CREATE TABLE notifications (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sync_id TEXT NOT NULL UNIQUE,
    target_role TEXT NOT NULL DEFAULT '',
    target_user_sync_id TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL DEFAULT '',
    link_tab TEXT NOT NULL DEFAULT '',
    read_at TEXT,
    created_at TEXT NOT NULL
);
