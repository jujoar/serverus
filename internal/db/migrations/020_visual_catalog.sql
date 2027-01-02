-- The community sheets an admin added to the visuals catalog, and the entries
-- read from them at the last refresh. Per node; never synced.
CREATE TABLE IF NOT EXISTS catalog_sheets (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    url TEXT NOT NULL DEFAULT '',   -- '' for an uploaded file
    layout TEXT NOT NULL DEFAULT '',
    added_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    refreshed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS catalog_items (
    id TEXT PRIMARY KEY,
    sheet_id TEXT NOT NULL REFERENCES catalog_sheets(id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    kind TEXT NOT NULL,
    data TEXT NOT NULL              -- JSON of the entry
);

CREATE INDEX IF NOT EXISTS idx_catalog_items_sheet ON catalog_items(sheet_id, position);
