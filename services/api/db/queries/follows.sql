-- ---- following items, workshops, models and people --------------------------------------
-- A follow is of one thing: asset_id, workshop_id, person_id or brand_key and
-- model_key (with their field). In the queries below 0 and '' mean "not this".

-- name: AddFollow :one
-- Following again changes nothing (the row stays as it was).
INSERT INTO follows (user_id, asset_id, workshop_id, person_id, brand_key, model_key, field)
VALUES (@user_id, nullif(@asset_id::bigint, 0), nullif(@workshop_id::bigint, 0), nullif(@person_id::bigint, 0), nullif(@brand_key::text, ''), nullif(@model_key::text, ''), nullif(@field::text, ''))
ON CONFLICT DO NOTHING
RETURNING id;

-- name: CountFollows :one
SELECT count(*)::int FROM follows WHERE user_id = $1;

-- name: FollowState :one
-- How many follow it, and whether the viewer does.
SELECT count(*)::int AS followers,
       coalesce(max(f.id) FILTER (WHERE f.user_id = @viewer::bigint), 0)::bigint AS id,
       coalesce(bool_or(f.notify) FILTER (WHERE f.user_id = @viewer::bigint), false)::boolean AS notify
FROM follows f
WHERE f.asset_id = nullif(@asset_id::bigint, 0)
   OR f.workshop_id = nullif(@workshop_id::bigint, 0)
   OR f.person_id = nullif(@person_id::bigint, 0)
   OR (f.brand_key = nullif(@brand_key::text, '') AND f.model_key = @model_key::text AND f.field = @field::text);

-- name: SetFollowNotify :execrows
UPDATE follows SET notify = @notify WHERE id = @id AND user_id = @user_id;

-- name: DeleteFollow :one
-- Returns what it was of, for the notification about it.
DELETE FROM follows WHERE id = @id AND user_id = @user_id
RETURNING coalesce(asset_id, 0)::bigint AS asset_id, coalesce(workshop_id, 0)::bigint AS workshop_id, coalesce(person_id, 0)::bigint AS person_id;

-- name: ListFollows :many
-- What someone follows, the latest first. seen: whether they may (still) look
-- at it; what they may not is listed without its name, to stop following it.
SELECT f.id, f.notify, f.created_at, coalesce(f.field, '')::text AS field,
       (CASE WHEN f.asset_id IS NOT NULL THEN 'item' WHEN f.workshop_id IS NOT NULL THEN 'workshop' WHEN f.person_id IS NOT NULL THEN 'person' ELSE 'model' END)::text AS of,
       (CASE WHEN f.asset_id IS NOT NULL THEN can_see(f.user_id, a.content_id)
             WHEN f.workshop_id IS NOT NULL THEN f.workshop_id IN (SELECT v.id FROM visible_workshops(f.user_id) v)
             ELSE true END)::boolean AS seen,
       coalesce(a.id, 0)::bigint AS asset_id, coalesce(a.kind, '')::text AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, coalesce(a.name, '')::text AS asset_name,
       coalesce(a.brand, '')::text AS asset_brand, coalesce(a.model, '')::text AS asset_model, coalesce(a.status, '')::text AS asset_status, coalesce(a.outcome, '')::text AS asset_outcome,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key,
       coalesce(w.slug, iw.slug, '')::text AS workshop_slug, coalesce(w.name, iw.name, '')::text AS workshop_name, coalesce(w.logo_key, '')::text AS workshop_logo_key,
       coalesce(p.handle, '')::text AS handle, coalesce(p.display_name, '')::text AS display_name, coalesce(p.avatar_key, '')::text AS avatar_key,
       coalesce(f.brand_key, '')::text AS brand_key, coalesce(f.model_key, '')::text AS model_key,
       coalesce(m.brand, '')::text AS brand, coalesce(m.model, '')::text AS model, coalesce(m.items, 0)::int AS items
