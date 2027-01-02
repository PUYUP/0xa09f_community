-- ---- device models: the same brand and model across workshops ------------------------
-- Repairs (devices), tools and vehicle projects; counted where the viewer may look (public
-- workshops, "a09f members" ones when signed in, their own). A model belongs to
-- a field: a Philips radio and a vehicle that happens to have the same name are
-- two models. What is for both (a multimeter) counts in either, and is listed
-- with electronics. A vehicle's generation is part of its model: an E30 and an
-- E36 are two ('' where it does not say, and for all that is not a vehicle).
-- has_model: what counts (a project only when it is a vehicle). A demo workshop's
-- made-up repairs never do.

-- name: ModelSummary :one
-- The name shown is the most used spelling, in mixed case on a tie
-- ("Philips" rather than "PHILIPS" or "philips").
WITH m AS (
    SELECT a.* FROM assets a JOIN workshops w ON w.id = a.workshop_id
    WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND (@any_generation::boolean OR a.generation_key = @generation::text) AND in_field(a.field, @field::text) AND has_model(a.kind, a.field)
      AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer) AND NOT w.demo
)
SELECT (SELECT count(*) FROM m)::int AS items,
       (SELECT count(*) FROM m WHERE kind = 'device')::int AS repairs,
       (SELECT count(*) FROM m WHERE kind = 'device' AND outcome = 'fixed')::int AS fixed,
       (SELECT count(*) FROM m WHERE kind = 'device' AND outcome IN ('not_repairable', 'returned_unrepaired'))::int AS not_fixed,
       (SELECT count(*) FROM m WHERE kind = 'project')::int AS projects,
       (SELECT count(*) FROM m WHERE kind = 'tool')::int AS tools,
       (SELECT count(DISTINCT workshop_id) FROM m)::int AS workshops,
       coalesce((SELECT brand FROM m GROUP BY brand ORDER BY count(*) DESC, (brand <> upper(brand) AND brand <> lower(brand)) DESC, brand LIMIT 1), '')::text AS brand,
       coalesce((SELECT model FROM m GROUP BY model ORDER BY count(*) DESC, (model <> lower(model)) DESC, model LIMIT 1), '')::text AS model,
       coalesce((SELECT generation FROM m GROUP BY generation ORDER BY count(*) DESC, (generation <> lower(generation)) DESC, generation LIMIT 1), '')::text AS generation,
       coalesce((SELECT min(year) FROM m WHERE kind <> 'tool'), 0)::int AS year_from,
       coalesce((SELECT max(year) FROM m WHERE kind <> 'tool'), 0)::int AS year_to,
       coalesce((SELECT max(updated_at) FROM m), now())::timestamptz AS updated_at;

-- name: ModelGenerations :many
-- The generations of a vehicle's model: how many of each, from which years.
WITH v AS (
    SELECT a.id, a.kind, a.generation, a.generation_key, a.outcome, a.year, a.updated_at, a.content_id
    FROM assets a JOIN workshops w ON w.id = a.workshop_id
    WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND a.field = 'vehicle' AND has_model(a.kind, a.field) AND a.generation_key <> ''
      AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer) AND NOT w.demo
)
SELECT v.generation_key::text AS generation_key, substr(mode() WITHIN GROUP (ORDER BY model_vote(v.generation)), 2)::text AS generation,
       (count(*) FILTER (WHERE v.kind = 'device'))::int AS repairs, (count(*) FILTER (WHERE v.kind = 'project'))::int AS projects, (count(*) FILTER (WHERE v.outcome = 'fixed'))::int AS fixed,
       coalesce(min(v.year), 0)::int AS year_from, coalesce(max(v.year), 0)::int AS year_to, max(v.updated_at)::timestamptz AS updated_at,
       coalesce((SELECT m.thumb_key FROM v c JOIN media m ON m.content_id = c.content_id AND m.role = 'photo'
                 WHERE c.generation_key = v.generation_key ORDER BY c.updated_at DESC, m.position, m.id LIMIT 1), '')::text AS cover_thumb_key
FROM v GROUP BY v.generation_key
ORDER BY coalesce(min(v.year), 9999), v.generation_key
LIMIT 100;

-- name: ModelEngines :many
-- Which engines a model's vehicles have, by generation: the codes, each once
-- whatever its spelling.
SELECT a.generation_key::text AS generation_key, lower(regexp_replace(a.engine_code, '[^[:alnum:]]+', '', 'g'))::text AS engine_key,
       substr(mode() WITHIN GROUP (ORDER BY model_vote(a.engine_code)), 2)::text AS code, count(*)::int AS vehicles
FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND a.field = 'vehicle' AND has_model(a.kind, a.field) AND a.engine_code ~ '[[:alnum:]]'
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer) AND NOT w.demo
GROUP BY 1, 2
ORDER BY count(*) DESC, 2, 1
LIMIT 500;

-- name: ModelItems :many
-- The repairs and tools of a model, the latest changed first, with their
-- latest logbook entry.
SELECT a.id, a.kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.field, a.name, coalesce(a.year, 0)::int AS year, a.engine_code, coalesce(a.status, '')::text AS status, coalesce(a.outcome, '')::text AS outcome, a.updated_at, w.slug AS workshop_slug, w.name AS workshop_name,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key,
       coalesce((SELECT e.body FROM asset_log_entries e WHERE e.asset_id = a.id AND e.body <> '' ORDER BY e.worked_at DESC, e.id DESC LIMIT 1), '')::text AS last_entry,
       (SELECT count(*) FROM asset_log_entries e WHERE e.asset_id = a.id)::int AS entries
FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND a.generation_key = @generation::text AND in_field(a.field, @field::text) AND has_model(a.kind, a.field)
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer) AND NOT w.demo
ORDER BY a.updated_at DESC, a.id DESC
LIMIT 60;

-- name: ModelHelp :many
-- Problems people had with a model: open ones first, then solved ones with
-- the answer that solved them (no longer needed ones are left out).
SELECT h.id, h.note, h.asked_at, (h.closed_at IS NULL)::boolean AS open, coalesce(h.comment_id, 0)::bigint AS comment_id,
       coalesce(h.helped_comment_id, 0)::bigint AS helped_comment_id, coalesce(ht.entry_id, 0)::bigint AS helped_entry_id,
       coalesce(CASE WHEN c.deleted_at IS NULL AND c.hidden_at IS NULL THEN c.body END, '')::text AS helped_body,
       coalesce(hp.handle, '')::text AS helper_handle, coalesce(hp.display_name, '')::text AS helper_name,
       a.id AS asset_id, a.kind AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.name AS asset_name, w.slug AS workshop_slug, w.name AS workshop_name
FROM help_requests h
JOIN assets a ON a.id = h.asset_id JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN comments c ON c.id = h.helped_comment_id
LEFT JOIN threads ht ON ht.content_id = c.on_content_id
LEFT JOIN profiles hp ON hp.user_id = c.author_id
WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND a.generation_key = @generation::text AND in_field(a.field, @field::text) AND a.kind = 'device'
  AND (h.closed_at IS NULL OR h.outcome = 'solved')
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer) AND NOT w.demo
ORDER BY (h.closed_at IS NULL) DESC, coalesce(h.closed_at, h.asked_at) DESC
LIMIT 20;

-- name: ModelEntries :many
-- The latest logbook entries about a model.
SELECT e.id, e.body, e.status, e.created_at, e.updated_at, e.asset_id, a.kind AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.field AS asset_field, a.name AS asset_name,
       coalesce(a.status, '')::text AS asset_status, w.slug AS workshop_slug,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM asset_log_entries e
JOIN assets a ON a.id = e.asset_id JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN profiles p ON p.user_id = e.created_by
WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND a.generation_key = @generation::text AND in_field(a.field, @field::text) AND has_model(a.kind, a.field)
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer) AND NOT w.demo
ORDER BY e.worked_at DESC, e.id DESC
LIMIT 10;

-- name: ModelFaults :many
-- What was wrong with each, and what was done about it: repairs that say so,
-- those that ended first.
SELECT a.id, a.name, coalesce(a.status, '')::text AS status, coalesce(a.outcome, '')::text AS outcome, a.outcome_reason, a.symptom, a.cause, a.fix,
       w.slug AS workshop_slug, w.name AS workshop_name
FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND a.generation_key = @generation::text AND in_field(a.field, @field::text) AND a.kind = 'device'
  AND (a.cause <> '' OR a.fix <> '' OR a.outcome_reason <> '')
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer) AND NOT w.demo
ORDER BY (a.outcome IS NOT NULL) DESC, a.updated_at DESC, a.id DESC
LIMIT 200;

