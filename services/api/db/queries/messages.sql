-- Conversations are 'person' (two people) or 'workshop' (an asker and the
-- workshop's owner and admins). Who may read one: visible_conversations().
-- conversation_members holds each reader's state (what they read or hid);
-- for two-person conversations it is also who is in it.

-- name: FindConversation :one
SELECT * FROM conversations WHERE kind = 'person' AND user_low = @user_low::bigint AND user_high = @user_high::bigint;

-- name: CreateConversation :one
-- ON CONFLICT: two first messages at the same time end in one conversation.
INSERT INTO conversations (kind, user_low, user_high, started_by)
VALUES ('person', @user_low::bigint, @user_high::bigint, @started_by)
ON CONFLICT (user_low, user_high) DO UPDATE SET user_low = EXCLUDED.user_low
RETURNING *;

-- name: FindWorkshopConversation :one
SELECT * FROM conversations WHERE kind = 'workshop' AND workshop_id = @workshop_id::bigint AND asker_id = @asker_id::bigint;

-- name: CreateWorkshopConversation :one
INSERT INTO conversations (kind, workshop_id, asker_id, started_by)
VALUES ('workshop', @workshop_id::bigint, @asker_id::bigint, @asker_id::bigint)
ON CONFLICT (workshop_id, asker_id) WHERE kind = 'workshop' DO UPDATE SET kind = EXCLUDED.kind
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

-- name: GetConversation :one
-- A conversation the viewer may read. other_*: the other person (two-person),
-- or the asker when the viewer answers for the workshop; NULL for the asker
-- (they talk to the workshop) or when that account is gone.
SELECT c.id, c.kind, coalesce(m.last_read_id, 0)::bigint AS last_read_id,
       c.workshop_id, w.slug AS workshop_slug, w.name AS workshop_name, w.logo_key AS workshop_logo_key,
       c.asker_id,
       p.user_id AS other_id, p.handle AS other_handle, p.display_name AS other_name
FROM conversations c
LEFT JOIN conversation_members m ON m.conversation_id = c.id AND m.user_id = @viewer::bigint
LEFT JOIN workshops w ON w.id = c.workshop_id
LEFT JOIN profiles p ON p.user_id = CASE
    WHEN c.kind = 'person' THEN CASE WHEN c.user_low = @viewer::bigint THEN c.user_high ELSE c.user_low END
    WHEN c.asker_id = @viewer::bigint THEN NULL
    ELSE c.asker_id END
WHERE c.id = @id AND c.id IN (SELECT v.id FROM visible_conversations(@viewer::bigint) v);

-- name: ListMyConversations :many
-- Newest first, each with its last message and whether the viewer has not
-- read something from the other side. Hidden ones come back with a newer
-- message.
SELECT c.id, c.kind, c.last_message_at, c.asker_id,
       w.slug AS workshop_slug, w.name AS workshop_name, w.logo_key AS workshop_logo_key,
       p.user_id AS other_id, p.handle AS other_handle, p.display_name AS other_name,
       last.body AS last_body, last.sender_id AS last_sender_id,
       EXISTS (SELECT 1 FROM messages u
               WHERE u.conversation_id = c.id AND u.id > coalesce(m.last_read_id, 0) AND u.sender_id <> @viewer::bigint
                 AND (c.kind = 'person' OR c.asker_id = @viewer::bigint OR u.sender_id = c.asker_id))::boolean AS unread
FROM conversations c
LEFT JOIN conversation_members m ON m.conversation_id = c.id AND m.user_id = @viewer::bigint
LEFT JOIN workshops w ON w.id = c.workshop_id
LEFT JOIN profiles p ON p.user_id = CASE
    WHEN c.kind = 'person' THEN CASE WHEN c.user_low = @viewer::bigint THEN c.user_high ELSE c.user_low END
    WHEN c.asker_id = @viewer::bigint THEN NULL
    ELSE c.asker_id END
JOIN LATERAL (SELECT x.id, x.body, x.sender_id FROM messages x WHERE x.conversation_id = c.id ORDER BY x.id DESC LIMIT 1) last ON true
WHERE c.id IN (SELECT v.id FROM visible_conversations(@viewer::bigint) v)
  AND last.id > coalesce(m.hidden_until_id, 0)
  AND (@before::bigint = 0 OR (c.last_message_at, c.id) < (SELECT b.last_message_at, b.id FROM conversations b WHERE b.id = @before::bigint))
ORDER BY c.last_message_at DESC, c.id DESC
LIMIT @max_rows;

-- name: ListMessages :many
-- Newest first (the page shows them oldest first), older than @before (0: newest).
SELECT x.id, x.sender_id, x.body, x.created_at,
       sp.handle AS sender_handle, sp.display_name AS sender_name,
       s.id AS service_id, s.name AS service_name, s.category AS service_category,
       w.slug AS service_workshop_slug, w.name AS service_workshop_name
FROM messages x
LEFT JOIN profiles sp ON sp.user_id = x.sender_id
LEFT JOIN workshop_services s ON s.id = x.service_id
LEFT JOIN workshops w ON w.id = s.workshop_id
WHERE x.conversation_id = @conversation_id AND (@before::bigint = 0 OR x.id < @before)
ORDER BY x.id DESC
LIMIT @max_rows;

-- name: MarkConversationRead :exec
INSERT INTO conversation_members (conversation_id, user_id, last_read_id)
VALUES (@conversation_id, @user_id, @last_read_id)
ON CONFLICT (conversation_id, user_id) DO UPDATE
SET last_read_id = greatest(conversation_members.last_read_id, EXCLUDED.last_read_id);

-- name: HideConversation :exec
-- Hidden (and read) up to its newest message.
INSERT INTO conversation_members (conversation_id, user_id, last_read_id, hidden_until_id)
SELECT @conversation_id, @user_id, max(x.id), max(x.id) FROM messages x WHERE x.conversation_id = @conversation_id
ON CONFLICT (conversation_id, user_id) DO UPDATE
SET hidden_until_id = EXCLUDED.hidden_until_id,
    last_read_id = greatest(conversation_members.last_read_id, EXCLUDED.last_read_id);

-- name: CountUnreadConversations :one
-- The Messages icon counts conversations with something new from the other side.
SELECT count(*)::int FROM conversations c
LEFT JOIN conversation_members m ON m.conversation_id = c.id AND m.user_id = @viewer::bigint
WHERE c.id IN (SELECT v.id FROM visible_conversations(@viewer::bigint) v)
  AND EXISTS (SELECT 1 FROM messages u
              WHERE u.conversation_id = c.id AND u.id > coalesce(m.last_read_id, 0) AND u.sender_id <> @viewer::bigint
                AND (c.kind = 'person' OR c.asker_id = @viewer::bigint OR u.sender_id = c.asker_id));

-- name: WorkshopStaff :many
-- Who answers for a workshop: its owner and admins.
SELECT user_id FROM workshop_members WHERE workshop_id = $1 AND role IN ('owner', 'admin') ORDER BY user_id;

-- name: IsBlocked :one
SELECT EXISTS (SELECT 1 FROM message_blocks WHERE blocker_id = @blocker_id AND blocked_id = @blocked_id);

-- name: BlockPerson :exec
INSERT INTO message_blocks (blocker_id, blocked_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: UnblockPerson :exec
DELETE FROM message_blocks WHERE blocker_id = $1 AND blocked_id = $2;

-- name: IsWorkshopBlocked :one
-- by_workshop: the workshop takes no questions from the person; else the
-- person takes no messages from the workshop.
SELECT EXISTS (SELECT 1 FROM workshop_message_blocks WHERE workshop_id = @workshop_id AND user_id = @user_id AND by_workshop = @by_workshop);

-- name: BlockWorkshopPair :exec
INSERT INTO workshop_message_blocks (workshop_id, user_id, by_workshop) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: UnblockWorkshopPair :exec
DELETE FROM workshop_message_blocks WHERE workshop_id = $1 AND user_id = $2 AND by_workshop = $3;

-- name: GetMessage :one
SELECT * FROM messages WHERE id = $1;

-- name: AddMessageReport :exec
INSERT INTO message_reports (message_id, reporter_id, reason) VALUES ($1, $2, $3)
ON CONFLICT (message_id, reporter_id) DO NOTHING;