FROM follows f
LEFT JOIN assets a ON a.id = f.asset_id
LEFT JOIN workshops iw ON iw.id = a.workshop_id
LEFT JOIN workshops w ON w.id = f.workshop_id
LEFT JOIN profiles p ON p.user_id = f.person_id
LEFT JOIN LATERAL (
    -- the spelling shown is the same as on its page (ModelSummary)
    SELECT count(*) AS items,
           (array_agg(mm.brand ORDER BY mm.brands DESC, (mm.brand <> upper(mm.brand) AND mm.brand <> lower(mm.brand)) DESC, mm.brand))[1]::text AS brand,
           (array_agg(mm.model ORDER BY mm.models DESC, (mm.model <> lower(mm.model)) DESC, mm.model))[1]::text AS model
    FROM (SELECT ma.brand, ma.model, count(*) OVER (PARTITION BY ma.brand) AS brands, count(*) OVER (PARTITION BY ma.model) AS models
          FROM assets ma
          WHERE ma.brand_key = f.brand_key AND ma.model_key = f.model_key AND ma.brand_key <> '' AND ma.model_key <> '' AND in_field(ma.field, f.field) AND ma.kind IN ('device', 'tool')
            AND can_see(f.user_id, ma.content_id)) mm
) m ON f.model_key IS NOT NULL
WHERE f.user_id = @user_id
  AND (@of::text = '' OR (@of = 'item' AND f.asset_id IS NOT NULL) OR (@of = 'workshop' AND f.workshop_id IS NOT NULL)
       OR (@of = 'person' AND f.person_id IS NOT NULL) OR (@of = 'model' AND f.model_key IS NOT NULL))
  AND (@before::bigint = 0 OR f.id < @before)
ORDER BY f.id DESC
LIMIT @max_rows;

-- name: CountFollowsByKind :one
SELECT count(asset_id)::int AS items, count(workshop_id)::int AS workshops, count(person_id)::int AS people, count(model_key)::int AS models
FROM follows WHERE user_id = $1;

-- ---- telling followers (internal/news) --------------------------------------------------

-- name: TakeUntold :many
-- What happened up to a moment ago and nobody was told of yet.
UPDATE activities SET told = true
WHERE id IN (SELECT act.id FROM activities act WHERE NOT act.told AND act.created_at <= @until::timestamptz ORDER BY act.id LIMIT @max_rows FOR UPDATE SKIP LOCKED)
RETURNING id;

-- name: NewsFor :many
-- Who follows what these were about, each person once per activity: by the
-- closest thing they follow (the item, its model, the person, the workshop).
-- Not one's own doings, nothing one may not look at, no comments, and no help
-- request one was told of already. notify off on the closest one: no news, also
-- when the person follows its workshop.
SELECT DISTINCT ON (act.id, f.user_id)
       act.id AS activity_id, f.user_id, f.id AS follow_id, f.notify, coalesce(act.actor_id, 0)::bigint AS actor_id,
       (CASE WHEN act.verb <> 'created' THEN act.verb WHEN ct.kind = 'entry' AND act.first THEN 'item' ELSE ct.kind END)::text AS type,
       (CASE WHEN f.asset_id IS NOT NULL THEN 'item' WHEN f.model_key IS NOT NULL THEN 'model' WHEN f.person_id IS NOT NULL THEN 'person' ELSE 'workshop' END)::text AS of,
       coalesce(a.id, 0)::bigint AS asset_id, coalesce(a.kind, '')::text AS asset_kind, coalesce(a.name, '')::text AS asset_name,
       coalesce(a.brand, '')::text AS brand, coalesce(a.model, '')::text AS model, coalesce(f.brand_key, '')::text AS brand_key, coalesce(f.model_key, '')::text AS model_key, coalesce(f.field, '')::text AS field,
       coalesce(e.id, 0)::bigint AS entry_id, coalesce(e.title, '')::text AS entry_title, coalesce(po.id, 0)::bigint AS post_id,
       coalesce(w.slug, '')::text AS workshop_slug, coalesce(w.name, '')::text AS workshop_name,
       coalesce(p.handle, '')::text AS actor_handle, coalesce(p.display_name, '')::text AS actor_name
