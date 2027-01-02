-- +goose Up
-- Hiding a part of a photo (a number plate, a face) makes new files under new
-- names: the old ones are deleted, and a copy someone's browser or a cache
-- kept is not what the page shows any more. A note that is not posted yet
-- points at its photo by its file, so it follows.
ALTER TABLE log_draft_notes
    DROP CONSTRAINT log_draft_notes_photo_fkey,
    ADD CONSTRAINT log_draft_notes_photo_fkey FOREIGN KEY (photo_key) REFERENCES media (key) ON UPDATE CASCADE ON DELETE SET NULL;

-- +goose Down
ALTER TABLE log_draft_notes
    DROP CONSTRAINT log_draft_notes_photo_fkey,
    ADD CONSTRAINT log_draft_notes_photo_fkey FOREIGN KEY (photo_key) REFERENCES media (key) ON DELETE SET NULL;
