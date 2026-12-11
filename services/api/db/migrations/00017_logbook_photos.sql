-- +goose Up
-- Photos in a logbook entry: what was found or done ("the burnt resistor").
-- Processed like item photos (resized, all metadata such as GPS removed);
-- seen by whoever can see the entry. asset_id lets the files be removed
-- with the item.
CREATE TABLE asset_log_photos (
    id         BIGSERIAL PRIMARY KEY,
    entry_id   BIGINT NOT NULL REFERENCES asset_log_entries (id) ON DELETE CASCADE,
    asset_id   BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    key        TEXT NOT NULL,
    thumb_key  TEXT NOT NULL,
    width      INT NOT NULL,
    height     INT NOT NULL,
    created_by BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX asset_log_photos_entry_idx ON asset_log_photos (entry_id, id);
CREATE INDEX asset_log_photos_asset_idx ON asset_log_photos (asset_id);

-- +goose Down
DROP TABLE asset_log_photos;
