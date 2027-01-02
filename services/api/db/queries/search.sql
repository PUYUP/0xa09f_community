-- Search (/search). query is a tsquery built by searchQuery(); viewer is 0
-- when signed out. Only what the viewer may see (visible_contents,
-- visible_workshops), in one field or both (field ''); best match first, then newest. Snippets mark the
-- matched words with ⟦ and ⟧ (the web page turns them bold).
-- marks is a tsquery too, of what to mark (searchMarks()).

-- name: SearchCounts :one
WITH q AS (SELECT to_tsquery('english', @query::text) AS q)
SELECT
  (SELECT count(*) FROM assets a, q
   WHERE a.kind <> 'part' AND asset_search_doc(a.name, a.brand, a.model || ' ' || a.generation || ' ' || a.engine_code, a.serial, a.notes || E'\n' || a.symptom || E'\n' || a.cause || E'\n' || a.fix) @@ q.q
     AND a.content_id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text)))::int AS items,
  (SELECT count(DISTINCT (a.brand_key, a.model_key, a.generation_key, a.field = 'vehicle')) FROM assets a, q
   WHERE has_model(a.kind, a.field) AND a.brand_key <> '' AND a.model_key <> '' AND a.workshop_id NOT IN (SELECT id FROM workshops WHERE demo)
     AND asset_search_doc(a.name, a.brand, a.model || ' ' || a.generation || ' ' || a.engine_code, a.serial, a.notes || E'\n' || a.symptom || E'\n' || a.cause || E'\n' || a.fix) @@ q.q
     AND text_search_doc(a.brand || ' ' || a.model || ' ' || a.generation) @@ q.q
     AND a.content_id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text)))::int AS models,
  (SELECT count(*) FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id, q
   WHERE a.kind <> 'part' AND html_search_doc(e.title || E'\n' || e.body || E'\n' || e.parts_text) @@ q.q
     AND e.content_id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text)))::int AS entries,
  (SELECT count(*) FROM comments c, q
   WHERE c.deleted_at IS NULL AND c.hidden_at IS NULL AND text_search_doc(c.body) @@ q.q
     AND c.content_id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text)))::int AS comments,
  (SELECT count(*) FROM posts p, q
   WHERE html_search_doc(p.caption) @@ q.q
     AND p.content_id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text)))::int AS posts,
  (SELECT count(*) FROM workshops w, q
   WHERE workshop_search_doc(w.name, w.slug, w.description) @@ q.q AND (@field::text = '' OR @field::text = ANY(w.fields))
     AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)))::int AS workshops,
  (SELECT count(*) FROM profiles pr, q
   WHERE pr.handle IS NOT NULL AND profile_search_doc(pr.handle, pr.display_name, pr.bio) @@ q.q)::int AS people;

-- name: SearchItems :many
WITH q AS (SELECT to_tsquery('english', @query::text) AS q)
SELECT a.id, a.kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.field, a.name, a.brand, a.model, coalesce(a.status, '')::text AS status, coalesce(a.outcome, '')::text AS outcome,
       w.slug AS workshop_slug, w.name AS workshop_name,
       coalesce((SELECT m.thumb_key FROM media m WHERE m.content_id = a.content_id AND m.role = 'photo' ORDER BY m.position, m.id LIMIT 1), '')::text AS cover_thumb_key,
       CASE WHEN text_search_doc(a.notes || E'\n' || a.symptom || E'\n' || a.cause || E'\n' || a.fix) @@ q.q
            THEN search_snippet(concat_ws(E'\n', nullif(a.notes, ''), nullif(a.symptom, ''), nullif(a.cause, ''), nullif(a.fix, '')), to_tsquery('english', @marks::text), 30, 12)
            ELSE '' END::text AS snippet
FROM assets a JOIN workshops w ON w.id = a.workshop_id, q
WHERE a.kind <> 'part' AND asset_search_doc(a.name, a.brand, a.model || ' ' || a.generation || ' ' || a.engine_code, a.serial, a.notes || E'\n' || a.symptom || E'\n' || a.cause || E'\n' || a.fix) @@ q.q
  AND a.content_id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text))
