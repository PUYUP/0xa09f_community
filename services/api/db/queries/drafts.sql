-- ---- working notes (open drafts of logbook entries) ----------------------------------

-- name: OpenLogDraft :one
-- The person's open notes on an item, started if there are none.
INSERT INTO log_drafts (asset_id, author_id, workshop_id)
VALUES (@asset_id, @author_id, (SELECT a.workshop_id FROM assets a WHERE a.id = @asset_id))
ON CONFLICT (asset_id, author_id) DO UPDATE SET updated_at = now()
RETURNING *;

-- name: GetLogDraft :one
SELECT * FROM log_drafts WHERE id = $1;

-- name: AddDraftNote :one
-- A note, and its photo (stored, on no content until the entry is posted).
WITH photo AS (
    INSERT INTO media (role, key, thumb_key, width, height, created_by, scene)
    SELECT 'photo', sqlc.narg(photo_key)::text, sqlc.narg(photo_thumb)::text, sqlc.narg(photo_w)::int, sqlc.narg(photo_h)::int, d.author_id, @scene::boolean
    FROM log_drafts d WHERE d.id = @draft_id AND sqlc.narg(photo_key)::text IS NOT NULL
    RETURNING key, id
)
INSERT INTO log_draft_notes (draft_id, body, photo_key, position)
VALUES (@draft_id, @body, (SELECT key FROM photo),
        (SELECT coalesce(max(o.position), -1) + 1 FROM log_draft_notes o WHERE o.draft_id = @draft_id))
RETURNING id, created_at, coalesce((SELECT photo.id FROM photo), 0)::bigint AS photo_id;

-- name: GetDraftNote :one
SELECT n.id, n.draft_id, n.body, n.photo_key, n.created_at, m.thumb_key AS photo_thumb, m.width AS photo_w, m.height AS photo_h,
       coalesce(m.scene, false)::boolean AS photo_scene, coalesce(m.id, 0)::bigint AS photo_id, d.author_id, d.asset_id, d.workshop_id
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
SELECT d.id, d.author_id, d.started_at, d.updated_at, d.body, d.status, d.title, d.worked_on, d.milestone, d.job_id, d.finished_job, d.minutes, d.odometer, d.odometer_unit,
       coalesce(p.handle, '')::text AS author_handle, coalesce(p.display_name, '')::text AS author_name
FROM log_drafts d JOIN profiles p ON p.user_id = d.author_id
WHERE d.asset_id = $1
ORDER BY d.started_at, d.id;

-- name: ListDraftNotes :many
SELECT n.id, n.draft_id, n.body, n.photo_key, n.created_at, m.thumb_key AS photo_thumb, m.width AS photo_w, m.height AS photo_h,
       coalesce(m.scene, false)::boolean AS photo_scene, coalesce(m.id, 0)::bigint AS photo_id
FROM log_draft_notes n LEFT JOIN media m ON m.key = n.photo_key
WHERE n.draft_id = ANY(@draft_ids::bigint[]) ORDER BY n.draft_id, n.position, n.created_at, n.id;

-- name: SetDraftEntry :one
-- One's draft on an item: the entry being written (started if none).
INSERT INTO log_drafts (asset_id, author_id, workshop_id, body, status, title, worked_on, milestone, job_id, finished_job, minutes, odometer, odometer_unit)
VALUES (@asset_id, @author_id, (SELECT a.workshop_id FROM assets a WHERE a.id = @asset_id), @body, @status, @title, sqlc.narg(worked_on), @milestone,
        sqlc.narg(job_id), @finished_job, sqlc.narg(minutes), sqlc.narg(odometer), sqlc.narg(odometer_unit))
ON CONFLICT (asset_id, author_id) DO UPDATE SET body = EXCLUDED.body, status = EXCLUDED.status, title = EXCLUDED.title,
    worked_on = EXCLUDED.worked_on, milestone = EXCLUDED.milestone, job_id = EXCLUDED.job_id, finished_job = EXCLUDED.finished_job,
    minutes = EXCLUDED.minutes, odometer = EXCLUDED.odometer, odometer_unit = EXCLUDED.odometer_unit, updated_at = now()
