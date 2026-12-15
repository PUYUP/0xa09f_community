-- name: FindConversation :one
SELECT * FROM conversations WHERE user_low = @user_low AND user_high = @user_high;

-- name: CreateConversation :one
-- ON CONFLICT: two first messages at the same time end in one conversation.
INSERT INTO conversations (user_low, user_high, started_by)
VALUES (@user_low, @user_high, @started_by)
ON CONFLICT (user_low, user_high) DO UPDATE SET user_low = EXCLUDED.user_low
RETURNING *;

-- name: AddConversationMember :exec
INSERT INTO conversation_members (conversation_id, user_id) VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: CountConversationsStartedSince :one
SELECT count(*)::int FROM conversations WHERE started_by = @started_by AND created_at > @since;

-- name: InsertMessage :one
INSERT INTO messages (conversation_id, sender_id, body, service_id)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: TouchConversation :exec
UPDATE conversations SET last_message_at = now() WHERE id = $1;

-- name: GetMyConversation :one
-- A conversation the caller is in, with the other person (NULL fields: their
-- account is gone).
SELECT c.id, c.user_low, c.user_high, m.last_read_id,
       p.user_id AS other_id, p.handle AS other_handle, p.display_name AS other_name
FROM conversations c
JOIN conversation_members m ON m.conversation_id = c.id AND m.user_id = @user_id
LEFT JOIN profiles p ON p.user_id = CASE WHEN c.user_low = @user_id THEN c.user_high ELSE c.user_low END
WHERE c.id = @id;

-- name: ListMyConversations :many
-- Newest first, each with its last message and whether the caller has not
-- read something the other person sent.
SELECT c.id, c.last_message_at,
       p.user_id AS other_id, p.handle AS other_handle, p.display_name AS other_name,
       last.body AS last_body, last.sender_id AS last_sender_id,
       EXISTS (SELECT 1 FROM messages u WHERE u.conversation_id = c.id AND u.id > m.last_read_id AND u.sender_id <> @user_id)::boolean AS unread
FROM conversation_members m
JOIN conversations c ON c.id = m.conversation_id
LEFT JOIN profiles p ON p.user_id = CASE WHEN c.user_low = @user_id THEN c.user_high ELSE c.user_low END
JOIN LATERAL (SELECT body, sender_id FROM messages x WHERE x.conversation_id = c.id ORDER BY x.id DESC LIMIT 1) last ON true
WHERE m.user_id = @user_id
  AND (@before::bigint = 0 OR (c.last_message_at, c.id) < (SELECT b.last_message_at, b.id FROM conversations b WHERE b.id = @before))
ORDER BY c.last_message_at DESC, c.id DESC
LIMIT @max_rows;

-- name: ListMessages :many
-- Newest first (the page shows them oldest first), older than @before (0: newest).
SELECT x.id, x.sender_id, x.body, x.created_at,
       s.id AS service_id, s.name AS service_name, s.category AS service_category,
       w.slug AS service_workshop_slug, w.name AS service_workshop_name
FROM messages x
LEFT JOIN workshop_services s ON s.id = x.service_id
LEFT JOIN workshops w ON w.id = s.workshop_id
WHERE x.conversation_id = @conversation_id AND (@before::bigint = 0 OR x.id < @before)
ORDER BY x.id DESC
LIMIT @max_rows;

-- name: MarkConversationRead :exec
UPDATE conversation_members SET last_read_id = greatest(last_read_id, @last_read_id)
WHERE conversation_id = @conversation_id AND user_id = @user_id;

-- name: CountUnreadConversations :one
-- The Messages icon counts conversations with something new.
SELECT count(*)::int FROM conversation_members m
WHERE m.user_id = $1
  AND EXISTS (SELECT 1 FROM messages u WHERE u.conversation_id = m.conversation_id AND u.id > m.last_read_id AND u.sender_id <> $1);

-- name: IsBlocked :one
SELECT EXISTS (SELECT 1 FROM message_blocks WHERE blocker_id = @blocker_id AND blocked_id = @blocked_id);

-- name: BlockPerson :exec
INSERT INTO message_blocks (blocker_id, blocked_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: UnblockPerson :exec
DELETE FROM message_blocks WHERE blocker_id = $1 AND blocked_id = $2;
