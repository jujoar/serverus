-- ref_id names the account or song request that a notification is about.
ALTER TABLE notifications ADD COLUMN ref_id TEXT NOT NULL DEFAULT '';
