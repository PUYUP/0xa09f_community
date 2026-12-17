-- ---- posts: photos with a caption, on a profile or in a workshop ----------------------

-- name: CreatePost :one
INSERT INTO posts (author_id, workshop_id, caption) VALUES (@author_id, sqlc.narg(workshop_id), @caption)
RETURNING *;

-- name: GetPost :one
-- A post with who made it, where, and how it is liked and talked about.
SELECT p.*, coalesce(pr.handle, '')::text AS author_handle, coalesce(pr.display_name, '')::text AS author_name,
       coalesce(w.slug, '')::text AS workshop_slug, coalesce(w.name, '')::text AS workshop_name,
       coalesce(w.visibility, '')::text AS workshop_visibility,
       (SELECT count(*) FROM likes l WHERE l.content_id = p.content_id)::int AS likes,
       EXISTS (SELECT 1 FROM likes l WHERE l.content_id = p.content_id AND l.user_id = @viewer) AS liked,
       (SELECT count(*) FROM comments c WHERE c.on_content_id = p.content_id AND c.hidden_at IS NULL AND c.deleted_at IS NULL)::int AS comments
FROM posts p
JOIN profiles pr ON pr.user_id = p.author_id
LEFT JOIN workshops w ON w.id = p.workshop_id
WHERE p.id = @id AND p.content_id IN (SELECT id FROM visible_contents(@viewer::bigint));

-- name: GetPostByContent :one
SELECT * FROM posts WHERE content_id = $1;

-- name: UpdatePostCaption :one
UPDATE posts SET caption = @caption, edited_at = now() WHERE id = @id RETURNING *;

-- name: DeletePost :exec
DELETE FROM posts WHERE id = $1;

-- name: CountRecentPosts :one
-- For the rate limit: someone's posts in the last day.
SELECT count(*)::int FROM posts WHERE author_id = $1 AND created_at > now() - interval '1 day';

-- name: AddPostPhoto :exec
INSERT INTO media (content_id, role, key, thumb_key, width, height, caption, position, created_by)
VALUES (@content_id::bigint, 'photo', @key::text, @thumb_key::text, @width::int, @height::int, @caption, @position, @created_by);

