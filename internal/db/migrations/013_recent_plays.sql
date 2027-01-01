-- Clone Hero's scoredata.bin keeps no dates. What was last seen of it is kept
-- here, so that a later read shows what has been played since.
CREATE TABLE score_source (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    path TEXT NOT NULL -- the file the snapshot is of
);

CREATE TABLE score_snapshot (
    chart_md5 TEXT PRIMARY KEY,
    plays INTEGER NOT NULL,
    scores TEXT NOT NULL -- JSON: the best of each instrument and difficulty
);

-- A log, one row for each play seen, of which only the newest are kept.
CREATE TABLE recent_plays (
    id INTEGER PRIMARY KEY,
    chart_md5 TEXT NOT NULL,
    played_at INTEGER NOT NULL, -- Unix milliseconds
    plays INTEGER NOT NULL,
    score TEXT NOT NULL -- JSON of the run that was new or better; empty if none was
);
