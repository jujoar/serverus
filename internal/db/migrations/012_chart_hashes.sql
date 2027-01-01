-- The MD5 of each song's notes files, by which Clone Hero's scoredata.bin names a
-- chart. Filled when scores are asked for; file_size and mod_time, the song's
-- fingerprint, tell when a row is stale.
CREATE TABLE chart_hashes (
    song_id INTEGER PRIMARY KEY REFERENCES songs(id) ON DELETE CASCADE,
    file_size INTEGER NOT NULL,
    mod_time INTEGER NOT NULL,
    md5s TEXT NOT NULL -- comma-separated; empty if the song has no notes file
);
