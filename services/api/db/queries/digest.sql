-- ---- the weekly summary email (opt-in: notification_preferences 'digest.weekly') -------

-- name: DigestRecipients :many
-- Who turned the weekly summary on (and has an email address).
SELECT p.user_id FROM notification_preferences np JOIN profiles p ON p.user_id = np.user_id
WHERE np.kind = 'digest.weekly' AND np.channel = 'email' AND np.enabled AND p.email <> ''
ORDER BY p.user_id;

-- name: DigestWorkshopIDs :many
SELECT workshop_id FROM workshop_members WHERE user_id = $1;

-- In the queries below, the scope is the member's workshops (ids), or, for
-- someone in none yet, the public workshops (public = true).

-- name: DigestCounts :one
SELECT count(*) FILTER (WHERE act.verb = 'created' AND (ct.kind = 'item' OR (ct.kind = 'entry' AND act.first)))::int AS started,
       count(*) FILTER (WHERE act.verb = 'created' AND ct.kind = 'entry' AND NOT act.first)::int AS entries,
       count(*) FILTER (WHERE act.verb = 'created' AND ct.kind = 'entry' AND (e.status = 'working' OR (e.status = 'done' AND a.outcome = 'fixed')))::int AS finished,
       count(*) FILTER (WHERE act.verb = 'created' AND ct.kind = 'comment')::int AS comments,
       count(*) FILTER (WHERE act.verb = 'solved')::int AS solved
FROM activities act
JOIN contents ct ON ct.id = act.content_id
JOIN workshops w ON w.id = ct.workshop_id
LEFT JOIN asset_log_entries e ON e.content_id = ct.id AND ct.kind = 'entry'
LEFT JOIN assets a ON a.id = e.asset_id
WHERE act.created_at >= @since AND ct.live
  AND (CASE WHEN @public::boolean THEN w.visibility = 'public' AND NOT ct.people_only ELSE w.id = ANY(@workshop_ids::bigint[]) END);

-- name: DigestTopEntries :many
-- The week's most talked-about logbook entries (likes and comments).
SELECT t.* FROM (
    SELECT e.id, e.body, coalesce(e.status, '')::text AS status, e.created_at, a.id AS asset_id, a.kind AS asset_kind, a.name AS asset_name,
           w.slug AS workshop_slug, w.name AS workshop_name,
           (SELECT count(*) FROM likes l WHERE l.content_id = e.content_id)::int AS likes,
           (SELECT count(*) FROM comments c WHERE c.on_content_id = e.content_id AND c.deleted_at IS NULL AND c.hidden_at IS NULL)::int AS comments
    FROM asset_log_entries e
    JOIN assets a ON a.id = e.asset_id
    JOIN workshops w ON w.id = a.workshop_id
    WHERE e.created_at >= @since AND a.kind IN ('device', 'tool', 'project')
      AND (CASE WHEN @public::boolean THEN w.visibility = 'public' AND NOT a.people_only ELSE w.id = ANY(@workshop_ids::bigint[]) END)
) t
ORDER BY t.likes + t.comments DESC, t.created_at DESC
LIMIT 3;

-- name: DigestOpenHelp :many
SELECT h.note, h.asked_at, a.id AS asset_id, a.kind AS asset_kind, a.name AS asset_name, w.slug AS workshop_slug, w.name AS workshop_name
FROM help_requests h JOIN assets a ON a.id = h.asset_id JOIN workshops w ON w.id = a.workshop_id
WHERE h.closed_at IS NULL
  AND (CASE WHEN @public::boolean THEN w.visibility = 'public' AND NOT a.people_only ELSE w.id = ANY(@workshop_ids::bigint[]) END)
ORDER BY h.asked_at DESC
LIMIT 3;

-- name: DigestSolved :many
SELECT h.note, a.id AS asset_id, a.kind AS asset_kind, a.name AS asset_name, w.slug AS workshop_slug, w.name AS workshop_name,
       coalesce(hp.handle, '')::text AS helper_handle, coalesce(hp.display_name, '')::text AS helper_name
FROM help_requests h JOIN assets a ON a.id = h.asset_id JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN comments c ON c.id = h.helped_comment_id
LEFT JOIN profiles hp ON hp.user_id = c.author_id
WHERE h.outcome = 'solved' AND h.closed_at >= @since
  AND (CASE WHEN @public::boolean THEN w.visibility = 'public' AND NOT a.people_only ELSE w.id = ANY(@workshop_ids::bigint[]) END)
ORDER BY h.closed_at DESC
LIMIT 3;
