-- ---- working notes (open drafts of logbook entries) ----------------------------------

-- name: OpenLogDraft :one
-- The person's open notes on an item, started if there are none.
INSERT INTO log_drafts (asset_id, author_id) VALUES (@asset_id, @author_id)
ON CONFLICT (asset_id, author_id) DO UPDATE SET updated_at = now()
RETURNING *;

-- name: GetLogDraft :one
SELECT * FROM log_drafts WHERE id = $1;

-- name: AddDraftNote :one
INSERT INTO log_draft_notes (draft_id, body, photo_key, photo_thumb, photo_w, photo_h)
VALUES (@draft_id, @body, @photo_key, @photo_thumb, @photo_w, @photo_h)
RETURNING *;

-- name: GetDraftNote :one
SELECT n.*, d.author_id, d.asset_id FROM log_draft_notes n JOIN log_drafts d ON d.id = n.draft_id WHERE n.id = $1;

-- name: DeleteDraftNote :exec
DELETE FROM log_draft_notes WHERE id = $1;

-- name: CountDraftNotes :one
SELECT count(*)::int AS notes, count(photo_key)::int AS photos FROM log_draft_notes WHERE draft_id = $1;

-- name: DeleteLogDraft :exec
DELETE FROM log_drafts WHERE id = $1;

-- name: ListAssetDrafts :many
-- An item's open notes, by who wrote them (the oldest started first).
SELECT d.id, d.author_id, d.started_at, d.updated_at,
       coalesce(p.handle, '')::text AS author_handle, coalesce(p.display_name, '')::text AS author_name
FROM log_drafts d JOIN profiles p ON p.user_id = d.author_id
WHERE d.asset_id = $1
ORDER BY d.started_at, d.id;

-- name: ListDraftNotes :many
SELECT * FROM log_draft_notes WHERE draft_id = ANY(@draft_ids::bigint[]) ORDER BY draft_id, created_at, id;
