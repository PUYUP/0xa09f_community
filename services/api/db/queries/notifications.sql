-- name: UpsertNotification :one
-- bp_notifications_add_notification. An unread duplicate is refreshed
-- instead of repeated (latest actor, data and time win).
INSERT INTO notifications (recipient_id, kind, actor_id, item_id, secondary_item_id, data)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (recipient_id, kind, item_id, secondary_item_id) WHERE read_at IS NULL
DO UPDATE SET actor_id = EXCLUDED.actor_id, data = EXCLUDED.data, created_at = now()
RETURNING id, (xmax = 0)::boolean AS inserted;

-- name: ListNotifications :many
SELECT n.id, n.kind, n.item_id, n.secondary_item_id, n.data, n.created_at, n.read_at,
       n.actor_id, COALESCE(a.display_name, '') AS actor_name, COALESCE(a.handle, '') AS actor_handle
FROM notifications n
LEFT JOIN profiles a ON a.user_id = n.actor_id
WHERE n.recipient_id = @recipient_id
  AND (NOT @unread_only::boolean OR n.read_at IS NULL)
  -- older than the last one already shown (0: from the newest)
  AND (@before::bigint = 0 OR (n.created_at, n.id) < (SELECT b.created_at, b.id FROM notifications b WHERE b.id = @before AND b.recipient_id = @recipient_id))
ORDER BY n.created_at DESC, n.id DESC
LIMIT @max_rows;

-- name: CountUnreadNotifications :one
-- The bell counts lines as the list shows them: unread rows of a groupable
-- kind about the same item are one line ("Budi and 4 others liked...").
SELECT count(DISTINCT CASE WHEN kind = ANY(@groupable::text[]) THEN kind || ':' || item_id ELSE '#' || id END)::int
FROM notifications WHERE recipient_id = @recipient_id AND read_at IS NULL;

-- name: NotificationExists :one
-- Whether someone was ever told this (read or not): a like taken back and
-- given again does not notify twice.
SELECT EXISTS (SELECT 1 FROM notifications
               WHERE recipient_id = @recipient_id AND kind = @kind AND item_id = @item_id AND secondary_item_id = @secondary_item_id);

-- name: DeleteUnreadNotification :exec
-- A like taken back before it was seen: its notification goes too.
DELETE FROM notifications
WHERE kind = @kind AND item_id = @item_id AND secondary_item_id = @secondary_item_id AND read_at IS NULL;

-- name: DeleteUnreadNotificationOf :exec
-- The same for a notification about no item (someone follows you).
DELETE FROM notifications
WHERE recipient_id = @recipient_id AND kind = @kind AND secondary_item_id = @secondary_item_id AND read_at IS NULL;

-- name: MarkNotificationsRead :execrows
UPDATE notifications SET read_at = now()
WHERE recipient_id = @recipient_id AND id = ANY(@ids::bigint[]) AND read_at IS NULL;

-- name: MarkNotificationsUnread :execrows
-- Skips a row whose unread twin already exists (the duplicate rule).
UPDATE notifications n SET read_at = NULL
WHERE n.recipient_id = @recipient_id AND n.id = ANY(@ids::bigint[]) AND n.read_at IS NOT NULL
  AND NOT EXISTS (
      SELECT 1 FROM notifications u
      WHERE u.recipient_id = n.recipient_id AND u.kind = n.kind AND u.item_id = n.item_id
        AND u.secondary_item_id = n.secondary_item_id AND u.read_at IS NULL
  );

-- name: DeleteNotifications :execrows
DELETE FROM notifications WHERE recipient_id = @recipient_id AND id = ANY(@ids::bigint[]);

-- name: MarkAllNotificationsRead :execrows
UPDATE notifications SET read_at = now() WHERE recipient_id = $1 AND read_at IS NULL;

-- name: MarkNotificationsReadByItem :execrows
-- bp_notifications_mark_notifications_by_item_id: opening an item clears
-- the caller's notifications about it.
UPDATE notifications SET read_at = now()
WHERE recipient_id = @recipient_id AND item_id = @item_id AND kind = ANY(@kinds::text[]) AND read_at IS NULL;

-- name: MarkNotificationsReadBySecondary :execrows
UPDATE notifications SET read_at = now()
WHERE recipient_id = @recipient_id AND kind = @kind AND secondary_item_id = @secondary_item_id AND read_at IS NULL;

-- name: DeleteNotificationsBySecondary :execrows
-- bp_notifications_delete_all_notifications_by_type: e.g. a cancelled
-- invitation removes the invitee's notification about it.
DELETE FROM notifications WHERE kind = @kind AND secondary_item_id = @secondary_item_id;

-- ---- preferences ------------------------------------------------------------

-- name: GetNotificationPreference :one
SELECT enabled FROM notification_preferences WHERE user_id = $1 AND kind = $2 AND channel = $3;

-- name: ListNotificationPreferences :many
SELECT kind, channel, enabled FROM notification_preferences WHERE user_id = $1;

-- name: SetNotificationPreference :exec
INSERT INTO notification_preferences (user_id, kind, channel, enabled)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, kind, channel) DO UPDATE SET enabled = EXCLUDED.enabled;

-- name: TakeEmailSlot :one
-- send_now: no email for this conversation in the last 15 minutes (this one
-- goes now). Else it is counted; pending = 1 means the first one held.
INSERT INTO email_throttle (recipient_id, thread_key) VALUES ($1, $2)
ON CONFLICT (recipient_id, thread_key) DO UPDATE SET
    pending = CASE WHEN email_throttle.sent_at < now() - interval '15 minutes' THEN 0 ELSE email_throttle.pending + 1 END,
    sent_at = CASE WHEN email_throttle.sent_at < now() - interval '15 minutes' THEN now() ELSE email_throttle.sent_at END
RETURNING (pending = 0)::boolean AS send_now, pending, sent_at;
