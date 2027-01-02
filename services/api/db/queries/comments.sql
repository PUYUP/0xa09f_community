-- ---- comments (logbook entries, item discussions) ---------------------------------

-- name: ListThreadComments :many
-- Every comment of one thread (the content it is on: an item's discussion,
-- an entry), oldest first, with its author, likes and whether the
-- viewer liked it. The handler builds the two-level tree.
SELECT c.id, c.parent_id, c.author_id, c.body, c.helped_at, c.pinned_at, c.hidden_at, c.deleted_at, c.edited_at, c.created_at,
       coalesce(p.handle, '')::text AS author_handle, coalesce(p.display_name, '')::text AS author_name,
       (SELECT count(*) FROM likes l WHERE l.content_id = c.content_id)::int AS likes,
       EXISTS (SELECT 1 FROM likes l WHERE l.content_id = c.content_id AND l.user_id = @viewer) AS liked
FROM comments c LEFT JOIN profiles p ON p.user_id = c.author_id
WHERE c.on_content_id = @thread
ORDER BY c.created_at, c.id
LIMIT 1000;

-- name: GetComment :one
-- A comment, and the item (and entry), or the post, its thread is on.
SELECT c.*, coalesce(t.asset_id, 0)::bigint AS asset_id, coalesce(t.entry_id, 0)::bigint AS entry_id,
       coalesce(t.post_id, 0)::bigint AS post_id
FROM comments c LEFT JOIN threads t ON t.content_id = c.on_content_id
WHERE c.id = $1;

-- name: AddComment :one
INSERT INTO comments (on_content_id, parent_id, author_id, body)
VALUES (@thread, @parent_id, @author_id, @body)
RETURNING *;

-- name: EditComment :one
UPDATE comments SET body = @body, edited_at = now() WHERE id = @id AND deleted_at IS NULL RETURNING *;

-- name: CountReplies :one
SELECT count(*)::int FROM comments WHERE parent_id = $1;

-- name: DeleteCommentRow :exec
DELETE FROM comments WHERE id = $1;

-- name: BlankComment :exec
-- Deleted by its author while it has replies: the text goes, the thread stays.
UPDATE comments SET body = '', deleted_at = now(), pinned_at = NULL, helped_at = NULL WHERE id = $1;

-- name: SetCommentHidden :exec
UPDATE comments SET hidden_at = CASE WHEN @hide::boolean THEN now() END,
                    hidden_by = CASE WHEN @hide::boolean THEN @by::bigint END
WHERE id = @id;

-- name: SetCommentHelped :exec
UPDATE comments SET helped_at = CASE WHEN @helped::boolean THEN now() END,
                    helped_by = CASE WHEN @helped::boolean THEN @by::bigint END
WHERE id = @id;

-- name: UnpinThread :exec
-- One pinned comment per thread.
UPDATE comments SET pinned_at = NULL
WHERE on_content_id = @thread AND pinned_at IS NOT NULL;

-- name: PinComment :exec
UPDATE comments SET pinned_at = now() WHERE id = $1;

-- name: LikeComment :exec
INSERT INTO likes (content_id, user_id) SELECT c.content_id, @user_id FROM comments c WHERE c.id = @comment_id ON CONFLICT DO NOTHING;

-- name: UnlikeComment :exec
DELETE FROM likes WHERE content_id = (SELECT content_id FROM comments WHERE id = @comment_id) AND user_id = @user_id;

-- name: LikeEntry :exec
INSERT INTO likes (content_id, user_id) SELECT e.content_id, @user_id FROM asset_log_entries e WHERE e.id = @entry_id ON CONFLICT DO NOTHING;

-- name: UnlikeEntry :exec
DELETE FROM likes WHERE content_id = (SELECT content_id FROM asset_log_entries WHERE id = @entry_id) AND user_id = @user_id;

-- name: CountRecentComments :one
-- For the rate limit: someone's comments in the last hour.
SELECT count(*)::int FROM comments WHERE author_id = $1 AND created_at > now() - interval '1 hour';

-- name: AddCommentReport :exec
INSERT INTO reports (content_id, reporter_id, reason)
SELECT c.content_id, @reporter_id, @reason FROM comments c WHERE c.id = @comment_id
ON CONFLICT (content_id, reporter_id) DO NOTHING;

