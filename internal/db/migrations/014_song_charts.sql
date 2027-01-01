-- song_length in milliseconds and the chart ratings (JSON) of song.ini or the
-- .sng metadata, read by every scan.
ALTER TABLE songs ADD COLUMN duration_ms INTEGER NOT NULL DEFAULT 0;
ALTER TABLE songs ADD COLUMN chart_tags TEXT NOT NULL DEFAULT '';

-- The difficulties each song has charted and whether the downcharter can add
-- more. Filled when songs are listed; file_size and mod_time, the song's
-- fingerprint, and version, of the inspection, tell when a row is stale.
CREATE TABLE chart_surveys (
    song_id INTEGER PRIMARY KEY REFERENCES songs(id) ON DELETE CASCADE,
    file_size INTEGER NOT NULL,
    mod_time INTEGER NOT NULL,
    version INTEGER NOT NULL,
    parts TEXT NOT NULL, -- JSON: difficulties by instrument
    needs_downchart INTEGER NOT NULL
);
