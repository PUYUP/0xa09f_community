-- ---- working notes (open drafts of logbook entries) ----------------------------------

-- name: OpenLogDraft :one
-- The person's open notes on an item, started if there are none.
INSERT INTO log_drafts (asset_id, author_id) VALUES (@asset_id, @author_id)
ON CONFLICT (asset_id, author_id) DO UPDATE SET updated_at = now()
RETURNING *;

-- name: GetLogDraft :one
SELECT * FROM log_drafts WHERE id = $1;

-- name: AddDraftNote :one
-- A note, and its photo (stored, on no content until the entry is posted).
WITH photo AS (
    INSERT INTO media (role, key, thumb_key, width, height, created_by)
    SELECT 'photo', sqlc.narg(photo_key)::text, sqlc.narg(photo_thumb)::text, sqlc.narg(photo_w)::int, sqlc.narg(photo_h)::int, d.author_id
    FROM log_drafts d WHERE d.id = @draft_id AND sqlc.narg(photo_key)::text IS NOT NULL
    RETURNING key
)
INSERT INTO log_draft_notes (draft_id, body, photo_key)
VALUES (@draft_id, @body, (SELECT key FROM photo))
RETURNING id, created_at;

-- name: GetDraftNote :one
SELECT n.id, n.draft_id, n.body, n.photo_key, n.created_at, m.thumb_key AS photo_thumb, m.width AS photo_w, m.height AS photo_h,
       d.author_id, d.asset_id
FROM log_draft_notes n JOIN log_drafts d ON d.id = n.draft_id LEFT JOIN media m ON m.key = n.photo_key
WHERE n.id = $1;

-- name: DeleteDraftNote :exec
DELETE FROM log_draft_notes WHERE id = $1;

-- name: CountDraftNotes :one
SELECT count(*)::int AS notes, count(photo_key)::int AS photos FROM log_draft_notes WHERE draft_id = $1;

-- name: DeleteLogDraft :exec
DELETE FROM log_drafts WHERE id = $1;

-- name: ListAssetDrafts :many
-- An item's open notes, by who wrote them (the oldest started first).
SELECT d.id, d.author_id, d.started_at, d.updated_at, d.body, d.status,
       coalesce(p.handle, '')::text AS author_handle, coalesce(p.display_name, '')::text AS author_name
FROM log_drafts d JOIN profiles p ON p.user_id = d.author_id
WHERE d.asset_id = $1
ORDER BY d.started_at, d.id;

-- name: ListDraftNotes :many
SELECT n.id, n.draft_id, n.body, n.photo_key, n.created_at, m.thumb_key AS photo_thumb, m.width AS photo_w, m.height AS photo_h
FROM log_draft_notes n LEFT JOIN media m ON m.key = n.photo_key
WHERE n.draft_id = ANY(@draft_ids::bigint[]) ORDER BY n.draft_id, n.created_at, n.id;

-- name: SetDraftEntry :one
-- One's draft on an item: the entry being written (started if none).
INSERT INTO log_drafts (asset_id, author_id, body, status) VALUES (@asset_id, @author_id, @body, @status)
ON CONFLICT (asset_id, author_id) DO UPDATE SET body = EXCLUDED.body, status = EXCLUDED.status, updated_at = now()
RETURNING *;

-- name: DeleteEmptyDraft :exec
-- A draft with no text, no status and no notes left is no draft.
DELETE FROM log_drafts d WHERE d.id = $1 AND d.body = '' AND d.status = ''
  AND NOT EXISTS (SELECT 1 FROM log_draft_notes n WHERE n.draft_id = d.id);

-- name: ListMyDrafts :many
-- One's drafts across workshops (where one may still write), newest first.
SELECT d.id, d.asset_id, d.body, d.status AS draft_status, d.started_at, d.updated_at,
       a.kind AS asset_kind, a.name AS asset_name, w.slug AS workshop_slug, w.name AS workshop_name,
       (SELECT count(*) FROM log_draft_notes n WHERE n.draft_id = d.id)::int AS notes,
       coalesce((SELECT n.body FROM log_draft_notes n WHERE n.draft_id = d.id ORDER BY n.created_at DESC, n.id DESC LIMIT 1), '')::text AS last_note
FROM log_drafts d
JOIN assets a ON a.id = d.asset_id
JOIN workshops w ON w.id = a.workshop_id
JOIN workshop_members m ON m.workshop_id = w.id AND m.user_id = d.author_id AND m.role IN ('owner', 'admin', 'member')
WHERE d.author_id = $1
ORDER BY d.updated_at DESC
LIMIT 30;

-- name: AppendDraftLine :one
-- One more line at the end of one's draft on an item (started if none).
INSERT INTO log_drafts (asset_id, author_id, body) VALUES (@asset_id, @author_id, @line)
ON CONFLICT (asset_id, author_id) DO UPDATE
SET body = left(CASE WHEN log_drafts.body = '' THEN EXCLUDED.body ELSE log_drafts.body || E'\n' || EXCLUDED.body END, 5000),
    updated_at = now()
RETURNING *;
