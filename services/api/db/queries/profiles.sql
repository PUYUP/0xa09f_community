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
-- handle_changed_at starts the 30 days only when a chosen handle changes
-- (count_change); giving up the automatic user_xxxx one is free.
UPDATE profiles
SET display_name = @display_name, handle = @new_handle, bio = @bio, updated_at = now(),
    handle_changed_at = CASE WHEN profiles.handle IS DISTINCT FROM @new_handle AND @count_change::boolean THEN now() ELSE profiles.handle_changed_at END
WHERE user_id = @user_id
RETURNING *;

-- name: AddProfileHandleHistory :exec
INSERT INTO profile_handle_history (handle, user_id) VALUES (@handle, @user_id)
ON CONFLICT (handle) DO NOTHING;

-- name: DeleteProfileHandleHistory :exec
DELETE FROM profile_handle_history WHERE handle = @handle AND user_id = @user_id;

-- name: ProfileHandleHolder :one
-- Who has this handle, now or in the past (0 rows: free).
SELECT p.user_id FROM profiles p WHERE p.handle = @wanted
UNION ALL
SELECT h.user_id FROM profile_handle_history h WHERE h.handle = @wanted
LIMIT 1;

-- name: MovedProfileHandle :one
-- The current handle of the person who used to have this one.
SELECT p.handle::text FROM profile_handle_history h JOIN profiles p ON p.user_id = h.user_id
WHERE h.handle = @old_handle;

-- name: ListProfileWorkshops :many
-- Workshops a person owns that the viewer may see on their profile: public
-- ones, plus "members" ones when the viewer is signed in.
SELECT w.*
FROM workshops w
JOIN workshop_members o ON o.workshop_id = w.id AND o.role = 'owner'
WHERE o.user_id = $1
  AND (w.visibility = 'public' OR (w.visibility = 'members' AND sqlc.arg(signed_in)::boolean))
ORDER BY w.name;
