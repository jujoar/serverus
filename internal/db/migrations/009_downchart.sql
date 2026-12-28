-- downchart: generate the missing difficulties once the download finishes.
-- note: what that step did; it never fails the download.
ALTER TABLE downloads ADD COLUMN downchart INTEGER NOT NULL DEFAULT 0;
ALTER TABLE downloads ADD COLUMN note TEXT NOT NULL DEFAULT '';
