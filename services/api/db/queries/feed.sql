-- ---- feed: what happened, newest first ------------------------------------------------

-- name: ListFeed :many
-- One timeline of a workshop (workshop_id), or of every workshop the viewer
-- may see (workshop_id 0: public ones, "a09f members" ones when signed in,
-- and their own workshops): logbook entries (the first one of an item
-- is when it was started), comments (not removed or hidden) and items that
-- have no logbook entry. Repairs, projects and tools: parts are for members.
-- kind: '' (all), 'entry' or 'comment'. before: older than this (the last
-- row's time; far in the future for the newest).
SELECT f.type::text AS type, f.id::bigint AS id, f.created_at::timestamptz AS created_at,
       f.asset_id::bigint AS asset_id, f.entry_id::bigint AS entry_id, f.parent_id::bigint AS parent_id,
       f.actor_id::bigint AS actor_id, f.body::text AS body, f.status::text AS status, f.first::boolean AS first,
       a.kind AS asset_kind, a.name AS asset_name, coalesce(a.status, '')::text AS asset_status,
       coalesce((SELECT ph.thumb_key FROM asset_photos ph WHERE ph.asset_id = a.id ORDER BY ph.position, ph.id LIMIT 1), '')::text AS cover_thumb_key,
       w.id AS workshop_id, w.slug AS workshop_slug, w.name AS workshop_name, coalesce(w.logo_key, '')::text AS workshop_logo_key,
       coalesce(p.handle, '')::text AS actor_handle, coalesce(p.display_name, '')::text AS actor_name
FROM (
    SELECT 'entry' AS type, e.id, e.created_at, e.asset_id, e.id AS entry_id, 0::bigint AS parent_id,
           coalesce(e.created_by, 0) AS actor_id, e.body, coalesce(e.status, '') AS status,
           NOT EXISTS (SELECT 1 FROM asset_log_entries o WHERE o.asset_id = e.asset_id AND o.id < e.id) AS first
    FROM asset_log_entries e
    UNION ALL
    SELECT 'comment', c.id, c.created_at, c.asset_id, coalesce(c.entry_id, 0), coalesce(c.parent_id, 0),
           coalesce(c.author_id, 0), c.body, '', false
    FROM comments c WHERE c.deleted_at IS NULL AND c.hidden_at IS NULL
    UNION ALL
    SELECT 'item', x.id, x.created_at, x.id, 0, 0, coalesce(x.created_by, 0), '', '', true
    FROM assets x WHERE NOT EXISTS (SELECT 1 FROM asset_log_entries o WHERE o.asset_id = x.id)
) f
JOIN assets a ON a.id = f.asset_id
JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN profiles p ON p.user_id = nullif(f.actor_id, 0)
WHERE a.kind IN ('device', 'tool', 'project')
  AND (CASE WHEN @workshop_id::bigint = 0
            THEN w.visibility = 'public' OR (@viewer::bigint <> 0 AND w.visibility = 'members')
                 OR EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = w.id AND m.user_id = @viewer)
            ELSE w.id = @workshop_id END)
  AND (@kind::text = '' OR f.type = @kind OR (@kind = 'entry' AND f.type = 'item'))
  AND f.created_at < @before::timestamptz
ORDER BY f.created_at DESC, f.id DESC
LIMIT @max_rows;

-- name: ListCommentPhotosByIDs :many
SELECT comment_id, id, key, thumb_key, width, height FROM comment_photos
WHERE comment_id = ANY(@ids::bigint[]) ORDER BY comment_id, id;