-- name: ListContentPhotos :many
-- The photos on these pieces of content (a post's, in order: the first is its cover).
SELECT m.content_id::bigint AS content_id, m.id, m.key::text AS key, m.thumb_key::text AS thumb_key,
       coalesce(m.width, 0)::int AS width, coalesce(m.height, 0)::int AS height, m.caption
FROM media m
WHERE m.content_id = ANY(@content_ids::bigint[]) AND m.role = 'photo'
ORDER BY m.content_id, m.position, m.id;

-- name: ListPostFileKeys :many
-- Files to remove once a post is deleted: its photos and its comments'.
SELECT m.key::text AS key, coalesce(m.thumb_key, '')::text AS thumb_key FROM media m
WHERE m.key IS NOT NULL
  AND (m.content_id = @content_id::bigint OR m.content_id IN (SELECT c.content_id FROM comments c WHERE c.on_content_id = @content_id::bigint));

-- name: ListProfilePosts :many
-- A person's posts the viewer may see (on their profile, and in workshops),
-- newest first, with their cover and how many photos.
SELECT p.id, p.content_id, p.caption, p.created_at,
       coalesce(w.slug, '')::text AS workshop_slug, coalesce(w.name, '')::text AS workshop_name,
       coalesce((SELECT m.thumb_key FROM media m WHERE m.content_id = p.content_id AND m.role = 'photo' ORDER BY m.position, m.id LIMIT 1), '')::text AS cover_thumb_key,
       (SELECT count(*) FROM media m WHERE m.content_id = p.content_id AND m.role = 'photo')::int AS photos,
       (SELECT count(*) FROM likes l WHERE l.content_id = p.content_id)::int AS likes,
       (SELECT count(*) FROM comments c WHERE c.on_content_id = p.content_id AND c.hidden_at IS NULL AND c.deleted_at IS NULL)::int AS comments
FROM posts p
LEFT JOIN workshops w ON w.id = p.workshop_id
WHERE p.author_id = @author_id
  AND p.content_id IN (SELECT id FROM visible_contents(@viewer::bigint))
  AND (@before::bigint = 0 OR (p.created_at, p.id) < (SELECT b.created_at, b.id FROM posts b WHERE b.id = @before))
ORDER BY p.created_at DESC, p.id DESC
LIMIT @max_rows;

-- name: CountProfilePosts :one
SELECT count(*)::int FROM posts p
WHERE p.author_id = @author_id AND p.content_id IN (SELECT id FROM visible_contents(@viewer::bigint));

-- name: ListPostsByContent :many
-- Posts by their content ids (for lists: a tag's page, the Feed).
SELECT p.id, p.content_id, p.caption, p.created_at, p.author_id,
       coalesce(pr.handle, '')::text AS author_handle, coalesce(pr.display_name, '')::text AS author_name,
       coalesce(w.slug, '')::text AS workshop_slug, coalesce(w.name, '')::text AS workshop_name,
       (SELECT count(*) FROM likes l WHERE l.content_id = p.content_id)::int AS likes,
       EXISTS (SELECT 1 FROM likes l WHERE l.content_id = p.content_id AND l.user_id = @viewer) AS liked,
       (SELECT count(*) FROM comments c WHERE c.on_content_id = p.content_id AND c.hidden_at IS NULL AND c.deleted_at IS NULL)::int AS comments
FROM posts p
JOIN profiles pr ON pr.user_id = p.author_id
LEFT JOIN workshops w ON w.id = p.workshop_id
WHERE p.content_id = ANY(@ids::bigint[]);

-- name: LikeContent :exec
INSERT INTO likes (content_id, user_id) VALUES (@content_id, @user_id) ON CONFLICT DO NOTHING;

-- name: UnlikeContent :exec
DELETE FROM likes WHERE content_id = @content_id AND user_id = @user_id;

-- name: AddContentReport :exec
INSERT INTO reports (content_id, reporter_id, reason) VALUES (@content_id, @reporter_id, @reason)
ON CONFLICT (content_id, reporter_id) DO NOTHING;

-- name: ListPostWorkshops :many
-- Where one may post: the workshops one adds content to (member and up).
SELECT w.id, w.slug, w.name, w.visibility FROM workshops w
JOIN workshop_members m ON m.workshop_id = w.id AND m.user_id = $1 AND m.role IN ('owner', 'admin', 'member')
ORDER BY w.name;

-- name: ListPostPhotoRows :many
-- A post's photos as they are stored (to change them).
SELECT m.id, m.key::text AS key, coalesce(m.thumb_key, '')::text AS thumb_key FROM media m
WHERE m.content_id = @content_id::bigint AND m.role = 'photo';

-- name: UpdatePostPhoto :exec
UPDATE media SET caption = @caption, position = @position
WHERE id = @id AND content_id = @content_id::bigint AND role = 'photo';

-- name: DeletePostPhoto :exec
DELETE FROM media WHERE id = @id AND content_id = @content_id::bigint AND role = 'photo';

-- name: AddLoosePhoto :one
-- A photo processed as soon as it was uploaded, on no content yet (a post
-- being made or edited takes it on Share / Save).
INSERT INTO media (role, key, thumb_key, width, height, created_by)
VALUES ('photo', @key::text, @thumb_key::text, @width::int, @height::int, @created_by)
RETURNING id;

-- name: AttachPostPhoto :execrows
-- One of one's loose post photos goes on a post.
UPDATE media m SET content_id = @content_id::bigint, caption = @caption, position = @position, created_at = now()
WHERE m.id = @id AND m.content_id IS NULL AND m.role = 'photo' AND m.created_by = @user_id
  AND m.key LIKE 'posts/%'
  AND NOT EXISTS (SELECT 1 FROM log_draft_notes n WHERE n.photo_key = m.key);

-- name: DeleteStrayPhotos :many
-- Photos uploaded but never used (a post not shared, a tab closed), older
-- than @before: their rows go; the caller removes the files.
DELETE FROM media m
WHERE m.content_id IS NULL AND m.role = 'photo' AND m.created_at < @before::timestamptz
  AND NOT EXISTS (SELECT 1 FROM log_draft_notes n WHERE n.photo_key = m.key)
RETURNING m.key::text AS key, coalesce(m.thumb_key, '')::text AS thumb_key;

-- name: ListSitemapPosts :many
-- Posts anyone may open and search engines may list: on a profile, or in a
-- public workshop (not in a members-only one).
SELECT p.id, coalesce(p.edited_at, p.created_at)::timestamptz AS updated_at
FROM posts p LEFT JOIN workshops w ON w.id = p.workshop_id
WHERE p.content_id IN (SELECT id FROM visible_contents(0))
  AND (p.workshop_id IS NULL OR w.visibility = 'public')
ORDER BY p.id
LIMIT @max_rows OFFSET @skip_rows;

-- name: CountSitemapPosts :one
SELECT count(*)::int
FROM posts p LEFT JOIN workshops w ON w.id = p.workshop_id
WHERE p.content_id IN (SELECT id FROM visible_contents(0))
  AND (p.workshop_id IS NULL OR w.visibility = 'public');
