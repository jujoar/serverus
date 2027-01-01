-- Which device a play was on, and what Clone Hero scored it, so that both travel
-- to peers with the play. device_id is the node's ID; empty for plays recorded
-- before it was kept, or reported by a node that keeps none.
ALTER TABLE play_history ADD COLUMN device_id TEXT NOT NULL DEFAULT '';
ALTER TABLE play_history ADD COLUMN score TEXT NOT NULL DEFAULT ''; -- JSON
ALTER TABLE play_history ADD COLUMN new_best INTEGER NOT NULL DEFAULT 0;
-- The sync_id of the history row a score-file play went into; empty until then.
ALTER TABLE recent_plays ADD COLUMN history_sync_id TEXT NOT NULL DEFAULT '';