-- name: ModelParts :many
-- What was taken out and fitted, a line per place; only where the workshop
-- shows its parts, or to its own people.
SELECT l.asset_id, coalesce(p.name, l.name)::text AS name, coalesce(p.part_number, l.part_number)::text AS part_number, l.place, l.removed
FROM asset_log_parts l
JOIN assets a ON a.id = l.asset_id JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN assets p ON p.id = l.part_id
WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND a.generation_key = @generation::text AND in_field(a.field, @field::text) AND has_model(a.kind, a.field)
  AND (w.show_parts OR w.id IN (SELECT wm.workshop_id FROM workshop_members wm WHERE wm.user_id = @viewer))
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer) AND NOT w.demo
ORDER BY l.id DESC
LIMIT 3000;

-- name: ModelReadings :many
-- What was measured on them: lines with a number, or with limits; the newest
-- sheets first.
SELECT r.asset_id, coalesce(a.outcome, '')::text AS outcome, r.name AS sheet, l.place, l.label, l.unit, l.min, l.max, l.expected, l.reference, l.before_value, l.after_value
FROM reading_rows l JOIN reading_sheets r ON r.id = l.sheet_id
JOIN assets a ON a.id = r.asset_id JOIN workshops w ON w.id = a.workshop_id
WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND a.generation_key = @generation::text AND in_field(a.field, @field::text) AND has_model(a.kind, a.field)
  AND (l.before_value IS NOT NULL OR l.after_value IS NOT NULL OR l.min IS NOT NULL OR l.max IS NOT NULL)
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer) AND NOT w.demo
ORDER BY r.id DESC, l.position, l.id
LIMIT 5000;

-- name: ModelLinks :many
-- Manuals and schematics on public websites, each address once.
SELECT x.title, x.url, x.asset_id, x.asset_kind, x.vehicle_type, x.asset_name, x.workshop_slug, x.workshop_name FROM (
    SELECT DISTINCT ON (m.url) m.caption AS title, m.url::text AS url, m.created_at, a.id AS asset_id, a.kind AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.name AS asset_name, w.slug AS workshop_slug, w.name AS workshop_name
    FROM media m JOIN assets a ON a.content_id = m.content_id JOIN workshops w ON w.id = a.workshop_id
    WHERE m.role = 'document' AND m.public AND a.brand_key = @brand_key AND a.model_key = @model_key AND a.generation_key = @generation::text AND in_field(a.field, @field::text) AND has_model(a.kind, a.field)
      AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer) AND NOT w.demo
    ORDER BY m.url, m.created_at, m.id
) x ORDER BY x.created_at, x.url LIMIT 50;

-- name: ListBrands :many
-- The brands people have repairs and tools of, with a model.
SELECT a.brand_key::text AS brand_key, substr(mode() WITHIN GROUP (ORDER BY brand_vote(a.brand)), 2)::text AS brand,
       count(DISTINCT a.model_key)::int AS models, (count(*) FILTER (WHERE a.kind = 'device'))::int AS repairs, (count(*) FILTER (WHERE a.kind = 'project'))::int AS projects, max(a.updated_at)::timestamptz AS updated_at
FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE a.brand_key <> '' AND a.model_key <> '' AND has_model(a.kind, a.field) AND in_field(a.field, @field::text)
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer) AND NOT w.demo
GROUP BY a.brand_key ORDER BY a.brand_key LIMIT 2000;

-- name: ListModels :many
-- Models of a brand, in the order of their names; or (no brand) the most
-- repaired ones of any.
WITH v AS (
    SELECT a.id, a.kind, a.brand, a.model, a.brand_key, a.model_key, a.generation_key, a.outcome, a.updated_at, a.content_id
    FROM assets a JOIN workshops w ON w.id = a.workshop_id
    WHERE a.brand_key <> '' AND a.model_key <> '' AND has_model(a.kind, a.field) AND in_field(a.field, @field::text)
      AND (@brand_key::text = '' OR a.brand_key = @brand_key::text)
      AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer) AND NOT w.demo
)
SELECT v.brand_key::text AS brand_key, v.model_key::text AS model_key,
       substr(mode() WITHIN GROUP (ORDER BY brand_vote(v.brand)), 2)::text AS brand, substr(mode() WITHIN GROUP (ORDER BY model_vote(v.model)), 2)::text AS model,
       (count(*) FILTER (WHERE v.kind = 'device'))::int AS repairs, (count(*) FILTER (WHERE v.outcome = 'fixed'))::int AS fixed,
       (count(*) FILTER (WHERE v.kind = 'project'))::int AS projects, (count(*) FILTER (WHERE v.kind = 'tool'))::int AS tools,
       (count(DISTINCT v.generation_key) FILTER (WHERE v.generation_key <> ''))::int AS generations, max(v.updated_at)::timestamptz AS updated_at,
       coalesce((SELECT m.thumb_key FROM v c JOIN media m ON m.content_id = c.content_id AND m.role = 'photo'
                 WHERE c.brand_key = v.brand_key AND c.model_key = v.model_key ORDER BY (c.kind <> 'tool') DESC, c.updated_at DESC, m.position, m.id LIMIT 1), '')::text AS cover_thumb_key
