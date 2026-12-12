-- ---- help requests (help wanted, and their history) --------------------------------

-- name: GetOpenHelpRequest :one
SELECT h.*, coalesce(p.handle, '')::text AS asked_by_handle, coalesce(p.display_name, '')::text AS asked_by_name
FROM help_requests h LEFT JOIN profiles p ON p.user_id = h.asked_by
WHERE h.asset_id = $1 AND h.closed_at IS NULL;

-- name: AddHelpRequest :one
INSERT INTO help_requests (asset_id, note, asked_by) VALUES (@asset_id, @note, @asked_by) RETURNING *;

-- name: SetHelpRequestNote :exec
UPDATE help_requests SET note = @note WHERE id = @id AND closed_at IS NULL;

-- name: CloseHelpRequest :execrows
-- Solved (maybe by a comment that helped) or withdrawn.
UPDATE help_requests SET closed_at = now(), closed_by = @closed_by, outcome = @outcome,
       helped_comment_id = nullif(@helped_comment_id::bigint, 0)
WHERE asset_id = @asset_id AND closed_at IS NULL;

-- name: ListHelpHistory :many
-- An item's earlier help requests, newest first, with the comment that helped.
SELECT h.id, h.note, h.asked_at, h.closed_at::timestamptz AS closed_at, h.outcome::text AS outcome,
       coalesce(h.helped_comment_id, 0)::bigint AS helped_comment_id, coalesce(c.entry_id, 0)::bigint AS helped_entry_id,
       coalesce(CASE WHEN c.deleted_at IS NULL AND c.hidden_at IS NULL THEN c.body END, '')::text AS helped_body,
       coalesce(hp.handle, '')::text AS helper_handle, coalesce(hp.display_name, '')::text AS helper_name,
       coalesce(ap.handle, '')::text AS asked_by_handle, coalesce(ap.display_name, '')::text AS asked_by_name
FROM help_requests h
LEFT JOIN comments c ON c.id = h.helped_comment_id
LEFT JOIN profiles hp ON hp.user_id = c.author_id
LEFT JOIN profiles ap ON ap.user_id = h.asked_by
WHERE h.asset_id = $1 AND h.closed_at IS NOT NULL
ORDER BY h.closed_at DESC, h.id DESC
LIMIT 50;

-- name: ListHelpRequests :many
-- The Needs help list (solved false: still asking, newest first) or what
-- was solved (solved true: newest solved first), in the workshops the viewer
-- may see (public ones, "a09f members" ones when signed in, their own).
-- kind: '' or 'device' or 'project'. before: the last request shown.
SELECT h.id AS request_id, h.note, h.asked_at, coalesce(h.closed_at, h.asked_at)::timestamptz AS closed_at,
       a.id, a.kind, a.name, coalesce(a.status, '')::text AS status,
       coalesce((SELECT ph.thumb_key FROM asset_photos ph WHERE ph.asset_id = a.id ORDER BY ph.position, ph.id LIMIT 1), '')::text AS cover_thumb_key,
       w.slug AS workshop_slug, w.name AS workshop_name,
       coalesce(ap.handle, '')::text AS asked_by_handle, coalesce(ap.display_name, '')::text AS asked_by_name,
       (SELECT count(*) FROM comments cc WHERE cc.asset_id = a.id AND cc.entry_id IS NULL AND cc.deleted_at IS NULL AND cc.hidden_at IS NULL AND cc.created_at >= h.asked_at)::int AS answers,
       coalesce(h.helped_comment_id, 0)::bigint AS helped_comment_id, coalesce(c.entry_id, 0)::bigint AS helped_entry_id,
       coalesce(CASE WHEN c.deleted_at IS NULL AND c.hidden_at IS NULL THEN c.body END, '')::text AS helped_body,
       coalesce(hp.handle, '')::text AS helper_handle, coalesce(hp.display_name, '')::text AS helper_name
FROM help_requests h
JOIN assets a ON a.id = h.asset_id
JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN profiles ap ON ap.user_id = h.asked_by
LEFT JOIN comments c ON c.id = h.helped_comment_id
LEFT JOIN profiles hp ON hp.user_id = c.author_id
WHERE a.kind IN ('device', 'project')
  AND (CASE WHEN @solved::boolean THEN h.outcome = 'solved' ELSE h.closed_at IS NULL END)
  AND (@kind::text = '' OR a.kind = @kind)
  AND (w.visibility = 'public' OR (@viewer::bigint <> 0 AND w.visibility = 'members')
       OR EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = w.id AND m.user_id = @viewer))
  AND (@before::bigint = 0 OR (CASE WHEN @solved THEN (h.closed_at, h.id) < (SELECT b.closed_at, b.id FROM help_requests b WHERE b.id = @before)
                                    ELSE (h.asked_at, h.id) < (SELECT b.asked_at, b.id FROM help_requests b WHERE b.id = @before) END))
ORDER BY (CASE WHEN @solved THEN h.closed_at ELSE h.asked_at END) DESC, h.id DESC
LIMIT @max_rows;

-- name: CountHelpRequests :one
SELECT count(*)::int FROM help_requests h JOIN assets a ON a.id = h.asset_id JOIN workshops w ON w.id = a.workshop_id
WHERE a.kind IN ('device', 'project')
  AND (CASE WHEN @solved::boolean THEN h.outcome = 'solved' ELSE h.closed_at IS NULL END)
  AND (w.visibility = 'public' OR (@viewer::bigint <> 0 AND w.visibility = 'members')
       OR EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = w.id AND m.user_id = @viewer));

-- name: HelpAudience :many
-- Who hears that a repair or project asks for help: its workshop's people,
-- and whoever commented on it (unless the workshop is private: its people only).
SELECT m.user_id FROM workshop_members m WHERE m.workshop_id = @workshop_id
UNION
SELECT c.author_id::bigint FROM comments c
WHERE c.asset_id = @asset_id AND c.author_id IS NOT NULL AND c.deleted_at IS NULL AND @with_commenters::boolean;
