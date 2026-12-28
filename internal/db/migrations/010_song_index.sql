-- mod_time (Unix nanoseconds) and file_size fingerprint a song on disk, so that
-- unchanged songs are not hashed again. An empty file_hash means "not hashed
-- yet"; old_hash then keeps the last known one.
ALTER TABLE songs ADD COLUMN mod_time INTEGER NOT NULL DEFAULT 0;
ALTER TABLE songs ADD COLUMN old_hash TEXT NOT NULL DEFAULT '';
