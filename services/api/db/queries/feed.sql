-- ---- feed: what happened, newest first (from activities) -------------------------------

-- name: ListFeed :many
-- One timeline of a workshop (workshop_id), or of every workshop the viewer
-- may see (workshop_id 0: public ones, "a09f members" ones when signed in,
-- and their own). kind: '' (all), 'entry' (with items added), 'comment'
-- (with help asked and solved) or 'post'. A post (on a profile: no workshop)
-- has no item: its asset columns are empty, post_id names it. type: what the row shows - the content's
-- kind for verb 'created' (item, entry, comment), else the verb (help,
-- solved). before: the last activity shown (0: from the newest). Content
-- removed or hidden (contents.live) is left out. field: '' both fields, or one.
-- following: only what the viewer follows (the item, its model or workshop, the person).
SELECT act.id AS activity_id, x.type::text AS type, act.created_at, coalesce(a.id, 0)::bigint AS asset_id, act.first,
       coalesce(po.id, 0)::bigint AS post_id, coalesce(po.content_id, 0)::bigint AS post_content_id,
       coalesce(e.id, ct_thread.entry_id, 0)::bigint AS entry_id, coalesce(c.id, 0)::bigint AS comment_id,
       coalesce(act.actor_id, 0)::bigint AS actor_id,
       coalesce(CASE x.type WHEN 'entry' THEN e.body WHEN 'comment' THEN c.body WHEN 'help' THEN hr.note WHEN 'solved' THEN hr.note WHEN 'post' THEN po.caption END, '')::text AS body,
       coalesce(hr.comment_id, 0)::bigint AS help_comment_id, coalesce(hr.helped_comment_id, 0)::bigint AS helped_comment_id, coalesce(ht.entry_id, 0)::bigint AS helped_entry_id,
       coalesce(CASE WHEN hc.deleted_at IS NULL AND hc.hidden_at IS NULL THEN hc.body END, '')::text AS helped_body,
       coalesce(hp.handle, '')::text AS helper_handle, coalesce(hp.display_name, '')::text AS helper_name,
       coalesce(CASE WHEN x.type = 'entry' THEN e.status END, '')::text AS status,
       coalesce(c.parent_id, 0)::bigint AS parent_id,
       coalesce(a.kind, '')::text AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, coalesce(a.name, '')::text AS asset_name, coalesce(a.status, '')::text AS asset_status, coalesce(a.outcome, '')::text AS asset_outcome, coalesce(a.field, '')::text AS asset_field,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key,
       coalesce(w.slug, '')::text AS workshop_slug, coalesce(w.name, '')::text AS workshop_name, coalesce(w.logo_key, '')::text AS workshop_logo_key,
       coalesce(p.handle, '')::text AS actor_handle, coalesce(p.display_name, '')::text AS actor_name
FROM activities act
JOIN contents ct ON ct.id = act.content_id
CROSS JOIN LATERAL (SELECT CASE WHEN act.verb = 'created' THEN ct.kind ELSE act.verb END AS type) x
LEFT JOIN workshops w ON w.id = ct.workshop_id
LEFT JOIN assets ia ON ia.content_id = ct.id AND ct.kind = 'item'
LEFT JOIN asset_log_entries e ON e.content_id = ct.id AND ct.kind = 'entry'
LEFT JOIN comments c ON c.content_id = ct.id AND ct.kind = 'comment'
LEFT JOIN threads ct_thread ON ct_thread.content_id = c.on_content_id
LEFT JOIN posts po ON po.content_id = ct.id AND ct.kind = 'post'
LEFT JOIN assets a ON a.id = coalesce(ia.id, e.asset_id, ct_thread.asset_id)
LEFT JOIN profiles p ON p.user_id = act.actor_id
LEFT JOIN help_requests hr ON hr.id = act.help_request_id
LEFT JOIN comments hc ON hc.id = hr.helped_comment_id
LEFT JOIN threads ht ON ht.content_id = hc.on_content_id
LEFT JOIN profiles hp ON hp.user_id = hc.author_id
WHERE (CASE WHEN @workshop_id::bigint = 0
            THEN ct.id IN (SELECT id FROM visible_contents(@viewer::bigint))
            ELSE ct.workshop_id = @workshop_id AND shown_to(ct.people_only, ct.workshop_id, @viewer) END)
  AND ct.live AND in_field(ct.field, @field::text) AND (a.id IS NOT NULL OR po.id IS NOT NULL)
  AND (x.type <> 'comment' OR NOT EXISTS (SELECT 1 FROM help_requests hx WHERE hx.comment_id = c.id))
  AND (@kind::text = '' OR x.type = @kind OR (@kind = 'entry' AND x.type = 'item') OR (@kind = 'comment' AND x.type IN ('help', 'solved')))
  AND (NOT @following::boolean OR EXISTS (
      SELECT 1 FROM follows f WHERE f.user_id = @viewer
        AND (f.asset_id = a.id OR f.workshop_id = ct.workshop_id OR f.person_id = act.actor_id
             OR (f.brand_key = a.brand_key AND f.model_key = a.model_key AND f.generation_key IN ('', a.generation_key) AND in_field(a.field, f.field) AND has_model(a.kind, a.field)))))
  AND (@before::bigint = 0 OR (act.created_at, act.id) < (SELECT b.created_at, b.id FROM activities b WHERE b.id = @before))
ORDER BY act.created_at DESC, act.id DESC
LIMIT @max_rows;

-- name: ListCommentPhotosByIDs :many
SELECT c.id AS comment_id, p.id, p.key::text AS key, p.thumb_key::text AS thumb_key, coalesce(p.width, 0)::int AS width, coalesce(p.height, 0)::int AS height
FROM media p JOIN comments c ON c.content_id = p.content_id
WHERE c.id = ANY(@ids::bigint[]) AND p.role = 'photo' ORDER BY c.id, p.id;