FROM v
GROUP BY v.brand_key, v.model_key
ORDER BY CASE WHEN @brand_key::text = '' THEN -count(*) FILTER (WHERE v.kind <> 'tool') END, CASE WHEN @brand_key::text <> '' THEN v.model_key END, max(v.updated_at) DESC, v.brand_key, v.model_key
LIMIT @max_rows;

-- name: ModelOthers :one
-- How many others of this model the viewer may look at: of its generation, or
-- (one that does not say) of any.
SELECT count(*)::int FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE a.brand_key = @brand_key AND a.model_key = @model_key AND (@generation::text = '' OR a.generation_key = @generation::text) AND in_field(a.field, @field::text) AND has_model(a.kind, a.field) AND a.id <> @id
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer) AND NOT w.demo;

-- name: ListSitemapModels :many
-- Models with at least one item in a public workshop; a vehicle's by
-- generation, and the page that lists them when there are two or more.
WITH m AS (
    SELECT a.brand_key, a.model_key, a.generation_key, (CASE a.field WHEN 'vehicle' THEN 'vehicle' ELSE 'electronics' END) AS field, max(a.updated_at) AS updated_at
    FROM assets a JOIN workshops w ON w.id = a.workshop_id
    WHERE w.visibility = 'public' AND NOT a.people_only AND NOT w.demo AND has_model(a.kind, a.field) AND a.brand_key <> '' AND a.model_key <> ''
    GROUP BY 1, 2, 3, 4
)
SELECT x.brand_key::text AS brand_key, x.model_key::text AS model_key, x.generation_key::text AS generation_key, x.field::text AS field, x.updated_at::timestamptz AS updated_at
FROM (SELECT m.brand_key, m.model_key, m.generation_key, m.field, m.updated_at FROM m
      UNION ALL
      SELECT m.brand_key, m.model_key, '', m.field, max(m.updated_at) FROM m GROUP BY m.brand_key, m.model_key, m.field HAVING count(*) > 1 AND min(m.generation_key) <> '') x
ORDER BY x.brand_key, x.model_key, x.field, x.generation_key
LIMIT @max_rows OFFSET @skip_rows;

-- name: ListSitemapBrands :many
-- Brands with two models or more (with one, its model's page says it all).
SELECT a.brand_key::text AS brand_key, (CASE a.field WHEN 'vehicle' THEN 'vehicle' ELSE 'electronics' END)::text AS field, max(a.updated_at)::timestamptz AS updated_at
FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE w.visibility = 'public' AND NOT a.people_only AND NOT w.demo AND has_model(a.kind, a.field) AND a.brand_key <> '' AND a.model_key <> ''
GROUP BY a.brand_key, 2 HAVING count(DISTINCT a.model_key) > 1
ORDER BY a.brand_key, 2
LIMIT @max_rows OFFSET @skip_rows;

-- name: CountSitemapBrands :one
SELECT count(*)::int FROM (
    SELECT 1 FROM assets a JOIN workshops w ON w.id = a.workshop_id
    WHERE w.visibility = 'public' AND NOT a.people_only AND NOT w.demo AND has_model(a.kind, a.field) AND a.brand_key <> '' AND a.model_key <> ''
    GROUP BY a.brand_key, (a.field = 'vehicle') HAVING count(DISTINCT a.model_key) > 1
) b;

-- name: CountSitemapModels :one
WITH m AS (
    SELECT a.brand_key, a.model_key, a.generation_key, (a.field = 'vehicle') AS vehicle
    FROM assets a JOIN workshops w ON w.id = a.workshop_id
    WHERE w.visibility = 'public' AND NOT a.people_only AND NOT w.demo AND has_model(a.kind, a.field) AND a.brand_key <> '' AND a.model_key <> ''
    GROUP BY 1, 2, 3, 4
)
SELECT ((SELECT count(*) FROM m)
        + (SELECT count(*) FROM (SELECT 1 FROM m GROUP BY brand_key, model_key, vehicle HAVING count(*) > 1 AND min(generation_key) <> '') l))::int;
