-- The SHA-256 of custom visuals and song videos of this computer, so that an
-- unchanged file is read only once. A row outlives its file: what was here and
-- was deleted is not copied from a peer again. Not synchronized.
CREATE TABLE media_hashes (
    path TEXT NOT NULL COLLATE NOCASE,
    sha256 TEXT NOT NULL,
    size INTEGER NOT NULL,
    mtime INTEGER NOT NULL,
    PRIMARY KEY (path, sha256)
);

CREATE INDEX idx_media_hashes_sha256 ON media_hashes(sha256);
