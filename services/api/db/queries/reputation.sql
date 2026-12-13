-- ---- reputation: what a person did, counted where the viewer may look ---------------
-- Only content in workshops the viewer may see counts (public ones, "a09f
-- members" ones when signed in, and their own), so a private workshop's
-- work never shows through someone's numbers.

-- name: ProfileStats :one
WITH vis AS (
    SELECT w.id FROM workshops w
    WHERE w.visibility = 'public' OR (@viewer::bigint <> 0 AND w.visibility = 'members')
       OR EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = w.id AND m.user_id = @viewer)
)
SELECT
    (SELECT count(DISTINCT e.asset_id) FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
     WHERE e.created_by = @user_id AND a.kind = 'device' AND e.status = 'done' AND a.workshop_id IN (SELECT id FROM vis))::int AS repairs_done,
    (SELECT count(DISTINCT e.asset_id) FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
     WHERE e.created_by = @user_id AND a.kind = 'project' AND e.status = 'working' AND a.workshop_id IN (SELECT id FROM vis))::int AS projects_working,
    (SELECT count(*) FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
     WHERE e.created_by = @user_id AND a.kind IN ('device', 'tool', 'project') AND a.workshop_id IN (SELECT id FROM vis))::int AS entries,
    (SELECT count(*) FROM comments c JOIN assets a ON a.id = c.asset_id
     WHERE c.author_id = @user_id AND c.deleted_at IS NULL AND c.hidden_at IS NULL AND a.workshop_id IN (SELECT id FROM vis))::int AS comments,
    (SELECT count(*) FROM comments c JOIN assets a ON a.id = c.asset_id
     WHERE c.author_id = @user_id AND c.helped_at IS NOT NULL AND c.deleted_at IS NULL AND c.hidden_at IS NULL
       AND (c.helped_by IS NULL OR c.helped_by <> @user_id) AND a.workshop_id IN (SELECT id FROM vis))::int AS helped,
    (SELECT count(*) FROM help_requests h JOIN comments c ON c.id = h.helped_comment_id JOIN assets a ON a.id = h.asset_id
     WHERE c.author_id = @user_id AND h.outcome = 'solved' AND (h.asked_by IS NULL OR h.asked_by <> @user_id)
       AND a.workshop_id IN (SELECT id FROM vis))::int AS help_solved,
    ((SELECT count(*) FROM entry_likes l JOIN asset_log_entries e ON e.id = l.entry_id JOIN assets a ON a.id = e.asset_id
      WHERE e.created_by = @user_id AND l.user_id <> @user_id AND a.workshop_id IN (SELECT id FROM vis))
   + (SELECT count(*) FROM comment_likes l JOIN comments c ON c.id = l.comment_id JOIN assets a ON a.id = c.asset_id
      WHERE c.author_id = @user_id AND l.user_id <> @user_id AND c.deleted_at IS NULL AND c.hidden_at IS NULL
        AND a.workshop_id IN (SELECT id FROM vis)))::int AS likes_received;

-- name: HelpedCounts :many
-- For the people in a thread: how many of their answers helped others
-- (in workshops the viewer may see).
SELECT c.author_id::bigint AS user_id, count(*)::int AS helped
FROM comments c JOIN assets a ON a.id = c.asset_id JOIN workshops w ON w.id = a.workshop_id
WHERE c.author_id = ANY(@user_ids::bigint[]) AND c.helped_at IS NOT NULL AND c.deleted_at IS NULL AND c.hidden_at IS NULL
  AND (c.helped_by IS NULL OR c.helped_by <> c.author_id)
  AND (w.visibility = 'public' OR (@viewer::bigint <> 0 AND w.visibility = 'members')
       OR EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = w.id AND m.user_id = @viewer))
GROUP BY c.author_id;
