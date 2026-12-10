-- name: EnsureProfile :one
-- Called once per authenticated request (cached in memory). Creates the
-- profile on first sight and keeps the email in sync with the auth service.
-- `inserted` is true only for brand-new members. The handle is only used
-- on insert: a random one the member can change later.
INSERT INTO profiles (user_id, email, handle)
VALUES ($1, $2, $3)
ON CONFLICT (user_id) DO UPDATE SET email = EXCLUDED.email, last_seen_at = now()
RETURNING (xmax = 0)::boolean AS inserted;

-- name: GetProfile :one
SELECT * FROM profiles WHERE user_id = $1;

-- name: GetProfileByHandle :one
SELECT * FROM profiles WHERE handle = $1;

-- name: GetProfileByEmail :one
SELECT * FROM profiles WHERE email = $1;

-- name: UpdateProfile :one
UPDATE profiles
SET display_name = $2, handle = $3, bio = $4, updated_at = now()
WHERE user_id = $1
RETURNING *;

-- name: ListProfileWorkshops :many
-- Workshops a person owns that the viewer may see on their profile: public
-- ones, plus "members" ones when the viewer is signed in.
SELECT w.*
FROM workshops w
JOIN workshop_members o ON o.workshop_id = w.id AND o.role = 'owner'
WHERE o.user_id = $1
  AND (w.visibility = 'public' OR (w.visibility = 'members' AND sqlc.arg(signed_in)::boolean))
ORDER BY w.name;
