-- name: TouchProfile :one
-- Creates the profile on first sight, otherwise just records activity.
INSERT INTO profiles (user_id)
VALUES ($1)
ON CONFLICT (user_id) DO UPDATE SET last_seen_at = now()
RETURNING *;

-- name: GetProfileByHandle :one
SELECT * FROM profiles WHERE handle = $1;
