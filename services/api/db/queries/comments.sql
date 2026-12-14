-- ---- comments (logbook entries, item discussions) ---------------------------------

-- name: ListThreadComments :many
-- Every comment of one thread (an entry's, or an item's discussion when
-- entry_id is 0), oldest first, with its author, likes and whether the
-- viewer liked it. The handler builds the two-level tree.
SELECT c.id, c.parent_id, c.author_id, c.body, c.helped_at, c.pinned_at, c.hidden_at, c.deleted_at, c.edited_at, c.created_at,
       coalesce(p.handle, '')::text AS author_handle, coalesce(p.display_name, '')::text AS author_name,
       (SELECT count(*) FROM likes l WHERE l.content_id = c.content_id)::int AS likes,
       EXISTS (SELECT 1 FROM likes l WHERE l.content_id = c.content_id AND l.user_id = @viewer) AS liked
FROM comments c LEFT JOIN profiles p ON p.user_id = c.author_id
WHERE c.asset_id = @asset_id AND ((@entry_id::bigint = 0 AND c.entry_id IS NULL) OR c.entry_id = @entry_id)
ORDER BY c.created_at, c.id
LIMIT 1000;

-- name: GetComment :one
SELECT * FROM comments WHERE id = $1;

-- name: AddComment :one
INSERT INTO comments (asset_id, entry_id, parent_id, author_id, body)
VALUES (@asset_id, @entry_id, @parent_id, @author_id, @body)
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
WHERE asset_id = @asset_id AND ((@entry_id::bigint = 0 AND entry_id IS NULL) OR entry_id = @entry_id) AND pinned_at IS NOT NULL;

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
       (SELECT count(*) FROM comments c WHERE c.entry_id = e.id AND c.hidden_at IS NULL AND c.deleted_at IS NULL)::int AS comments,
       (SELECT count(*) FROM likes l WHERE l.content_id = e.content_id)::int AS likes,
       EXISTS (SELECT 1 FROM likes l WHERE l.content_id = e.content_id AND l.user_id = @viewer) AS liked
FROM asset_log_entries e WHERE e.id = ANY(@entry_ids::bigint[]);

-- name: EntryTopComments :many
-- The comment to show under each entry in a list: pinned, then helped, then
-- the most liked, then the first (top-level, visible ones only).
SELECT DISTINCT ON (c.entry_id) c.entry_id, c.id, c.body, c.created_at, c.helped_at, c.pinned_at,
       coalesce(p.handle, '')::text AS author_handle, coalesce(p.display_name, '')::text AS author_name
FROM comments c LEFT JOIN profiles p ON p.user_id = c.author_id
WHERE c.entry_id = ANY(@entry_ids::bigint[]) AND c.parent_id IS NULL AND c.hidden_at IS NULL AND c.deleted_at IS NULL
ORDER BY c.entry_id, (c.pinned_at IS NOT NULL) DESC, (c.helped_at IS NOT NULL) DESC,
         (SELECT count(*) FROM likes l WHERE l.content_id = c.content_id) DESC, c.created_at, c.id;

-- name: DiscussionCount :one
SELECT count(*)::int FROM comments WHERE asset_id = $1 AND entry_id IS NULL AND hidden_at IS NULL AND deleted_at IS NULL;

-- name: ProfilesByHandles :many
-- @mentions: the people named in a comment.
SELECT user_id, handle FROM profiles WHERE handle = ANY(@handles::text[]);

-- name: ThreadParticipants :many
-- Who wrote in one top-level comment's thread (it and its replies).
SELECT DISTINCT author_id::bigint AS user_id FROM comments
WHERE (id = @root_id OR parent_id = @root_id) AND author_id IS NOT NULL AND deleted_at IS NULL;

-- name: IsThreadMuted :one
SELECT EXISTS (SELECT 1 FROM comment_mutes WHERE user_id = $1 AND asset_id = $2 AND entry_id = $3)::boolean;

-- name: MuteThread :exec
INSERT INTO comment_mutes (user_id, asset_id, entry_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: UnmuteThread :exec
DELETE FROM comment_mutes WHERE user_id = $1 AND asset_id = $2 AND entry_id = $3;

-- ---- photos in comments -----------------------------------------------------------

-- name: AddCommentPhoto :exec
INSERT INTO comment_photos (comment_id, asset_id, key, thumb_key, width, height)
VALUES (@comment_id, @asset_id, @key, @thumb_key, @width, @height);

-- name: ListThreadPhotos :many
-- The photos of one thread's comments (entry_id 0: the item's discussion).
SELECT p.id, p.comment_id, p.key, p.thumb_key, p.width, p.height
FROM comment_photos p JOIN comments c ON c.id = p.comment_id
WHERE c.asset_id = @asset_id AND ((@entry_id::bigint = 0 AND c.entry_id IS NULL) OR c.entry_id = @entry_id)
ORDER BY p.comment_id, p.id;

-- name: DeleteCommentPhotos :many
DELETE FROM comment_photos WHERE comment_id = $1 RETURNING key, thumb_key;

-- name: ListCommentPhotoKeysOfAsset :many
SELECT key, thumb_key FROM comment_photos WHERE asset_id = $1;

-- name: ListCommentPhotoKeysOfEntry :many
SELECT p.key, p.thumb_key FROM comment_photos p JOIN comments c ON c.id = p.comment_id WHERE c.entry_id = $1;
