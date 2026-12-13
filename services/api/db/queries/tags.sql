-- ---- hashtags -----------------------------------------------------------------------
-- What is seen of them follows where things live: public workshops, "a09f
-- members" ones when signed in, and one's own (never a private workshop's
-- tag to others, not even its name in suggestions).

-- name: UpsertTags :exec
INSERT INTO tags (name, label)
SELECT unnest(@names::text[]), unnest(@labels::text[])
ON CONFLICT (name) DO NOTHING;

-- name: DropTaggingsExcept :exec
-- One thing's tags from one source, all but these names.
DELETE FROM taggings g
WHERE g.source = @source
  AND coalesce(g.asset_id, 0) = @asset_id::bigint AND coalesce(g.entry_id, 0) = @entry_id::bigint AND coalesce(g.comment_id, 0) = @comment_id::bigint
  AND NOT EXISTS (SELECT 1 FROM tags t WHERE t.id = g.tag_id AND t.name = ANY(@names::text[]));

-- name: AddTaggings :exec
INSERT INTO taggings (tag_id, asset_id, entry_id, comment_id, workshop_id, source)
SELECT t.id, nullif(@asset_id::bigint, 0), nullif(@entry_id::bigint, 0), nullif(@comment_id::bigint, 0), nullif(@workshop_id::bigint, 0), @source
FROM tags t WHERE t.name = ANY(@names::text[])
ON CONFLICT DO NOTHING;

-- name: ListAssetTags :many
-- An item's tags: chosen on it (manual) and written in its notes.
SELECT t.name, t.label, bool_or(g.source = 'manual')::boolean AS manual
FROM taggings g JOIN tags t ON t.id = g.tag_id
WHERE g.asset_id = $1
GROUP BY t.id
ORDER BY bool_or(g.source = 'manual') DESC, t.name;

-- name: GetTag :one
SELECT * FROM tags WHERE name = $1;

-- name: ListTagged :many
-- What carries a tag, newest first: items (repairs, projects, tools),
-- logbook entries and comments (not removed or hidden). kind: '' or
-- 'item', 'entry', 'comment'. before: older than this.
SELECT x.kind::text AS kind, x.id::bigint AS id, x.asset_id::bigint AS asset_id, x.at::timestamptz AS at
FROM (
    SELECT DISTINCT ON (g.asset_id) 'item' AS kind, g.asset_id AS id, g.asset_id, a.created_at AS at, g.workshop_id
    FROM taggings g JOIN assets a ON a.id = g.asset_id
    WHERE g.tag_id = @tag_id AND a.kind IN ('device', 'project', 'tool')
    UNION ALL
    SELECT 'entry', e.id, e.asset_id, e.created_at, g.workshop_id
    FROM taggings g JOIN asset_log_entries e ON e.id = g.entry_id JOIN assets a ON a.id = e.asset_id
    WHERE g.tag_id = @tag_id AND a.kind IN ('device', 'project', 'tool')
    UNION ALL
    SELECT 'comment', c.id, c.asset_id, c.created_at, g.workshop_id
    FROM taggings g JOIN comments c ON c.id = g.comment_id
    WHERE g.tag_id = @tag_id AND c.deleted_at IS NULL AND c.hidden_at IS NULL
) x
JOIN workshops w ON w.id = x.workshop_id
WHERE (w.visibility = 'public' OR (@viewer::bigint <> 0 AND w.visibility = 'members')
       OR EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = w.id AND m.user_id = @viewer))
  AND (@kind::text = '' OR x.kind = @kind)
  AND x.at < @before::timestamptz
ORDER BY x.at DESC, x.id DESC
LIMIT @max_rows;

-- name: CountTagged :one
SELECT count(DISTINCT g.asset_id) FILTER (WHERE g.asset_id IS NOT NULL AND a.kind IN ('device', 'project', 'tool'))::int AS items,
       count(g.entry_id)::int AS entries,
       count(g.comment_id) FILTER (WHERE c.deleted_at IS NULL AND c.hidden_at IS NULL)::int AS comments
FROM taggings g
JOIN workshops w ON w.id = g.workshop_id
LEFT JOIN assets a ON a.id = g.asset_id
LEFT JOIN comments c ON c.id = g.comment_id
WHERE g.tag_id = @tag_id
  AND (w.visibility = 'public' OR (@viewer::bigint <> 0 AND w.visibility = 'members')
       OR EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = w.id AND m.user_id = @viewer));

-- name: SuggestTags :many
-- Tags starting with what is typed, the most used first (where the viewer may look).
SELECT t.name, t.label, count(*)::int AS uses
FROM tags t JOIN taggings g ON g.tag_id = t.id JOIN workshops w ON w.id = g.workshop_id
WHERE t.name LIKE @prefix::text || '%'
  AND (w.visibility = 'public' OR (@viewer::bigint <> 0 AND w.visibility = 'members')
       OR EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = w.id AND m.user_id = @viewer))
GROUP BY t.id
ORDER BY count(*) DESC, t.name
LIMIT 8;

-- name: TrendingTags :many
-- The most used tags lately (where the viewer may look).
SELECT t.name, t.label, count(*)::int AS uses
FROM tags t JOIN taggings g ON g.tag_id = t.id JOIN workshops w ON w.id = g.workshop_id
WHERE g.created_at >= @since::timestamptz
  AND (w.visibility = 'public' OR (@viewer::bigint <> 0 AND w.visibility = 'members')
       OR EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = w.id AND m.user_id = @viewer))
GROUP BY t.id
ORDER BY count(*) DESC, t.name
LIMIT @max_rows;

-- name: ListEntriesByIDs :many
-- Logbook entries by id (for lists across items: a tag's page).
SELECT e.id, e.body, e.status, e.created_at, e.updated_at, e.asset_id, a.kind AS asset_kind, a.name AS asset_name,
       coalesce(a.status, '')::text AS asset_status, w.slug AS workshop_slug,
       coalesce((SELECT ph.thumb_key FROM asset_photos ph WHERE ph.asset_id = a.id ORDER BY ph.position, ph.id LIMIT 1), '')::text AS cover_thumb_key,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN profiles p ON p.user_id = e.created_by
WHERE e.id = ANY(@ids::bigint[]);

-- name: ListAssetsByIDs :many
SELECT a.id, a.kind, a.name, coalesce(a.status, '')::text AS status, a.brand, a.model, w.slug AS workshop_slug, w.name AS workshop_name,
       coalesce((SELECT ph.thumb_key FROM asset_photos ph WHERE ph.asset_id = a.id ORDER BY ph.position, ph.id LIMIT 1), '')::text AS cover_thumb_key
FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE a.id = ANY(@ids::bigint[]);

-- name: ListCommentsByIDs :many
SELECT c.id, c.asset_id, coalesce(c.entry_id, 0)::bigint AS entry_id, c.body, c.created_at,
       a.kind AS asset_kind, a.name AS asset_name, w.slug AS workshop_slug,
       coalesce(p.handle, '')::text AS author_handle, coalesce(p.display_name, '')::text AS author_name
FROM comments c JOIN assets a ON a.id = c.asset_id JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN profiles p ON p.user_id = c.author_id
WHERE c.id = ANY(@ids::bigint[]);
