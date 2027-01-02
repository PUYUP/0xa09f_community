-- ---- "New entry" from anywhere: where one may write, and what --------------------

-- name: ListWritableWorkshops :many
-- The workshops one may write logbook entries in (not as a viewer), the one
-- one wrote in last first.
SELECT w.id, w.slug, w.name FROM workshops w
JOIN workshop_members m ON m.workshop_id = w.id
WHERE m.user_id = $1 AND m.role IN ('owner', 'admin', 'member')
ORDER BY (SELECT max(e.created_at) FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
          WHERE a.workshop_id = w.id AND e.created_by = $1) DESC NULLS LAST, w.name, w.id;

-- name: ListBench :many
-- A workshop's repairs and projects still going (latest changed first).
SELECT a.id, a.kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.name, coalesce(a.status, '')::text AS status,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key
FROM assets a
WHERE a.workshop_id = @workshop_id AND a.kind IN ('device', 'project') AND coalesce(a.status, '') NOT IN ('done', 'working')
ORDER BY a.updated_at DESC, a.id DESC
LIMIT 12;

-- name: ListMyRecentItems :many
-- What one wrote about lately in a workshop (repairs, projects, tools).
SELECT a.id, a.kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.name, coalesce(a.status, '')::text AS status,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key,
       max(e.created_at)::timestamptz AS last_at
FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
WHERE e.created_by = @user_id AND a.workshop_id = @workshop_id AND a.kind IN ('device', 'project', 'tool')
GROUP BY a.id
ORDER BY max(e.created_at) DESC
LIMIT 6;
