-- YARG names a chart by its SHA-1, hashed in the same pass as the MD5. NULL: the
-- row is older than that and the song is hashed again when next asked for.
ALTER TABLE chart_hashes ADD COLUMN sha1 TEXT;

-- A setlist now has one file per game on this computer.
CREATE TABLE setlist_files_by_target (
    setlist_id TEXT NOT NULL,
    target TEXT NOT NULL, -- 'clone-hero' or 'yarg'
    dir TEXT NOT NULL,
    file_name TEXT NOT NULL,
    digest TEXT NOT NULL, -- SHA-256 of the file as last written or imported
    revision TEXT NOT NULL, -- of the setlist then
    PRIMARY KEY (setlist_id, target)
);
INSERT INTO setlist_files_by_target (setlist_id, target, dir, file_name, digest, revision)
    SELECT setlist_id, 'clone-hero', dir, file_name, digest, revision FROM setlist_files;
DROP TABLE setlist_files;
ALTER TABLE setlist_files_by_target RENAME TO setlist_files;

-- Charts this node has rewritten (Generate difficulties), so that an old hash
-- that turns up later, from a peer or an imported file, is brought up to date.
-- Keys are MD5s (32, lower-case) and SHA-1s (40, upper-case). Never synced.
CREATE TABLE chart_swaps (
    old TEXT PRIMARY KEY,
    new TEXT NOT NULL
);