FROM activities act
JOIN contents ct ON ct.id = act.content_id
LEFT JOIN assets ia ON ia.content_id = ct.id AND ct.kind = 'item'
LEFT JOIN asset_log_entries e ON e.content_id = ct.id AND ct.kind = 'entry'
LEFT JOIN comments c ON c.content_id = ct.id AND ct.kind = 'comment'
LEFT JOIN threads ct_thread ON ct_thread.content_id = c.on_content_id
LEFT JOIN posts po ON po.content_id = ct.id AND ct.kind = 'post'
LEFT JOIN assets a ON a.id = coalesce(ia.id, e.asset_id, ct_thread.asset_id)
LEFT JOIN workshops w ON w.id = ct.workshop_id
LEFT JOIN profiles p ON p.user_id = act.actor_id
JOIN follows f ON f.asset_id = a.id OR f.workshop_id = ct.workshop_id OR f.person_id = act.actor_id
    OR (f.brand_key = a.brand_key AND f.model_key = a.model_key AND in_field(a.field, f.field) AND a.kind IN ('device', 'tool'))
WHERE act.id = ANY(@ids::bigint[]) AND ct.live AND (act.verb <> 'created' OR ct.kind <> 'comment')
  AND f.user_id IS DISTINCT FROM act.actor_id AND can_see(f.user_id, ct.id)
  AND (act.verb <> 'help' OR NOT EXISTS (SELECT 1 FROM notifications n WHERE n.recipient_id = f.user_id AND n.kind = 'help.asked' AND n.item_id = a.id AND n.created_at >= act.created_at - interval '1 minute'))
ORDER BY act.id, f.user_id, (CASE WHEN f.asset_id IS NOT NULL THEN 1 WHEN f.model_key IS NOT NULL THEN 2 WHEN f.person_id IS NOT NULL THEN 3 ELSE 4 END);

-- name: AddNews :exec
-- One unread line per follow: what comes on top of it is counted.
INSERT INTO notifications (recipient_id, kind, actor_id, item_id, data) VALUES (@recipient_id, 'follow.news', @actor_id, @follow_id, @data)
ON CONFLICT (recipient_id, kind, item_id, secondary_item_id) WHERE read_at IS NULL
DO UPDATE SET actor_id = EXCLUDED.actor_id, created_at = now(),
    data = EXCLUDED.data || jsonb_build_object('count', (coalesce((notifications.data ->> 'count')::int, 1) + (EXCLUDED.data ->> 'count')::int)::text);

-- name: DeleteNews :exec
DELETE FROM notifications WHERE recipient_id = @recipient_id AND kind = 'follow.news' AND item_id = @follow_id AND read_at IS NULL;

-- name: NewsMailRecipients :many
-- Who has news since a day ago they did not look at, and gets it by email.
SELECT DISTINCT n.recipient_id FROM notifications n
JOIN profiles p ON p.user_id = n.recipient_id AND p.email <> ''
LEFT JOIN notification_preferences np ON np.user_id = n.recipient_id AND np.kind = 'follow.news' AND np.channel = 'email'
WHERE n.kind = 'follow.news' AND n.read_at IS NULL AND n.created_at > @since::timestamptz AND coalesce(np.enabled, true)
ORDER BY n.recipient_id;

-- name: ListUnreadNews :many
SELECT n.data, coalesce(a.display_name, '')::text AS actor_name, coalesce(a.handle, '')::text AS actor_handle
FROM notifications n LEFT JOIN profiles a ON a.user_id = n.actor_id
WHERE n.recipient_id = @recipient_id AND n.kind = 'follow.news' AND n.read_at IS NULL AND n.created_at > @since::timestamptz
ORDER BY n.created_at DESC, n.id DESC
LIMIT 30;
