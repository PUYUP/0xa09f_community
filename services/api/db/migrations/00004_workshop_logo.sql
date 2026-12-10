-- +goose Up
-- Object key of the workshop's processed logo (256x256 PNG) in the media
-- bucket, or NULL for the default initials badge. Keys are never reused.
ALTER TABLE workshops ADD COLUMN logo_key TEXT;

-- +goose Down
ALTER TABLE workshops DROP COLUMN logo_key;
