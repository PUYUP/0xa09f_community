-- +goose Up
-- Working notes: what someone notes while working on an item, line by line
-- ("09:12 started on the power supply"), saved as they go and seen by
-- whoever may see the item, until they post them to its logbook as one
-- entry (or discard them). One open set per person and item.
CREATE TABLE log_drafts (
    id         BIGSERIAL PRIMARY KEY,
    asset_id   BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    author_id  BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (asset_id, author_id)
);

CREATE TABLE log_draft_notes (
    id          BIGSERIAL PRIMARY KEY,
    draft_id    BIGINT NOT NULL REFERENCES log_drafts (id) ON DELETE CASCADE,
    body        TEXT NOT NULL DEFAULT '' CHECK (char_length(body) <= 2000),
    -- A photo with it (processed like logbook photos; it moves to the entry).
    photo_key   TEXT,
    photo_thumb TEXT,
    photo_w     INT,
    photo_h     INT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT note_says_something CHECK (body <> '' OR photo_key IS NOT NULL)
);
CREATE INDEX log_draft_notes_draft_idx ON log_draft_notes (draft_id, created_at, id);

-- +goose Down
DROP TABLE log_draft_notes;
DROP TABLE log_drafts;