RETURNING *;

-- name: DeleteEmptyDraft :exec
-- A draft with no text, no status, no odometer reading and no notes left is no draft. Not a
-- quick log, which may be open on its page (an empty one is not listed).
DELETE FROM log_drafts d WHERE d.id = $1 AND d.asset_id IS NOT NULL AND d.body = '' AND d.status = '' AND d.title = '' AND d.odometer IS NULL
  AND NOT EXISTS (SELECT 1 FROM log_draft_notes n WHERE n.draft_id = d.id);

-- name: ListMyDrafts :many
-- One's drafts across workshops (where one may still write), newest first;
-- quick logs not assigned yet have no item (asset_id 0).
SELECT d.id, coalesce(d.asset_id, 0)::bigint AS asset_id, d.body, d.status AS draft_status, d.started_at, d.updated_at,
       coalesce(a.kind, '')::text AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, coalesce(a.name, '')::text AS asset_name, w.slug AS workshop_slug, w.name AS workshop_name,
       (SELECT count(*) FROM log_draft_notes n WHERE n.draft_id = d.id)::int AS notes,
       coalesce((SELECT n.body FROM log_draft_notes n WHERE n.draft_id = d.id ORDER BY n.created_at DESC, n.id DESC LIMIT 1), '')::text AS last_note
FROM log_drafts d
LEFT JOIN assets a ON a.id = d.asset_id
JOIN workshops w ON w.id = d.workshop_id
  AND (d.asset_id IS NOT NULL OR (d.body <> '' OR EXISTS (SELECT 1 FROM log_draft_notes n WHERE n.draft_id = d.id)))
JOIN workshop_members m ON m.workshop_id = w.id AND m.user_id = d.author_id AND m.role IN ('owner', 'admin', 'member')
WHERE d.author_id = $1
ORDER BY d.updated_at DESC
LIMIT 30;

-- name: AppendDraftLine :one
-- One more line at the end of one's draft on an item (started if none). No
-- row: it would be longer than an entry can be.
INSERT INTO log_drafts (asset_id, author_id, workshop_id, body)
VALUES (@asset_id, @author_id, (SELECT a.workshop_id FROM assets a WHERE a.id = @asset_id), @line)
ON CONFLICT (asset_id, author_id) DO UPDATE
SET body = CASE WHEN log_drafts.body = '' THEN EXCLUDED.body ELSE log_drafts.body || E'\n' || EXCLUDED.body END,
    updated_at = now()
WHERE char_length(log_drafts.body) + char_length(EXCLUDED.body) < 20000
RETURNING *;

-- name: SetDraftNoteBody :exec
-- A note's text (a photo's: its caption).
UPDATE log_draft_notes SET body = @body WHERE id = @id;

-- name: SetDraftNoteOrder :exec
-- One's notes in the given order (their photos go into the entry so).
UPDATE log_draft_notes n SET position = o.ord::int
FROM unnest(@ids::bigint[]) WITH ORDINALITY AS o(id, ord)
WHERE n.id = o.id AND n.draft_id = @draft_id;

-- name: GetMyDraft :one
-- One's open draft on an item.
SELECT * FROM log_drafts WHERE asset_id = @asset_id AND author_id = @author_id;

-- ---- quick logs: drafts not assigned to an item yet --------------------------------

-- name: CreateQuickLog :one
-- started_at: when it was written down, if that was earlier (without a
-- connection); worked_on: the day of it, if not today.
INSERT INTO log_drafts (workshop_id, author_id, body, started_at, worked_on)
VALUES (@workshop_id, @author_id, @body, least(coalesce(sqlc.narg(started_at), now()), now()), sqlc.narg(worked_on))
RETURNING *;

-- name: SetQuickLogBody :one
UPDATE log_drafts SET body = @body, updated_at = now() WHERE id = @id AND asset_id IS NULL
RETURNING *;

-- name: TouchDraft :exec
UPDATE log_drafts SET updated_at = now() WHERE id = $1;

