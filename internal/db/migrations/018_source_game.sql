-- Which game a play was in: 'clone_hero' or 'yarg'. Earlier rows, and those of
-- v1.4 peers, which send none, are Clone Hero's.
ALTER TABLE play_history ADD COLUMN source_game TEXT NOT NULL DEFAULT 'clone_hero';
