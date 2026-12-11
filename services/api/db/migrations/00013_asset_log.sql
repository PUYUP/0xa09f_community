-- +goose Up
-- A device's or tool's logbook: dated entries ("Replaced C12, hum gone").
-- An entry may also record a repair status change (status = the new one);
-- changes made from the edit form are logged with an empty body. Seen by
-- whoever can see the item; written by its workshop's members.
CREATE TABLE asset_log_entries (
    id         BIGSERIAL PRIMARY KEY,
    asset_id   BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    body       TEXT NOT NULL DEFAULT '' CHECK (char_length(body) <= 5000),
    status     TEXT CHECK (status IN ('received', 'diagnosing', 'in_repair', 'testing', 'done')),
    created_by BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT log_entry_says_something CHECK (body <> '' OR status IS NOT NULL)
);
CREATE INDEX asset_log_entries_asset_idx ON asset_log_entries (asset_id, created_at DESC, id DESC);

-- +goose Down
DROP TABLE asset_log_entries;