-- name: ListQuickLogs :many
-- A workshop's quick logs not assigned yet, by anyone in it, newest first.
SELECT d.id, d.author_id, d.started_at, d.updated_at, d.body,
       coalesce(p.handle, '')::text AS author_handle, coalesce(p.display_name, '')::text AS author_name
FROM log_drafts d JOIN profiles p ON p.user_id = d.author_id
WHERE d.workshop_id = @workshop_id AND d.asset_id IS NULL
  AND (d.body <> '' OR EXISTS (SELECT 1 FROM log_draft_notes n WHERE n.draft_id = d.id))
ORDER BY d.updated_at DESC, d.id DESC
LIMIT 200;

-- name: ListMyItemDraftsIn :many
-- One's drafts on a workshop's items, newest first.
SELECT d.id, d.asset_id::bigint AS asset_id, d.body, d.started_at, d.updated_at, a.kind AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.name AS asset_name,
       (SELECT count(*) FROM log_draft_notes n WHERE n.draft_id = d.id)::int AS notes,
       coalesce((SELECT n.body FROM log_draft_notes n WHERE n.draft_id = d.id ORDER BY n.created_at DESC, n.id DESC LIMIT 1), '')::text AS last_note
FROM log_drafts d JOIN assets a ON a.id = d.asset_id
WHERE d.workshop_id = @workshop_id AND d.author_id = @author_id
ORDER BY d.updated_at DESC, d.id DESC
LIMIT 200;

-- name: CountUnfinished :one
-- For the workshop's menu: its quick logs (anyone's) and one's own drafts on its items.
SELECT count(*)::int FROM log_drafts d
WHERE d.workshop_id = @workshop_id
  AND ((d.asset_id IS NULL AND (d.body <> '' OR EXISTS (SELECT 1 FROM log_draft_notes n WHERE n.draft_id = d.id))) OR (d.asset_id IS NOT NULL AND d.author_id = @author_id));

-- name: AssignDraft :exec
-- A quick log filed under an item (the author has no draft on it yet).
UPDATE log_drafts SET asset_id = @asset_id, updated_at = now() WHERE id = @id AND asset_id IS NULL;

-- name: MergeDraftInto :exec
-- A quick log joins the author's draft on the item: its notes after theirs,
-- its text below; the quick log is gone (DeleteLogDraft after).
WITH moved AS (
    UPDATE log_draft_notes n
    SET draft_id = @into_id, position = n.position + (SELECT coalesce(max(o.position), -1) + 1 FROM log_draft_notes o WHERE o.draft_id = @into_id)
    WHERE n.draft_id = @from_id
    RETURNING n.id
)
UPDATE log_drafts t SET
    body = CASE WHEN f.body = '' THEN t.body WHEN t.body = '' THEN f.body ELSE t.body || f.body END,
    updated_at = now()
FROM log_drafts f
WHERE t.id = @into_id AND f.id = @from_id AND (SELECT count(*) FROM moved) >= 0;

-- ---- sent later from a device that had no connection -------------------------------

-- name: GetDeviceSend :one
SELECT * FROM device_sends WHERE user_id = @user_id AND send_id = @send_id;

-- name: AddDeviceSend :execrows
-- 0: it was sent before (or is being kept right now: this waits for it).
INSERT INTO device_sends (user_id, send_id, draft_id) VALUES (@user_id, @send_id, @draft_id)
ON CONFLICT (user_id, send_id) DO NOTHING;

-- name: SetDeviceSendNote :exec
UPDATE device_sends SET note_id = @note_id WHERE user_id = @user_id AND send_id = @send_id;

-- name: ForgetOldDeviceSends :exec
-- A year on, no device asks again.
DELETE FROM device_sends WHERE user_id = $1 AND created_at < now() - interval '1 year';

-- name: MoveDeviceSends :exec
-- A quick log joined another draft: what is still to come for it goes there.
UPDATE device_sends SET draft_id = @into_id::bigint WHERE draft_id = @from_id::bigint;
