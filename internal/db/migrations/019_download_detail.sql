-- file_path: where in the songs folder the download landed, to find its song.
-- meta: what the search told of its chart (JSON), for when there is no song.
ALTER TABLE downloads ADD COLUMN file_path TEXT NOT NULL DEFAULT '';
ALTER TABLE downloads ADD COLUMN meta TEXT NOT NULL DEFAULT '';
