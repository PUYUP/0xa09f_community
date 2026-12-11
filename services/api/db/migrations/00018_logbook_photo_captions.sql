-- +goose Up
-- A logbook photo's caption ("R14, the burnt one"); optional, also its alt text.
ALTER TABLE asset_log_photos ADD COLUMN caption TEXT NOT NULL DEFAULT '' CHECK (char_length(caption) <= 500);

-- +goose Down
ALTER TABLE asset_log_photos DROP COLUMN caption;
