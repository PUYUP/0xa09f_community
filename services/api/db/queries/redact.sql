-- Hiding parts of a photo (internal/httpapi/redact.go).

-- name: PhotoToRedact :one
-- A photo and what it is on: an item, a logbook entry, a note not posted
-- yet, a post, or nothing so far (made_by has just uploaded it for a post).
SELECT m.id, m.key::text AS key, m.thumb_key::text AS thumb_key, m.caption, m.scene, coalesce(m.created_by, 0)::bigint AS made_by,
       (m.content_id IS NULL AND n.id IS NULL)::boolean AS loose,
       coalesce(a.id, 0)::bigint AS item, coalesce(e.id, 0)::bigint AS entry, coalesce(e.asset_id, 0)::bigint AS entry_item,
       coalesce(n.id, 0)::bigint AS note, coalesce(p.author_id, 0)::bigint AS post_author
FROM media m
LEFT JOIN assets a ON a.content_id = m.content_id
LEFT JOIN asset_log_entries e ON e.content_id = m.content_id
LEFT JOIN log_draft_notes n ON n.photo_key = m.key
LEFT JOIN posts p ON p.content_id = m.content_id
WHERE m.id = @id AND m.role = 'photo';

-- name: ReplacePhotoFiles :execrows
-- Only if nobody replaced it meanwhile. A drawing's scene held the picture
-- it was drawn on, so it is a plain photo from now on.
UPDATE media SET key = @key::text, thumb_key = @thumb_key::text, width = @width::int, height = @height::int, scene = false
WHERE id = @id AND key = @old_key::text;
