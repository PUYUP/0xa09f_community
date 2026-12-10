-- name: EnsureProfile :one
-- Called once per authenticated request (cached in memory). Creates the
-- profile on first sight and keeps the email in sync with the auth service.
-- `inserted` is true only for brand-new members.
INSERT INTO profiles (user_id, email)
VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET email = EXCLUDED.email, last_seen_at = now()
RETURNING (xmax = 0)::boolean AS inserted;

-- name: GetProfile :one
SELECT * FROM profiles WHERE user_id = $1;

-- name: GetProfileByHandle :one
SELECT * FROM profiles WHERE handle = $1;

-- name: GetProfileByEmail :one
SELECT * FROM profiles WHERE email = $1;
