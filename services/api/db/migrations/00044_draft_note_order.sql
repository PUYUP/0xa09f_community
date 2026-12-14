-- +goose Up
-- The order of a working note's photos (chosen by its author; they go into
-- the entry in that order). Notes already there keep theirs (by time).
ALTER TABLE log_draft_notes ADD COLUMN position INT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE log_draft_notes DROP COLUMN position;