-- name: EntryCommentStats :many
-- For logbook entries shown in lists: their comments (visible ones), likes,
-- whether the viewer liked them.
SELECT e.id AS entry_id,
       (SELECT count(*) FROM comments c WHERE c.on_content_id = e.content_id AND c.hidden_at IS NULL AND c.deleted_at IS NULL)::int AS comments,
       (SELECT count(*) FROM likes l WHERE l.content_id = e.content_id)::int AS likes,
       EXISTS (SELECT 1 FROM likes l WHERE l.content_id = e.content_id AND l.user_id = @viewer) AS liked
FROM asset_log_entries e WHERE e.id = ANY(@entry_ids::bigint[]);

-- name: EntryTopComments :many
-- The comment to show under each entry in a list: pinned, then helped, then
-- the most liked, then the first (top-level, visible ones only).
SELECT DISTINCT ON (e.id) e.id AS entry_id, c.id, c.body, c.created_at, c.helped_at, c.pinned_at,
       coalesce(p.handle, '')::text AS author_handle, coalesce(p.display_name, '')::text AS author_name
FROM asset_log_entries e JOIN comments c ON c.on_content_id = e.content_id LEFT JOIN profiles p ON p.user_id = c.author_id
WHERE e.id = ANY(@entry_ids::bigint[]) AND c.parent_id IS NULL AND c.hidden_at IS NULL AND c.deleted_at IS NULL
ORDER BY e.id, (c.pinned_at IS NOT NULL) DESC, (c.helped_at IS NOT NULL) DESC,
         (SELECT count(*) FROM likes l WHERE l.content_id = c.content_id) DESC, c.created_at, c.id;

-- name: DiscussionCount :one
SELECT count(*)::int FROM comments WHERE on_content_id = @thread AND hidden_at IS NULL AND deleted_at IS NULL;

-- name: ProfilesByHandles :many
-- @mentions: the people named in a comment.
SELECT user_id, handle FROM profiles WHERE handle = ANY(@handles::text[]);

-- name: ThreadParticipants :many
-- Who wrote in one top-level comment's thread (it and its replies).
SELECT DISTINCT author_id::bigint AS user_id FROM comments
WHERE (id = @root_id OR parent_id = @root_id) AND author_id IS NOT NULL AND deleted_at IS NULL;

-- name: IsThreadMuted :one
SELECT EXISTS (SELECT 1 FROM comment_mutes WHERE user_id = @user_id AND content_id = @thread)::boolean;

-- name: MuteThread :exec
INSERT INTO comment_mutes (user_id, content_id) VALUES (@user_id, @thread) ON CONFLICT DO NOTHING;

-- name: UnmuteThread :exec
DELETE FROM comment_mutes WHERE user_id = @user_id AND content_id = @thread;

-- ---- photos in comments -----------------------------------------------------------

-- name: AddCommentPhoto :exec
INSERT INTO media (content_id, role, key, thumb_key, width, height, created_by)
SELECT c.content_id, 'photo', @key::text, @thumb_key::text, @width::int, @height::int, c.author_id FROM comments c WHERE c.id = @comment_id;

-- name: ListThreadPhotos :many
-- The photos of one thread's comments.
SELECT p.id, c.id AS comment_id, p.key::text AS key, p.thumb_key::text AS thumb_key, coalesce(p.width, 0)::int AS width, coalesce(p.height, 0)::int AS height
FROM media p JOIN comments c ON c.content_id = p.content_id
WHERE c.on_content_id = @thread AND p.role = 'photo'
ORDER BY c.id, p.id;

-- name: DeleteCommentPhotos :many
DELETE FROM media m USING comments c WHERE c.id = $1 AND m.content_id = c.content_id AND m.role = 'photo'
RETURNING m.key::text AS key, m.thumb_key::text AS thumb_key;

-- name: ListCommentPhotoKeysOfAsset :many
-- (on the item's discussion and on its entries)
SELECT p.key::text AS key, p.thumb_key::text AS thumb_key
FROM media p JOIN comments c ON c.content_id = p.content_id JOIN threads t ON t.content_id = c.on_content_id
WHERE t.asset_id = $1 AND p.role = 'photo';

-- name: ListCommentPhotoKeysOfEntry :many
SELECT p.key::text AS key, p.thumb_key::text AS thumb_key FROM media p JOIN comments c ON c.content_id = p.content_id
JOIN asset_log_entries e ON e.content_id = c.on_content_id WHERE e.id = $1 AND p.role = 'photo';

-- name: CanSee :one
-- Whether someone may look at a piece of content (an item, entry, comment or post).
SELECT can_see(@viewer::bigint, @content::bigint)::boolean;