ORDER BY ts_rank_cd(asset_search_doc(a.name, a.brand, a.model || ' ' || a.generation || ' ' || a.engine_code, a.serial, a.notes || E'\n' || a.symptom || E'\n' || a.cause || E'\n' || a.fix), q.q) DESC, a.updated_at DESC, a.id DESC
LIMIT @lim OFFSET @off;

-- name: SearchModels :many
-- Models whose brand and model (a vehicle's: and generation) say it, the most
-- repaired first. (The items'
-- own search document comes first: it is the one with an index.)
WITH q AS (SELECT to_tsquery('english', @query::text) AS q)
SELECT a.brand_key::text AS brand_key, a.model_key::text AS model_key, a.generation_key::text AS generation_key, substr(mode() WITHIN GROUP (ORDER BY model_vote(a.generation)), 2)::text AS generation, (CASE WHEN a.field = 'vehicle' THEN 'vehicle' ELSE 'electronics' END)::text AS field,
       substr(mode() WITHIN GROUP (ORDER BY brand_vote(a.brand)), 2)::text AS brand, substr(mode() WITHIN GROUP (ORDER BY model_vote(a.model)), 2)::text AS model,
       (count(*) FILTER (WHERE a.kind = 'device'))::int AS repairs, (count(*) FILTER (WHERE a.outcome = 'fixed'))::int AS fixed, (count(*) FILTER (WHERE a.kind = 'project'))::int AS projects, (count(*) FILTER (WHERE a.kind = 'tool'))::int AS tools
FROM assets a, q
WHERE has_model(a.kind, a.field) AND a.brand_key <> '' AND a.model_key <> '' AND a.workshop_id NOT IN (SELECT id FROM workshops WHERE demo)
  AND asset_search_doc(a.name, a.brand, a.model || ' ' || a.generation || ' ' || a.engine_code, a.serial, a.notes || E'\n' || a.symptom || E'\n' || a.cause || E'\n' || a.fix) @@ q.q
  AND text_search_doc(a.brand || ' ' || a.model || ' ' || a.generation) @@ q.q
  AND a.content_id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text))
GROUP BY a.brand_key, a.model_key, a.generation_key, 5
ORDER BY count(*) FILTER (WHERE a.kind <> 'tool') DESC, count(*) DESC, a.brand_key, a.model_key, a.generation_key, 5
LIMIT @lim OFFSET @off;

-- name: SearchEntries :many
WITH q AS (SELECT to_tsquery('english', @query::text) AS q)
SELECT e.id, e.worked_at AS created_at, e.title, a.id AS asset_id, a.kind AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.field AS asset_field, a.name AS asset_name,
       w.slug AS workshop_slug, w.name AS workshop_name,
       coalesce(p.handle, '')::text AS author_handle, coalesce(p.display_name, '')::text AS author_name,
       -- the parts only when it is them that match
       search_snippet(CASE WHEN e.parts_text <> '' AND NOT html_search_doc(e.title || E'\n' || e.body) @@ q.q AND html_search_doc(e.parts_text) @@ q.q
                           THEN e.parts_text ELSE e.body END, to_tsquery('english', @marks::text), 35, 15)::text AS snippet
FROM asset_log_entries e
JOIN assets a ON a.id = e.asset_id
JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN profiles p ON p.user_id = e.created_by, q
WHERE a.kind <> 'part' AND html_search_doc(e.title || E'\n' || e.body || E'\n' || e.parts_text) @@ q.q
  AND e.content_id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text))
ORDER BY ts_rank_cd(html_search_doc(e.title || E'\n' || e.body || E'\n' || e.parts_text), q.q) DESC, e.created_at DESC, e.id DESC
LIMIT @lim OFFSET @off;

