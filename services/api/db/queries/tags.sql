-- ---- hashtags -----------------------------------------------------------------------
-- What is seen of them follows where things live: public workshops, "a09f
-- members" ones when signed in, and one's own (never a private workshop's
-- tag to others, not even its name in suggestions).

-- name: UpsertTags :exec
INSERT INTO tags (name, label)
SELECT unnest(@names::text[]), unnest(@labels::text[])
ON CONFLICT (name) DO NOTHING;

-- name: DropTaggingsExcept :exec
-- One piece of content's tags from one source, all but these names.
DELETE FROM taggings g
WHERE g.content_id = @content_id AND g.source = @source
  AND NOT EXISTS (SELECT 1 FROM tags t WHERE t.id = g.tag_id AND t.name = ANY(@names::text[]));

-- name: AddTaggings :exec
INSERT INTO taggings (tag_id, content_id, source)
SELECT t.id, @content_id, @source FROM tags t WHERE t.name = ANY(@names::text[])
ON CONFLICT DO NOTHING;

-- name: ListContentTags :many
-- A piece of content's tags: chosen on it (manual) first, then written in it.
SELECT t.name, t.label, bool_or(g.source = 'manual')::boolean AS manual
FROM taggings g JOIN tags t ON t.id = g.tag_id
WHERE g.content_id = $1
GROUP BY t.id
ORDER BY bool_or(g.source = 'manual') DESC, t.name;

-- name: GetTag :one
SELECT * FROM tags WHERE name = $1;

-- name: ListTagged :many
-- What carries a tag, newest first (removed or hidden content and parts
-- are not listed). kind: '' or 'item', 'entry', 'comment', 'post'. before: older
-- than this.
SELECT c.id AS content_id, c.kind, c.created_at AS at
FROM contents c
WHERE c.id IN (SELECT g.content_id FROM taggings g WHERE g.tag_id = @tag_id)
  AND c.live
  AND (@kind::text = '' OR c.kind = @kind)
  AND c.created_at < @before::timestamptz
  AND c.id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text))
ORDER BY c.created_at DESC, c.id DESC
LIMIT @max_rows;

-- name: CountTagged :one
SELECT count(*) FILTER (WHERE c.kind = 'item')::int AS items,
       count(*) FILTER (WHERE c.kind = 'entry')::int AS entries,
       count(*) FILTER (WHERE c.kind = 'comment')::int AS comments,
       count(*) FILTER (WHERE c.kind = 'post')::int AS posts
FROM contents c
WHERE c.id IN (SELECT g.content_id FROM taggings g WHERE g.tag_id = @tag_id)
  AND c.live
  AND c.id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text));

-- name: SuggestTags :many
-- Tags starting with what is typed, the most used first (where the viewer may look).
SELECT t.name, t.label, count(DISTINCT g.content_id)::int AS uses
FROM tags t JOIN taggings g ON g.tag_id = t.id JOIN contents c ON c.id = g.content_id
WHERE t.name LIKE @prefix::text || '%' AND c.live
  AND c.id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text))
GROUP BY t.id
ORDER BY count(DISTINCT g.content_id) DESC, t.name
LIMIT 8;

-- name: TrendingTags :many
-- The most used tags lately (where the viewer may look).
SELECT t.name, t.label, count(DISTINCT g.content_id)::int AS uses
FROM tags t JOIN taggings g ON g.tag_id = t.id JOIN contents c ON c.id = g.content_id
WHERE g.created_at >= @since::timestamptz AND c.live
  AND c.id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text))
GROUP BY t.id
ORDER BY count(DISTINCT g.content_id) DESC, t.name
LIMIT @max_rows;

-- name: ListEntriesByContent :many
-- Logbook entries by their content ids (for lists across items: a tag's page).
SELECT e.content_id, e.id, e.body, e.status, e.created_at, e.updated_at, e.asset_id, a.kind AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.field AS asset_field, a.name AS asset_name,
       coalesce(a.status, '')::text AS asset_status, coalesce(a.outcome, '')::text AS asset_outcome, w.slug AS workshop_slug,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN profiles p ON p.user_id = e.created_by
WHERE e.content_id = ANY(@ids::bigint[]);

-- name: ListAssetsByContent :many
SELECT a.content_id, a.id, a.kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.field, a.name, coalesce(a.status, '')::text AS status, coalesce(a.outcome, '')::text AS outcome, a.brand, a.model, w.slug AS workshop_slug, w.name AS workshop_name,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key
FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE a.content_id = ANY(@ids::bigint[]);

-- name: ListCommentsByContent :many
-- (on an item or entry: asset columns; on a post: post_id)
SELECT c.content_id, c.id, coalesce(t.asset_id, 0)::bigint AS asset_id, coalesce(t.entry_id, 0)::bigint AS entry_id,
       coalesce(t.post_id, 0)::bigint AS post_id, c.body, c.created_at,
       coalesce(a.kind, '')::text AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, coalesce(a.name, '')::text AS asset_name, coalesce(w.slug, '')::text AS workshop_slug,
       coalesce(p.handle, '')::text AS author_handle, coalesce(p.display_name, '')::text AS author_name
FROM comments c JOIN threads t ON t.content_id = c.on_content_id
LEFT JOIN assets a ON a.id = t.asset_id LEFT JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN profiles p ON p.user_id = c.author_id
WHERE c.content_id = ANY(@ids::bigint[]);
