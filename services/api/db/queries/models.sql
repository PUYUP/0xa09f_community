-- ---- device models: the same brand and model across workshops ------------------------
-- Repairs (devices) and tools; counted where the viewer may look (public
-- workshops, "a09f members" ones when signed in, their own). A model belongs to
-- a field: a Philips radio and a vehicle that happens to have the same name are
-- two models. What is for both (a multimeter) counts in either, and is listed
-- with electronics.

-- name: ModelSummary :one
-- The name shown is the most used spelling, in mixed case on a tie
-- ("Philips" rather than "PHILIPS" or "philips").
WITH m AS (
    SELECT a.* FROM assets a JOIN workshops w ON w.id = a.workshop_id
    WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND in_field(a.field, @field::text) AND a.kind IN ('device', 'tool')
      AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer)
)
SELECT (SELECT count(*) FROM m)::int AS items,
       (SELECT count(*) FROM m WHERE kind = 'device')::int AS repairs,
       (SELECT count(*) FROM m WHERE kind = 'device' AND outcome = 'fixed')::int AS fixed,
       (SELECT count(*) FROM m WHERE kind = 'device' AND outcome IN ('not_repairable', 'returned_unrepaired'))::int AS not_fixed,
       (SELECT count(*) FROM m WHERE kind = 'tool')::int AS tools,
       (SELECT count(DISTINCT workshop_id) FROM m)::int AS workshops,
       coalesce((SELECT brand FROM m GROUP BY brand ORDER BY count(*) DESC, (brand <> upper(brand) AND brand <> lower(brand)) DESC, brand LIMIT 1), '')::text AS brand,
       coalesce((SELECT model FROM m GROUP BY model ORDER BY count(*) DESC, (model <> lower(model)) DESC, model LIMIT 1), '')::text AS model,
       coalesce((SELECT max(updated_at) FROM m), now())::timestamptz AS updated_at;

-- name: ModelItems :many
-- The repairs and tools of a model, the latest changed first, with their
-- latest logbook entry.
SELECT a.id, a.kind, a.field, a.name, coalesce(a.status, '')::text AS status, coalesce(a.outcome, '')::text AS outcome, a.updated_at, w.slug AS workshop_slug, w.name AS workshop_name,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key,
       coalesce((SELECT e.body FROM asset_log_entries e WHERE e.asset_id = a.id AND e.body <> '' ORDER BY e.worked_at DESC, e.id DESC LIMIT 1), '')::text AS last_entry,
       (SELECT count(*) FROM asset_log_entries e WHERE e.asset_id = a.id)::int AS entries
FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND in_field(a.field, @field::text) AND a.kind IN ('device', 'tool')
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer)
ORDER BY a.updated_at DESC, a.id DESC
LIMIT 60;

-- name: ModelHelp :many
-- Problems people had with a model: open ones first, then solved ones with
-- the answer that solved them (no longer needed ones are left out).
SELECT h.id, h.note, h.asked_at, (h.closed_at IS NULL)::boolean AS open, coalesce(h.comment_id, 0)::bigint AS comment_id,
       coalesce(h.helped_comment_id, 0)::bigint AS helped_comment_id, coalesce(ht.entry_id, 0)::bigint AS helped_entry_id,
       coalesce(CASE WHEN c.deleted_at IS NULL AND c.hidden_at IS NULL THEN c.body END, '')::text AS helped_body,
       coalesce(hp.handle, '')::text AS helper_handle, coalesce(hp.display_name, '')::text AS helper_name,
       a.id AS asset_id, a.kind AS asset_kind, a.name AS asset_name, w.slug AS workshop_slug, w.name AS workshop_name
FROM help_requests h
JOIN assets a ON a.id = h.asset_id JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN comments c ON c.id = h.helped_comment_id
LEFT JOIN threads ht ON ht.content_id = c.on_content_id
LEFT JOIN profiles hp ON hp.user_id = c.author_id
WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND in_field(a.field, @field::text) AND a.kind = 'device'
  AND (h.closed_at IS NULL OR h.outcome = 'solved')
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer)
ORDER BY (h.closed_at IS NULL) DESC, coalesce(h.closed_at, h.asked_at) DESC
LIMIT 20;

-- name: ModelEntries :many
-- The latest logbook entries about a model.
SELECT e.id, e.body, e.status, e.created_at, e.updated_at, e.asset_id, a.kind AS asset_kind, a.field AS asset_field, a.name AS asset_name,
       coalesce(a.status, '')::text AS asset_status, w.slug AS workshop_slug,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM asset_log_entries e
JOIN assets a ON a.id = e.asset_id JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN profiles p ON p.user_id = e.created_by
WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND in_field(a.field, @field::text) AND a.kind IN ('device', 'tool')
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer)
ORDER BY e.worked_at DESC, e.id DESC
LIMIT 10;

-- name: ModelOthers :one
-- How many other repairs and tools of this model the viewer may look at.
SELECT count(*)::int FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND in_field(a.field, @field::text) AND a.kind IN ('device', 'tool') AND a.id <> @id
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer);

-- name: ListSitemapModels :many
-- Models with at least one repair or tool in a public workshop.
SELECT a.brand_key::text AS brand_key, a.model_key::text AS model_key,
       (CASE a.field WHEN 'vehicle' THEN 'vehicle' ELSE 'electronics' END)::text AS field, max(a.updated_at)::timestamptz AS updated_at
FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE w.visibility = 'public' AND NOT a.people_only AND a.kind IN ('device', 'tool') AND a.brand_key <> '' AND a.model_key <> ''
GROUP BY a.brand_key, a.model_key, 3
ORDER BY a.brand_key, a.model_key, 3
LIMIT @max_rows OFFSET @skip_rows;

-- name: CountSitemapModels :one
SELECT count(*)::int FROM (
    SELECT 1 FROM assets a JOIN workshops w ON w.id = a.workshop_id
    WHERE w.visibility = 'public' AND NOT a.people_only AND a.kind IN ('device', 'tool') AND a.brand_key <> '' AND a.model_key <> ''
    GROUP BY a.brand_key, a.model_key, (a.field = 'vehicle')
) m;
