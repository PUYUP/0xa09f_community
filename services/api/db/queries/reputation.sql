-- ---- reputation: what a person did, counted where the viewer may look ---------------
-- Only content in workshops the viewer may see counts (public ones, "a09f
-- members" ones when signed in, and their own), so a private workshop's
-- work never shows through someone's numbers. A repair counts once it is
-- recorded as fixed: "done" alone does not say that it worked.

-- name: ProfileStats :one
WITH vis AS (
    SELECT w.id FROM workshops w WHERE w.id IN (SELECT id FROM visible_workshops(@viewer::bigint))
)
SELECT
    (SELECT count(DISTINCT e.asset_id) FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
     WHERE e.created_by = @user_id AND a.kind = 'device' AND e.status = 'done' AND a.outcome = 'fixed' AND a.workshop_id IN (SELECT id FROM vis) AND shown_to(a.people_only, a.workshop_id, @viewer))::int AS repairs_done,
    (SELECT count(DISTINCT e.asset_id) FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
     WHERE e.created_by = @user_id AND a.kind = 'project' AND e.status = 'working' AND a.workshop_id IN (SELECT id FROM vis) AND shown_to(a.people_only, a.workshop_id, @viewer))::int AS projects_working,
    (SELECT count(*) FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
     WHERE e.created_by = @user_id AND a.kind IN ('device', 'tool', 'project') AND a.workshop_id IN (SELECT id FROM vis) AND shown_to(a.people_only, a.workshop_id, @viewer))::int AS entries,
    (SELECT count(*) FROM comments c JOIN contents ct ON ct.id = c.content_id
     WHERE c.author_id = @user_id AND ct.live AND ct.workshop_id IN (SELECT id FROM vis) AND shown_to(ct.people_only, ct.workshop_id, @viewer))::int AS comments,
    (SELECT count(*) FROM comments c JOIN contents ct ON ct.id = c.content_id
     WHERE c.author_id = @user_id AND c.helped_at IS NOT NULL AND ct.live
       AND (c.helped_by IS NULL OR c.helped_by <> @user_id) AND ct.workshop_id IN (SELECT id FROM vis) AND shown_to(ct.people_only, ct.workshop_id, @viewer))::int AS helped,
    (SELECT count(*) FROM help_requests h JOIN comments c ON c.id = h.helped_comment_id JOIN assets a ON a.id = h.asset_id
     WHERE c.author_id = @user_id AND h.outcome = 'solved' AND (h.asked_by IS NULL OR h.asked_by <> @user_id)
       AND a.workshop_id IN (SELECT id FROM vis) AND shown_to(a.people_only, a.workshop_id, @viewer))::int AS help_solved,
    (SELECT count(*) FROM likes l JOIN contents ct ON ct.id = l.content_id
     WHERE ct.author_id = @user_id AND l.user_id <> @user_id AND ct.live AND ct.kind IN ('entry', 'comment')
       AND ct.workshop_id IN (SELECT id FROM vis) AND shown_to(ct.people_only, ct.workshop_id, @viewer))::int AS likes_received;

-- name: HelpedCounts :many
-- For the people in a thread: how many of their answers helped others
-- (in workshops the viewer may see).
SELECT c.author_id::bigint AS user_id, count(*)::int AS helped
FROM comments c JOIN contents ct ON ct.id = c.content_id JOIN workshops w ON w.id = ct.workshop_id
WHERE c.author_id = ANY(@user_ids::bigint[]) AND c.helped_at IS NOT NULL AND ct.live
  AND (c.helped_by IS NULL OR c.helped_by <> c.author_id)
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(ct.people_only, ct.workshop_id, @viewer)
GROUP BY c.author_id;
