-- +goose Up
-- What a device kept while it had no connection and sent later: a photo for
-- a draft, or a quick log. The device chooses send_id; when it asks again
-- after an answer that got lost, the same thing is not kept twice.
CREATE TABLE device_sends (
    user_id    BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    send_id    UUID NOT NULL,
    draft_id   BIGINT REFERENCES log_drafts (id) ON DELETE SET NULL,      -- the quick log it became, or the draft it joined
    note_id    BIGINT REFERENCES log_draft_notes (id) ON DELETE SET NULL, -- the photo
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, send_id)
);
CREATE INDEX device_sends_draft_idx ON device_sends (draft_id);
CREATE INDEX device_sends_note_idx ON device_sends (note_id);

-- +goose Down
DROP TABLE device_sends;
