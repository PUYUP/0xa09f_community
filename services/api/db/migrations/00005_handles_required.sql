-- +goose Up
-- Every member has a handle, so people are shown by name or @handle and
-- never by email. Existing members get a random one they can change.
-- md5 gives 0-9a-f only, which fits handle_format.
UPDATE profiles
SET handle = 'user_' || substr(md5(random()::text || user_id::text), 1, 8)
WHERE handle IS NULL;
ALTER TABLE profiles ALTER COLUMN handle SET NOT NULL;

-- +goose Down
ALTER TABLE profiles ALTER COLUMN handle DROP NOT NULL;