-- name: SearchComments :many
-- Comments and replies, wherever they are: an item's discussion, a logbook
-- entry, a post.
WITH q AS (SELECT to_tsquery('english', @query::text) AS q)
SELECT c.id, c.created_at, (c.parent_id IS NOT NULL)::boolean AS is_reply,
       coalesce(p.handle, '')::text AS author_handle, coalesce(p.display_name, '')::text AS author_name,
       coalesce(t.asset_id, 0)::bigint AS asset_id, coalesce(t.entry_id, 0)::bigint AS entry_id, coalesce(t.post_id, 0)::bigint AS post_id,
       coalesce(a.kind, '')::text AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, coalesce(a.name, '')::text AS asset_name,
       coalesce(w.slug, '')::text AS workshop_slug, coalesce(w.name, '')::text AS workshop_name,
       search_snippet(c.body, to_tsquery('english', @marks::text), 35, 15)::text AS snippet
FROM comments c
JOIN threads t ON t.content_id = c.on_content_id
LEFT JOIN assets a ON a.id = t.asset_id
LEFT JOIN posts po ON po.id = t.post_id
LEFT JOIN workshops w ON w.id = coalesce(a.workshop_id, po.workshop_id)
LEFT JOIN profiles p ON p.user_id = c.author_id, q
WHERE c.deleted_at IS NULL AND c.hidden_at IS NULL AND text_search_doc(c.body) @@ q.q
  AND c.content_id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text))
ORDER BY ts_rank_cd(text_search_doc(c.body), q.q) DESC, c.created_at DESC, c.id DESC
LIMIT @lim OFFSET @off;

-- name: SearchPosts :many
WITH q AS (SELECT to_tsquery('english', @query::text) AS q)
SELECT po.id, po.created_at,
       pr.handle::text AS author_handle, pr.display_name AS author_name,
       coalesce(w.slug, '')::text AS workshop_slug, coalesce(w.name, '')::text AS workshop_name,
       coalesce((SELECT m.thumb_key FROM media m WHERE m.content_id = po.content_id AND m.role = 'photo' ORDER BY m.position, m.id LIMIT 1), '')::text AS cover_thumb_key,
       search_snippet(po.caption, to_tsquery('english', @marks::text), 35, 15)::text AS snippet
FROM posts po
JOIN profiles pr ON pr.user_id = po.author_id
LEFT JOIN workshops w ON w.id = po.workshop_id, q
WHERE html_search_doc(po.caption) @@ q.q
  AND po.content_id IN (SELECT id FROM visible_contents(@viewer::bigint, @field::text))
ORDER BY ts_rank_cd(html_search_doc(po.caption), q.q) DESC, po.created_at DESC, po.id DESC
LIMIT @lim OFFSET @off;

-- name: SearchWorkshops :many
WITH q AS (SELECT to_tsquery('english', @query::text) AS q)
SELECT w.id, w.slug, w.name, w.description, w.visibility, w.logo_key, w.fields,
       coalesce(p.handle, '')::text AS owner_handle, coalesce(p.display_name, '')::text AS owner_name
FROM workshops w
LEFT JOIN workshop_members om ON om.workshop_id = w.id AND om.role = 'owner'
LEFT JOIN profiles p ON p.user_id = om.user_id, q
WHERE workshop_search_doc(w.name, w.slug, w.description) @@ q.q AND (@field::text = '' OR @field::text = ANY(w.fields))
  AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint))
ORDER BY ts_rank_cd(workshop_search_doc(w.name, w.slug, w.description), q.q) DESC, w.created_at DESC, w.id DESC
LIMIT @lim OFFSET @off;

-- name: SearchPeople :many
WITH q AS (SELECT to_tsquery('english', @query::text) AS q)
SELECT pr.handle::text AS handle, pr.display_name, pr.bio
FROM profiles pr, q
WHERE pr.handle IS NOT NULL AND profile_search_doc(pr.handle, pr.display_name, pr.bio) @@ q.q
ORDER BY ts_rank_cd(profile_search_doc(pr.handle, pr.display_name, pr.bio), q.q) DESC, pr.created_at DESC
LIMIT @lim OFFSET @off;
