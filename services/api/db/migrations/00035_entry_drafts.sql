-- +goose Up
-- Drafts of logbook entries: one's open draft on an item now also keeps the
-- entry being written (its text and the status chosen), saved as it is
-- typed, besides the working notes. Posting the entry ends the draft.
ALTER TABLE log_drafts
    ADD COLUMN body   TEXT NOT NULL DEFAULT '' CHECK (char_length(body) <= 5000),
    ADD COLUMN status TEXT NOT NULL DEFAULT '' CHECK (char_length(status) <= 30);
CREATE INDEX log_drafts_author_idx ON log_drafts (author_id, updated_at DESC);

-- +goose Down
DROP INDEX log_drafts_author_idx;
ALTER TABLE log_drafts DROP COLUMN status, DROP COLUMN body;
