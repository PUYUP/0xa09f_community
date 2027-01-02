-- ---- help requests: threads in an item's discussion (up to 3 open) ------------------

-- name: ListOpenHelp :many
-- An item's open help requests, oldest first, with their answers (replies).
SELECT h.id, h.note, h.asked_at, coalesce(h.comment_id, 0)::bigint AS comment_id,
       coalesce(p.handle, '')::text AS asked_by_handle, coalesce(p.display_name, '')::text AS asked_by_name,
       (SELECT count(*) FROM comments r WHERE r.parent_id = h.comment_id AND r.deleted_at IS NULL AND r.hidden_at IS NULL)::int AS answers
FROM help_requests h LEFT JOIN profiles p ON p.user_id = h.asked_by
WHERE h.asset_id = $1 AND h.closed_at IS NULL
ORDER BY h.asked_at, h.id;

-- name: CountOpenHelp :one
SELECT count(*)::int FROM help_requests WHERE asset_id = $1 AND closed_at IS NULL;

-- name: GetHelpRequest :one
SELECT * FROM help_requests WHERE id = $1;

-- name: GetOpenHelpByComment :one
SELECT * FROM help_requests WHERE comment_id = $1 AND closed_at IS NULL;

-- name: ListHelpByAsset :many
-- Every help request of an item that has a thread (for its discussion).
SELECT id, comment_id::bigint AS comment_id, (closed_at IS NULL)::boolean AS open, coalesce(outcome, '')::text AS outcome
FROM help_requests WHERE asset_id = $1 AND comment_id IS NOT NULL;

-- name: AddHelpRequest :one
INSERT INTO help_requests (asset_id, note, asked_by, comment_id) VALUES (@asset_id, @note, @asked_by, @comment_id) RETURNING *;

-- name: CloseHelpRequest :execrows
-- Solved (maybe by a reply that helped) or withdrawn.
UPDATE help_requests SET closed_at = now(), closed_by = @closed_by, outcome = @outcome,
       helped_comment_id = nullif(@helped_comment_id::bigint, 0)
WHERE id = @id AND closed_at IS NULL;


-- name: SetHelpRequestNote :exec
UPDATE help_requests SET note = @note WHERE id = @id AND closed_at IS NULL;

-- name: ListHelpRequests :many
-- The Needs help list (solved false: still asking, newest first) or what
-- was solved (solved true: newest solved first), in the workshops the viewer
-- may see (public ones, "a09f members" ones when signed in, their own).
-- kind: '' or 'device' or 'project'. before: the last request shown.
SELECT h.id AS request_id, h.note, h.asked_at, coalesce(h.closed_at, h.asked_at)::timestamptz AS closed_at, coalesce(h.comment_id, 0)::bigint AS comment_id,
       a.id, a.kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.name, coalesce(a.status, '')::text AS status, h.field,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key,
       w.slug AS workshop_slug, w.name AS workshop_name,
       coalesce(ap.handle, '')::text AS asked_by_handle, coalesce(ap.display_name, '')::text AS asked_by_name,
       (SELECT count(*) FROM comments cc WHERE cc.parent_id = h.comment_id AND cc.deleted_at IS NULL AND cc.hidden_at IS NULL)::int AS answers,
       coalesce(h.helped_comment_id, 0)::bigint AS helped_comment_id, coalesce(ht.entry_id, 0)::bigint AS helped_entry_id,
       coalesce(CASE WHEN c.deleted_at IS NULL AND c.hidden_at IS NULL THEN c.body END, '')::text AS helped_body,
       coalesce(hp.handle, '')::text AS helper_handle, coalesce(hp.display_name, '')::text AS helper_name
FROM help_requests h
JOIN assets a ON a.id = h.asset_id
JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN profiles ap ON ap.user_id = h.asked_by
LEFT JOIN comments c ON c.id = h.helped_comment_id
LEFT JOIN threads ht ON ht.content_id = c.on_content_id
LEFT JOIN profiles hp ON hp.user_id = c.author_id
WHERE a.kind IN ('device', 'project')
  AND (CASE WHEN @solved::boolean THEN h.outcome = 'solved' ELSE h.closed_at IS NULL END)
  AND (@kind::text = '' OR a.kind = @kind)
  AND in_field(h.field, @field::text)
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer)
  AND (@before::bigint = 0 OR (CASE WHEN @solved THEN (h.closed_at, h.id) < (SELECT b.closed_at, b.id FROM help_requests b WHERE b.id = @before)
                                    ELSE (h.asked_at, h.id) < (SELECT b.asked_at, b.id FROM help_requests b WHERE b.id = @before) END))
ORDER BY (CASE WHEN @solved THEN h.closed_at ELSE h.asked_at END) DESC, h.id DESC
LIMIT @max_rows;

-- name: CountHelpRequests :one
SELECT count(*)::int FROM help_requests h JOIN assets a ON a.id = h.asset_id JOIN workshops w ON w.id = a.workshop_id
WHERE a.kind IN ('device', 'project')
  AND (CASE WHEN @solved::boolean THEN h.outcome = 'solved' ELSE h.closed_at IS NULL END)
  AND in_field(h.field, @field::text)
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer);

-- name: HelpAudience :many
-- Who hears that a repair or project asks for help: its workshop's people,
-- and whoever commented on it and may still look at it.
SELECT m.user_id FROM workshop_members m WHERE m.workshop_id = @workshop_id
UNION
SELECT c.author_id::bigint FROM comments c JOIN threads t ON t.content_id = c.on_content_id
WHERE t.asset_id = @asset_id AND c.author_id IS NOT NULL AND c.deleted_at IS NULL AND can_see(c.author_id, c.content_id);
