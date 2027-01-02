-- name: CreateAsset :one
INSERT INTO assets (workshop_id, kind, name, brand, model, year, serial, notes, status, quantity,
                    owner_name, owner_address, owner_contact, created_by, service_id, field,
                    unit, part_number, spec, equivalents, location, min_stock, origin, people_only,
                    vehicle_type, generation, engine_code, distance_unit)
VALUES (@workshop_id, @kind, @name, @brand, @model, sqlc.narg(year), @serial, @notes, sqlc.narg(status), sqlc.narg(quantity),
        @owner_name, @owner_address, @owner_contact, @created_by, sqlc.narg(service_id), @field,
        @unit, @part_number, @spec, @equivalents, @location, sqlc.narg(min_stock), sqlc.narg(origin), @people_only,
        sqlc.narg(vehicle_type), @generation, @engine_code, sqlc.narg(distance_unit))
RETURNING *;

-- name: GetAsset :one
SELECT * FROM assets WHERE id = $1;

-- name: GetAssetForUpdate :one
SELECT * FROM assets WHERE id = $1 FOR UPDATE;

-- name: UpdateAsset :one
-- Quantity is not changed here: stock moves through AddStockMovement.
UPDATE assets
SET name = @name, brand = @brand, model = @model, year = sqlc.narg(year), serial = @serial,
    notes = @notes, status = sqlc.narg(status),
    owner_name = @owner_name, owner_address = @owner_address, owner_contact = @owner_contact,
    service_id = sqlc.narg(service_id), field = @field, people_only = @people_only,
    unit = @unit, part_number = @part_number, spec = @spec, equivalents = @equivalents, location = @location,
    min_stock = sqlc.narg(min_stock), origin = sqlc.narg(origin),
    vehicle_type = sqlc.narg(vehicle_type), generation = @generation, engine_code = @engine_code, distance_unit = sqlc.narg(distance_unit), updated_at = now()
WHERE id = @id
RETURNING *;

-- name: DeleteAsset :exec
DELETE FROM assets WHERE id = $1;

-- name: ListWorkshopAssets :many
-- One page of a workshop's items. kind '' means every kind the viewer
-- may see; for visitors (not members) parts are left out, and what is only
-- for the workshop's people.
-- words: search words (LIKE-escaped), each must appear in the name, brand,
-- model or serial, or in a tool unit's name or serial. status filters
-- devices, attention keeps tools with a unit needing attention (or past its
-- calibration date), due those to calibrate within 30 days or sooner, sent_out
-- the vehicles with parts out for work (members only), low the
-- parts that ran out or fell below their minimum, service_id
-- the repairs done under one service (0: any).
SELECT a.*,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key,
       (SELECT count(*) FROM media p WHERE p.content_id = a.content_id AND p.role = 'photo')::int AS photo_count,
       (SELECT count(*) FROM asset_units u WHERE u.asset_id = a.id)::int AS unit_count,
       (SELECT count(*) FROM asset_units u WHERE u.asset_id = a.id
          AND u.condition IN ('needs_calibration', 'partly_working', 'broken', 'in_repair'))::int AS units_needing_attention,
       (SELECT count(*) FROM asset_units u WHERE u.asset_id = a.id AND calibration_overdue(u.calibration_due, u.condition))::int AS units_overdue,
       (SELECT min(u.calibration_due) FROM asset_units u WHERE u.asset_id = a.id AND u.condition <> 'retired')::date AS calibration_due,
       (SELECT count(*) FROM help_requests h WHERE h.asset_id = a.id AND h.closed_at IS NULL)::int AS open_help,
       EXISTS (SELECT 1 FROM log_drafts d WHERE d.asset_id = a.id)::boolean AS notes_open,
       (SELECT count(*) FROM item_jobs j WHERE j.asset_id = a.id AND j.status <> 'not_needed')::int AS jobs,
       (SELECT count(*) FROM item_jobs j WHERE j.asset_id = a.id AND j.status = 'done')::int AS jobs_done,
       (SELECT count(*) FROM sent_out s WHERE s.asset_id = a.id AND @members::boolean
          AND EXISTS (SELECT 1 FROM sent_out_parts t WHERE t.sent_out_id = s.id AND t.state = 'out'))::int AS sent_open,
       (SELECT count(*) FROM sent_out s WHERE s.asset_id = a.id AND @members::boolean AND s.promised_on < (now() AT TIME ZONE 'UTC')::date
          AND EXISTS (SELECT 1 FROM sent_out_parts t WHERE t.sent_out_id = s.id AND t.state = 'out'))::int AS sent_overdue,
       count(*) OVER ()::int AS total_rows
FROM assets a
WHERE a.workshop_id = @workshop_id
  AND (@kind::text = '' OR a.kind = @kind::text)
  AND in_field(a.field, @field::text)
  AND (@members::boolean OR (a.kind <> 'part' AND NOT a.people_only))
  AND NOT EXISTS (
      SELECT 1 FROM unnest(@words::text[]) w
      WHERE concat_ws(' ', a.name, a.brand, a.model, a.generation, a.engine_code, a.serial, a.part_number, a.spec, a.equivalents, a.location,
                      (SELECT string_agg(u.label || ' ' || u.serial, ' ') FROM asset_units u WHERE u.asset_id = a.id),
                      (SELECT concat_ws(' ', v.plate, replace(v.plate, ' ', ''), v.vin, v.engine_no, v.gearbox_no, v.body_no, v.other)
                       FROM vehicle_identities v WHERE v.asset_id = a.id AND @members::boolean),
                      (SELECT string_agg(concat_ws(' ', b.name, b.origin, b.stored_at), ' ') FROM removed_parts b WHERE b.asset_id = a.id AND @members::boolean))
            NOT ILIKE '%' || w || '%' ESCAPE '\')
  AND (@status::text = '' OR a.status = @status::text)
  AND (@outcome::text = '' OR a.outcome = @outcome::text OR (@outcome::text = 'unrecorded' AND a.kind = 'device' AND a.status = 'done' AND a.outcome IS NULL))
  AND (@service_id::bigint = 0 OR a.service_id = @service_id::bigint)
  AND (NOT @open_only::boolean OR (a.kind = 'device' AND a.status <> 'done') OR (a.kind = 'project' AND a.status <> 'working'))
  AND (NOT @attention::boolean OR EXISTS (
      SELECT 1 FROM asset_units u WHERE u.asset_id = a.id
        AND (u.condition IN ('needs_calibration', 'partly_working', 'broken', 'in_repair') OR calibration_overdue(u.calibration_due, u.condition))))
  AND (NOT @due::boolean OR EXISTS (
      SELECT 1 FROM asset_units u WHERE u.asset_id = a.id AND u.condition <> 'retired' AND u.calibration_due <= (now() AT TIME ZONE 'UTC')::date + 30))
  AND (NOT @sent_out::boolean OR EXISTS (SELECT 1 FROM sent_out_parts t WHERE t.asset_id = a.id AND t.state = 'out'))
  AND (NOT @low::boolean OR (a.kind = 'part' AND a.quantity < coalesce(a.min_stock, 0.001)))
ORDER BY a.updated_at DESC, a.id DESC
LIMIT @max_rows OFFSET @skip_rows;

-- name: CountWorkshopAssets :many
-- How many of each kind (matching the search words), for the filter tabs.
SELECT a.kind, count(*)::int AS n FROM assets a
WHERE a.workshop_id = @workshop_id AND (@members::boolean OR (a.kind <> 'part' AND NOT a.people_only)) AND in_field(a.field, @field::text)
  AND NOT EXISTS (
      SELECT 1 FROM unnest(@words::text[]) w
      WHERE concat_ws(' ', a.name, a.brand, a.model, a.generation, a.engine_code, a.serial, a.part_number, a.spec, a.equivalents, a.location,
                      (SELECT string_agg(u.label || ' ' || u.serial, ' ') FROM asset_units u WHERE u.asset_id = a.id),
                      (SELECT concat_ws(' ', v.plate, replace(v.plate, ' ', ''), v.vin, v.engine_no, v.gearbox_no, v.body_no, v.other)
                       FROM vehicle_identities v WHERE v.asset_id = a.id AND @members::boolean),
                      (SELECT string_agg(concat_ws(' ', b.name, b.origin, b.stored_at), ' ') FROM removed_parts b WHERE b.asset_id = a.id AND @members::boolean))
            NOT ILIKE '%' || w || '%' ESCAPE '\')
GROUP BY a.kind;

-- ---- photos --------------------------------------------------------------------

-- An item's photos are media on its content (role photo), in position order.

-- name: ListAssetPhotos :many
SELECT m.id, a.id AS asset_id, m.key::text AS key, m.thumb_key::text AS thumb_key, coalesce(m.width, 0)::int AS width,
       coalesce(m.height, 0)::int AS height, m.caption, m.position, m.created_by, m.created_at
FROM assets a JOIN media m ON m.content_id = a.content_id AND m.role = 'photo'
WHERE a.id = $1 ORDER BY m.position, m.id;

-- name: CountAssetPhotos :one
SELECT count(*)::int FROM assets a JOIN media m ON m.content_id = a.content_id AND m.role = 'photo' WHERE a.id = $1;

-- name: AddAssetPhoto :one
INSERT INTO media (content_id, role, key, thumb_key, width, height, caption, position, created_by)
SELECT a.content_id, 'photo', @key::text, @thumb_key::text, @width::int, @height::int, @caption,
       (SELECT coalesce(max(q.position), 0) + 1 FROM media q WHERE q.content_id = a.content_id AND q.role = 'photo'), @created_by
FROM assets a WHERE a.id = @asset_id
RETURNING id, @asset_id::bigint AS asset_id, key::text AS key, thumb_key::text AS thumb_key, coalesce(width, 0)::int AS width,
          coalesce(height, 0)::int AS height, caption, position, created_by, created_at;

-- name: DeleteAssetPhoto :one
DELETE FROM media m USING assets a
WHERE m.id = @id AND a.id = @asset_id AND m.content_id = a.content_id AND m.role = 'photo'
RETURNING m.key::text AS key, m.thumb_key::text AS thumb_key;

-- name: SetAssetPhotoCaption :execrows
UPDATE media m SET caption = @caption FROM assets a
WHERE m.id = @id AND a.id = @asset_id AND m.content_id = a.content_id AND m.role = 'photo';

-- name: MoveAssetPhotoFirst :exec
-- Make a photo the cover.
UPDATE media m SET position = (SELECT coalesce(min(q.position), 0) - 1 FROM media q WHERE q.content_id = a.content_id AND q.role = 'photo')
FROM assets a
WHERE m.id = @id AND a.id = @asset_id AND m.content_id = a.content_id AND m.role = 'photo';

-- name: SetAssetPhotoOrder :exec
-- Put the photos in the given order: the first id becomes the cover.
UPDATE media m SET position = o.ord::int
FROM unnest(@ids::bigint[]) WITH ORDINALITY AS o(id, ord), assets a
WHERE m.id = o.id AND a.id = @asset_id AND m.content_id = a.content_id AND m.role = 'photo';

-- name: ListAllAssetPhotoKeys :many
-- Files to remove after an asset is deleted.
SELECT m.key::text AS key, m.thumb_key::text AS thumb_key
FROM assets a JOIN media m ON m.content_id = a.content_id AND m.role = 'photo' WHERE a.id = $1;

-- name: TouchAsset :exec
UPDATE assets SET updated_at = now() WHERE id = $1;

-- ---- stock ---------------------------------------------------------------------

-- name: AddStockMovement :one
-- created_at NULL: now; else when the parts were used (a back-dated entry).
INSERT INTO stock_movements (asset_id, delta, reason, device_id, log_entry_id, job_id, created_by, cost, currency, shop, created_at)
VALUES (@asset_id, @delta, @reason, sqlc.narg(device_id), sqlc.narg(log_entry_id), sqlc.narg(job_id), @created_by, sqlc.narg(cost), sqlc.narg(currency), @shop, coalesce(sqlc.narg(created_at), now()))
RETURNING *;

-- name: SetStockPrice :execrows
-- What parts added to the stock cost, recorded or corrected later (cost
-- NULL: not known). Not those on a receipt: the receipt says it.
UPDATE stock_movements SET cost = sqlc.narg(cost), currency = sqlc.narg(currency), shop = @shop
WHERE id = @id AND asset_id = @asset_id AND delta > 0 AND receipt_id IS NULL;

-- name: PartPrice :one
-- A part's prices: the last purchase, and the average over all purchases in
-- its currency. No row: no price recorded.
SELECT l.cost::bigint AS last_cost, l.delta AS last_quantity, l.shop AS last_shop, l.created_at AS last_at, l.currency::text AS currency,
       (SELECT sum(b.cost) FROM stock_movements b WHERE b.asset_id = l.asset_id AND b.currency = l.currency)::bigint AS total_cost,
       (SELECT sum(b.delta) FROM stock_movements b WHERE b.asset_id = l.asset_id AND b.currency = l.currency)::numeric AS total_quantity
FROM stock_movements l
WHERE l.asset_id = $1 AND l.cost IS NOT NULL
ORDER BY l.created_at DESC, l.id DESC LIMIT 1;

-- name: LastPrices :many
-- What each of these parts cost when last bought (parts without a price are
-- left out).
SELECT DISTINCT ON (m.asset_id) m.asset_id, m.cost::bigint AS cost, m.delta AS quantity, m.currency::text AS currency
FROM stock_movements m
WHERE m.asset_id = ANY(@ids::bigint[]) AND m.cost IS NOT NULL
ORDER BY m.asset_id, m.created_at DESC, m.id DESC;

-- name: PartsUsedCosts :many
-- What the parts that went into a job cost, per currency; '' the parts used
-- without a price (parts: how many different ones).
SELECT coalesce(u.currency, '')::text AS currency, coalesce(sum(u.cost), 0)::bigint AS cost, count(DISTINCT m.asset_id)::int AS parts
FROM stock_movements m
LEFT JOIN LATERAL stock_use_cost(m.asset_id, m.created_at, m.id, -m.delta) u ON true
WHERE m.device_id = $1
GROUP BY 1 ORDER BY 1;

-- name: ApplyStockDelta :one
-- Below zero is allowed: used before it was counted.
UPDATE assets SET quantity = quantity + @delta::numeric, updated_at = now()
WHERE id = @id AND kind = 'part'
RETURNING quantity::numeric AS quantity;


-- name: ListSitemapAssets :many
-- Repairs, projects and tools search engines may list (the view says which).
SELECT id, kind, updated_at, workshop_slug FROM findable_items
ORDER BY id
LIMIT @max_rows OFFSET @skip_rows;

-- name: CountSitemapAssets :one
SELECT count(*)::int FROM findable_items;

-- name: ItemIsFindable :one
SELECT EXISTS (SELECT 1 FROM findable_items WHERE id = @id)::boolean;

-- name: ListSitemapStories :many
-- "Read from the start" of those whose logbook is longer than their own page
-- shows: every part is a page, changed when an entry in it did.
WITH size AS (SELECT @part_size::int AS n), entries AS (
    SELECT e.asset_id, greatest(e.created_at, e.updated_at) AS changed, count(*) OVER (PARTITION BY e.asset_id) AS total,
           row_number() OVER (PARTITION BY e.asset_id ORDER BY e.worked_at, e.id) - 1 AS before
    FROM asset_log_entries e WHERE e.asset_id IN (SELECT i.id FROM findable_items i)
), parts AS (
    SELECT e.asset_id, e.before / size.n + 1 AS part, e.changed FROM entries e, size WHERE e.total > size.n
)
SELECT f.id, f.kind, f.workshop_slug, p.part::int AS part, max(p.changed)::timestamptz AS updated_at
FROM findable_items f JOIN parts p ON p.asset_id = f.id
GROUP BY f.id, f.kind, f.workshop_slug, p.part
ORDER BY f.id, p.part
LIMIT @max_rows OFFSET @skip_rows;

-- name: CountSitemapStories :one
WITH size AS (SELECT @part_size::int AS n), logs AS (
    SELECT e.asset_id, count(*) AS total FROM asset_log_entries e WHERE e.asset_id IN (SELECT i.id FROM findable_items i) GROUP BY e.asset_id
), parts AS (
    SELECT (logs.total + size.n - 1) / size.n AS parts FROM logs, size WHERE logs.total > size.n
)
SELECT coalesce(sum(parts.parts), 0)::int FROM parts;

-- ---- tool units ------------------------------------------------------------------

-- name: ListAssetUnits :many
SELECT * FROM asset_units WHERE asset_id = $1 ORDER BY position, id;

-- name: AddAssetUnit :one
INSERT INTO asset_units (asset_id, label, serial, condition, condition_note, position)
VALUES (@asset_id, @label, @serial, @condition, @condition_note,
        (SELECT coalesce(max(q.position), 0) + 1 FROM asset_units q WHERE q.asset_id = @asset_id))
RETURNING *;

-- name: UpdateAssetUnit :one
UPDATE asset_units SET label = @label, serial = @serial, condition = @condition,
       condition_note = @condition_note, updated_at = now()
WHERE id = @id AND asset_id = @asset_id
RETURNING *;

-- name: DeleteAssetUnit :execrows
DELETE FROM asset_units WHERE id = @id AND asset_id = @asset_id;

-- name: CountAssetUnits :one
SELECT count(*)::int FROM asset_units WHERE asset_id = $1;

-- ---- logbook ---------------------------------------------------------------------


-- name: AddAssetLogEntry :one
-- worked_at NULL: now.
INSERT INTO asset_log_entries (asset_id, body, status, created_by, title, milestone, worked_at, job_id, finished_job, minutes, odometer, odometer_unit)
VALUES (@asset_id, @body, sqlc.narg(status), @created_by, @title, @milestone, sqlc.narg(worked_at), sqlc.narg(job_id), @finished_job, sqlc.narg(minutes), sqlc.narg(odometer), sqlc.narg(odometer_unit))
RETURNING *;

-- name: MoveEntryParts :exec
-- The parts an entry used were used when its work was done.
UPDATE stock_movements SET created_at = @worked_at WHERE log_entry_id = @entry_id;

-- name: EntryDetails :many
-- What every list of entries shows beside the text. hours_shown: visitors may
-- see how long it took.
SELECT e.id, e.title, e.milestone, e.worked_at, coalesce(e.job_id, 0)::bigint AS job_id, coalesce(j.name, '')::text AS job_name,
       e.finished_job, coalesce(e.minutes, 0)::int AS minutes, e.odometer, e.odometer_unit, coalesce(w.show_hours, false)::boolean AS hours_shown
FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
LEFT JOIN item_jobs j ON j.id = e.job_id LEFT JOIN workshops w ON w.id = a.workshop_id
WHERE e.id = ANY(@ids::bigint[]);

-- name: LatestOdometer :one
-- What a vehicle's odometer showed last, by when the work was done.
SELECT e.odometer::int AS value, e.odometer_unit::text AS unit, e.worked_at FROM asset_log_entries e
WHERE e.asset_id = $1 AND e.odometer IS NOT NULL ORDER BY e.worked_at DESC, e.id DESC LIMIT 1;

-- name: SetOutcome :one
-- How a repair ended and its three lines. outcome NULL: not recorded.
UPDATE assets SET outcome = sqlc.narg(outcome), outcome_reason = @outcome_reason, symptom = @symptom, cause = @cause, fix = @fix, updated_at = now()
WHERE id = @id AND kind = 'device'
RETURNING *;

-- name: GetAssetLogEntry :one
SELECT * FROM asset_log_entries WHERE id = @id AND asset_id = @asset_id;

-- name: UpdateAssetLogEntry :one
UPDATE asset_log_entries SET body = @body, title = @title, milestone = @milestone, worked_at = @worked_at,
    job_id = sqlc.narg(job_id), finished_job = @finished_job, minutes = sqlc.narg(minutes),
    odometer = sqlc.narg(odometer), odometer_unit = sqlc.narg(odometer_unit), updated_at = now()
WHERE id = @id AND asset_id = @asset_id
RETURNING *;

-- name: DeleteAssetLogEntry :execrows
DELETE FROM asset_log_entries WHERE id = @id AND asset_id = @asset_id;

-- name: SetAssetStatus :exec
UPDATE assets SET status = @status, updated_at = now() WHERE id = @id AND kind IN ('device', 'project');

-- name: ListWorkshopLog :many
-- The latest logbook entries of a workshop's devices and tools, for its feed.
SELECT e.id, e.body, e.status, e.created_at,
       a.id AS asset_id, a.kind AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.name AS asset_name,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM asset_log_entries e
JOIN assets a ON a.id = e.asset_id
LEFT JOIN profiles p ON p.user_id = e.created_by
WHERE a.workshop_id = @workshop_id AND (@members::boolean OR NOT a.people_only) AND a.kind IN ('device', 'tool', 'project')
ORDER BY e.created_at DESC, e.id DESC
LIMIT @max_rows;

-- ---- parts used on devices ------------------------------------------------------------



-- name: GetWorkshopDevice :one
SELECT id, name, kind FROM assets WHERE id = @id AND workshop_id = @workshop_id AND kind IN ('device', 'project', 'tool');

-- ---- documents ----------------------------------------------------------------------

-- An item's documents are media on its content (role document): a file
-- (key) or a link (url); the caption is the title.

-- name: ListAssetDocuments :many
SELECT m.id, a.id AS asset_id, m.caption AS title, m.url, m.key AS file_key, m.size AS file_size, m.created_by, m.created_at, m.public
FROM assets a JOIN media m ON m.content_id = a.content_id AND m.role = 'document'
WHERE a.id = $1 ORDER BY m.created_at, m.id;

-- name: CountAssetDocuments :one
SELECT count(*)::int FROM assets a JOIN media m ON m.content_id = a.content_id AND m.role = 'document' WHERE a.id = $1;

-- name: AddAssetDocument :one
INSERT INTO media (content_id, role, caption, url, key, size, created_by, public)
SELECT a.content_id, 'document', @title, sqlc.narg(url), sqlc.narg(file_key), sqlc.narg(file_size), @created_by, @public
FROM assets a WHERE a.id = @asset_id
RETURNING id, @asset_id::bigint AS asset_id, caption AS title, url, key AS file_key, size AS file_size, created_by, created_at, public;

-- name: ShowAssetDocument :one
-- Whether visitors see a link too. is_file: one that cannot be shown.
UPDATE media m SET public = @public AND m.url IS NOT NULL
FROM assets a WHERE m.id = @id AND a.id = @asset_id AND m.content_id = a.content_id AND m.role = 'document'
RETURNING (m.key IS NOT NULL)::boolean AS is_file;

-- name: DeleteAssetDocument :one
DELETE FROM media m USING assets a
WHERE m.id = @id AND a.id = @asset_id AND m.content_id = a.content_id AND m.role = 'document'
RETURNING m.key AS file_key;

-- name: ListAllAssetDocumentKeys :many
-- Files to remove after an asset is deleted.
SELECT m.key::text AS file_key FROM assets a JOIN media m ON m.content_id = a.content_id AND m.role = 'document'
WHERE a.id = $1 AND m.key IS NOT NULL;

-- name: GetWorkshopPartForUpdate :one
-- A part of the workshop, locked while its stock changes.
SELECT * FROM assets WHERE id = @id AND workshop_id = @workshop_id AND kind = 'part' FOR UPDATE;

-- name: ListLogEntryParts :many
-- What was taken out and fitted in these logbook entries, a line per place.
-- shown: whether visitors see it (the workshop's setting). stock: of a part
-- from the stock, now.
SELECT l.id, l.entry_id, coalesce(l.part_id, 0)::bigint AS part_id, coalesce(a.name, l.name)::text AS name,
       coalesce(a.part_number, l.part_number)::text AS part_number, l.quantity, l.unit, l.place, l.removed, coalesce(l.origin, '')::text AS origin,
       coalesce(a.quantity, 0)::numeric AS stock, coalesce(w.show_parts, false)::boolean AS shown
FROM asset_log_parts l
JOIN assets i ON i.id = l.asset_id
LEFT JOIN workshops w ON w.id = i.workshop_id
LEFT JOIN assets a ON a.id = l.part_id
WHERE l.entry_id = ANY(@ids::bigint[])
ORDER BY l.entry_id, l.id;

-- name: AddLogEntryPart :one
INSERT INTO asset_log_parts (entry_id, asset_id, part_id, name, part_number, quantity, unit, place, removed, origin)
VALUES (@entry_id, @asset_id, sqlc.narg(part_id), @name, @part_number, @quantity, @unit, @place, @removed, sqlc.narg(origin))
RETURNING id;

-- name: ClearLogEntryParts :exec
DELETE FROM asset_log_parts WHERE entry_id = $1;

-- name: ListFittedParts :many
-- Everything taken out of and fitted to an item, in the order of the work.
SELECT l.id, l.entry_id, e.worked_at, coalesce(l.part_id, 0)::bigint AS part_id, coalesce(a.name, l.name)::text AS name,
       coalesce(a.part_number, l.part_number)::text AS part_number, l.quantity, l.unit, l.place, l.removed, coalesce(l.origin, '')::text AS origin
FROM asset_log_parts l
JOIN asset_log_entries e ON e.id = l.entry_id
LEFT JOIN assets a ON a.id = l.part_id
WHERE l.asset_id = @asset_id
ORDER BY e.worked_at DESC, e.id DESC, l.id
LIMIT @max_rows;

-- ---- logbook photos -------------------------------------------------------------------

-- A logbook entry's photos are media on its content (role photo), oldest first.

-- name: ListLogEntryPhotos :many
SELECT m.id, e.id AS entry_id, e.asset_id, m.key::text AS key, m.thumb_key::text AS thumb_key, coalesce(m.width, 0)::int AS width,
       coalesce(m.height, 0)::int AS height, m.created_by, m.created_at, m.caption, m.scene
FROM asset_log_entries e JOIN media m ON m.content_id = e.content_id AND m.role = 'photo'
WHERE e.id = ANY(@ids::bigint[]) ORDER BY e.id, m.position, m.id;

-- name: CountLogEntryPhotos :one
SELECT count(*)::int FROM asset_log_entries e JOIN media m ON m.content_id = e.content_id AND m.role = 'photo' WHERE e.id = $1;

-- name: AddLogEntryPhoto :one
-- A photo uploaded for the entry, or one of a working note's (already
-- stored, on no content yet): it goes on the entry.
-- It goes after the entry's photos (they are shown in position order).
INSERT INTO media (content_id, role, key, thumb_key, width, height, caption, created_by, position)
SELECT e.content_id, 'photo', @key::text, @thumb_key::text, @width::int, @height::int, @caption, @created_by,
       (SELECT coalesce(max(q.position), -1) + 1 FROM media q WHERE q.content_id = e.content_id AND q.role = 'photo')
FROM asset_log_entries e WHERE e.id = @entry_id AND e.asset_id = @asset_id
ON CONFLICT (key) DO UPDATE SET content_id = EXCLUDED.content_id, caption = EXCLUDED.caption, position = EXCLUDED.position, created_at = now()
WHERE media.content_id IS NULL
RETURNING id, @entry_id::bigint AS entry_id, @asset_id::bigint AS asset_id, key::text AS key, thumb_key::text AS thumb_key,
          coalesce(width, 0)::int AS width, coalesce(height, 0)::int AS height, created_by, created_at, caption, scene;

-- name: GetLogEntryPhoto :one
-- One photo of an entry (to draw on it, or change its drawing).
SELECT m.id, m.key::text AS key, m.thumb_key::text AS thumb_key, m.scene
FROM media m JOIN asset_log_entries e ON e.content_id = m.content_id
WHERE m.id = @id AND e.id = @entry_id AND m.role = 'photo';

-- name: SetMediaScene :exec
UPDATE media SET scene = true WHERE id = $1;

-- name: ReplaceLogEntryPhoto :one
-- A drawing changed: the photo takes the new picture in its place (its
-- position stays, and its caption unless another is given); the old files go (returned).
WITH old AS (
    SELECT m.id, m.key, m.thumb_key FROM media m JOIN asset_log_entries e ON e.content_id = m.content_id
    WHERE m.id = @id AND e.id = @entry_id AND m.role = 'photo'
    FOR UPDATE OF m
)
UPDATE media m SET key = @key::text, thumb_key = @thumb_key::text, width = @width::int, height = @height::int, scene = true,
       caption = coalesce(sqlc.narg(caption), m.caption)
FROM old WHERE m.id = old.id
RETURNING m.caption, old.key::text AS old_key, old.thumb_key::text AS old_thumb_key;

-- name: DeleteLogEntryPhoto :one
DELETE FROM media m USING asset_log_entries e
WHERE m.id = @id AND e.id = @entry_id AND m.content_id = e.content_id AND m.role = 'photo'
RETURNING m.key::text AS key, m.thumb_key::text AS thumb_key;

-- name: ListLogPhotoKeysOfEntry :many
SELECT m.key::text AS key, m.thumb_key::text AS thumb_key
FROM asset_log_entries e JOIN media m ON m.content_id = e.content_id AND m.role = 'photo' WHERE e.id = $1;

-- name: ListLogPhotoKeysOfAsset :many
SELECT m.key::text AS key, m.thumb_key::text AS thumb_key
FROM asset_log_entries e JOIN media m ON m.content_id = e.content_id AND m.role = 'photo' WHERE e.asset_id = $1;

-- name: SetLogPhotoCaption :execrows
UPDATE media m SET caption = @caption FROM asset_log_entries e
WHERE m.id = @id AND e.id = @entry_id AND m.content_id = e.content_id AND m.role = 'photo';

-- ---- logbook attachments --------------------------------------------------------------

-- A logbook entry's attachments are media on its content (role document), oldest first.

-- name: ListLogEntryAttachments :many
SELECT m.id, e.id AS entry_id, e.asset_id, m.caption AS name, m.key::text AS key, coalesce(m.size, 0)::bigint AS size, m.created_by, m.created_at
FROM asset_log_entries e JOIN media m ON m.content_id = e.content_id AND m.role = 'document'
WHERE e.id = ANY(@ids::bigint[]) AND m.key IS NOT NULL ORDER BY e.id, m.id;

-- name: CountLogEntryAttachments :one
SELECT count(*)::int FROM asset_log_entries e JOIN media m ON m.content_id = e.content_id AND m.role = 'document' WHERE e.id = $1;

-- name: AddLogEntryAttachment :one
INSERT INTO media (content_id, role, key, size, caption, created_by)
SELECT e.content_id, 'document', @key::text, @size::bigint, @name, @created_by
FROM asset_log_entries e WHERE e.id = @entry_id AND e.asset_id = @asset_id
RETURNING id, @entry_id::bigint AS entry_id, @asset_id::bigint AS asset_id, caption AS name, key::text AS key, coalesce(size, 0)::bigint AS size, created_by, created_at;

-- name: DeleteLogEntryAttachment :one
DELETE FROM media m USING asset_log_entries e
WHERE m.id = @id AND e.id = @entry_id AND m.content_id = e.content_id AND m.role = 'document'
RETURNING m.key::text AS key;

-- name: ListLogAttachmentKeysOfEntry :many
SELECT m.key::text AS key
FROM asset_log_entries e JOIN media m ON m.content_id = e.content_id AND m.role = 'document' WHERE e.id = $1 AND m.key IS NOT NULL;

-- name: ListLogAttachmentKeysOfAsset :many
SELECT m.key::text AS key
FROM asset_log_entries e JOIN media m ON m.content_id = e.content_id AND m.role = 'document' WHERE e.asset_id = $1 AND m.key IS NOT NULL;

-- name: ListLogEntryMovements :many
-- An entry's stock movements, to change the parts it used.
SELECT id, asset_id, (-delta)::numeric AS quantity FROM stock_movements WHERE log_entry_id = $1 ORDER BY id;

-- name: SetStockMovementDelta :exec
UPDATE stock_movements SET delta = @delta WHERE id = @id;

-- name: DeleteStockMovement :exec
DELETE FROM stock_movements WHERE id = $1;

-- name: SetLogEntryStatus :exec
UPDATE asset_log_entries SET status = sqlc.narg(status), updated_at = now() WHERE id = @id AND asset_id = @asset_id;

-- name: LatestLogStatus :one
-- The repair status the logbook last recorded for a device.
SELECT status::text FROM asset_log_entries
WHERE asset_id = $1 AND status IS NOT NULL
ORDER BY worked_at DESC, id DESC LIMIT 1;

-- ---- pages of an item's lists (newest first; `before` = the last id already shown) ----------
-- A cursor rather than an offset: entries added meanwhile do not shift the
-- next page, so nothing is shown twice or skipped. `from` (logbook) starts
-- at an entry, for links to it.

-- name: ListAssetLogPage :many
SELECT e.id, e.body, e.status, e.created_by, e.created_at, e.updated_at,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM asset_log_entries e
LEFT JOIN profiles p ON p.user_id = e.created_by
WHERE e.asset_id = @asset_id
  AND (@job_id::bigint = 0 OR e.job_id = @job_id)
  AND (@before::bigint = 0 OR (e.worked_at, e.id) < (SELECT b.worked_at, b.id FROM asset_log_entries b WHERE b.id = @before AND b.asset_id = @asset_id))
  AND (@from_id::bigint = 0 OR (e.worked_at, e.id) <= (SELECT f.worked_at, f.id FROM asset_log_entries f WHERE f.id = @from_id AND f.asset_id = @asset_id))
ORDER BY e.worked_at DESC, e.id DESC
LIMIT @max_rows;

-- name: ListAssetLogFromStart :many
-- The same entries, the oldest first: to read from the start.
SELECT e.id, e.body, e.status, e.created_by, e.created_at, e.updated_at,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM asset_log_entries e
LEFT JOIN profiles p ON p.user_id = e.created_by
WHERE e.asset_id = @asset_id
ORDER BY e.worked_at, e.id
LIMIT @max_rows OFFSET @skip;

-- name: CountAssetLog :one
-- job_id 0: all of them.
SELECT count(*)::int FROM asset_log_entries WHERE asset_id = @asset_id AND (@job_id::bigint = 0 OR job_id = @job_id);

-- name: ListAssetLogPhotosPage :many
-- Every photo of an item's logbook, newest first, with its entry.
SELECT p.id, e.id AS entry_id, e.asset_id, p.key::text AS key, p.thumb_key::text AS thumb_key, coalesce(p.width, 0)::int AS width,
       coalesce(p.height, 0)::int AS height, p.created_by, p.created_at, p.caption, e.worked_at AS entry_created_at
FROM media p
JOIN asset_log_entries e ON e.content_id = p.content_id
WHERE e.asset_id = @asset_id AND p.role = 'photo'
  AND (@before::bigint = 0 OR (e.worked_at, p.id) < (
      SELECT be.worked_at, b.id FROM media b JOIN asset_log_entries be ON be.content_id = b.content_id
      WHERE b.id = @before AND be.asset_id = @asset_id))
ORDER BY e.worked_at DESC, p.id DESC
LIMIT @max_rows;

-- name: CountAssetLogPhotos :one
SELECT count(*)::int FROM asset_log_entries e JOIN media m ON m.content_id = e.content_id AND m.role = 'photo' WHERE e.asset_id = $1;

-- name: ListStockMovementsPage :many
SELECT m.id, m.delta, m.reason, m.created_at, m.device_id, m.cost, m.currency, m.shop, m.receipt_id,
       coalesce(d.name, '')::text AS device_name, coalesce(d.kind, '')::text AS device_kind,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM stock_movements m
LEFT JOIN assets d ON d.id = m.device_id
LEFT JOIN profiles p ON p.user_id = m.created_by
WHERE m.asset_id = @asset_id
  AND (@before::bigint = 0 OR (m.created_at, m.id) < (SELECT b.created_at, b.id FROM stock_movements b WHERE b.id = @before AND b.asset_id = @asset_id))
ORDER BY m.created_at DESC, m.id DESC
LIMIT @max_rows;

-- name: CountStockMovements :one
SELECT count(*)::int FROM stock_movements WHERE asset_id = $1;

-- name: ListPartsUsedPage :many
-- Parts that went into a device or tool, newest first.
SELECT m.id, (-m.delta)::numeric AS quantity, a.unit, m.reason, m.created_at, m.asset_id AS part_id, a.name AS part_name,
       coalesce(u.cost, 0)::bigint AS cost, coalesce(u.currency, '')::text AS currency,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM stock_movements m
JOIN assets a ON a.id = m.asset_id
LEFT JOIN profiles p ON p.user_id = m.created_by
LEFT JOIN LATERAL stock_use_cost(m.asset_id, m.created_at, m.id, -m.delta) u ON true
WHERE m.device_id = @device_id
  AND (@before::bigint = 0 OR (m.created_at, m.id) < (SELECT b.created_at, b.id FROM stock_movements b WHERE b.id = @before AND b.device_id = @device_id))
ORDER BY m.created_at DESC, m.id DESC
LIMIT @max_rows;

-- name: PartsUsedTotals :one
-- How many uses, and of how many different parts, went into a device or tool.
SELECT count(*)::int AS uses, count(DISTINCT asset_id)::int AS parts FROM stock_movements WHERE device_id = $1;

-- ---- tools used in logbook entries --------------------------------------------------------

-- name: ListLogEntryTools :many
-- tool_id 0: no longer the workshop's, only its name is left.
SELECT t.entry_id, coalesce(t.tool_id, 0)::bigint AS tool_id, coalesce(a.name, t.name)::text AS tool_name
FROM asset_log_tools t LEFT JOIN assets a ON a.id = t.tool_id
WHERE t.entry_id = ANY(@ids::bigint[])
ORDER BY t.entry_id, t.id;

-- name: GetWorkshopTool :one
SELECT id, name FROM assets WHERE id = @id AND workshop_id = @workshop_id AND kind = 'tool';

-- name: AddLogEntryTool :exec
INSERT INTO asset_log_tools (entry_id, asset_id, tool_id) VALUES (@entry_id, @asset_id, @tool_id::bigint)
ON CONFLICT (entry_id, tool_id) DO NOTHING;

-- name: ClearLogEntryTools :exec
-- The workshop's tools; those it no longer has stay, by name.
DELETE FROM asset_log_tools WHERE entry_id = $1 AND tool_id IS NOT NULL;

-- name: CountLogEntryTools :one
SELECT count(*)::int FROM asset_log_tools WHERE entry_id = $1;

-- name: ListToolUsesPage :many
-- The jobs a tool was used on (logbook entries of other items), newest first;
-- for visitors not those on what is only for the workshop's people.
SELECT t.id, e.id AS entry_id, e.worked_at AS entry_created_at, e.body AS entry_body,
       a.id AS asset_id, a.name AS asset_name, a.kind AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type
FROM asset_log_tools t
JOIN asset_log_entries e ON e.id = t.entry_id
JOIN assets a ON a.id = t.asset_id
WHERE t.tool_id = @tool_id::bigint AND (@members::boolean OR NOT a.people_only)
  AND (@before::bigint = 0 OR (e.worked_at, t.id) < (
      SELECT be.worked_at, b.id FROM asset_log_tools b JOIN asset_log_entries be ON be.id = b.entry_id
      WHERE b.id = @before AND b.tool_id = @tool_id::bigint))
ORDER BY e.worked_at DESC, t.id DESC
LIMIT @max_rows;

-- name: CountToolUses :one
SELECT count(*)::int FROM asset_log_tools t JOIN assets a ON a.id = t.asset_id WHERE t.tool_id = @tool_id::bigint AND (@members::boolean OR NOT a.people_only);

-- ---- the workshop's logbook (all its devices and tools) -----------------------------------------

-- name: ListWorkshopLogPage :many
-- Logbook entries of a workshop's devices, projects and tools, newest first,
-- with their item; kind keeps one kind ('' every kind), open_only devices not
-- done and projects not working yet, with_photos entries that have photos. `before`: the last entry already shown.
SELECT e.id, e.body, e.status, e.created_by, e.created_at, e.updated_at,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle,
       a.id AS asset_id, a.kind AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type, a.field AS asset_field, a.name AS asset_name, coalesce(a.status, '')::text AS asset_status,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key
FROM asset_log_entries e
JOIN assets a ON a.id = e.asset_id
LEFT JOIN profiles p ON p.user_id = e.created_by
WHERE a.workshop_id = @workshop_id AND (@members::boolean OR NOT a.people_only) AND a.kind IN ('device', 'tool', 'project')
  AND (@kind::text = '' OR a.kind = @kind::text) AND in_field(e.field, @field::text)
  AND (NOT @open_only::boolean OR (a.kind = 'device' AND a.status <> 'done') OR (a.kind = 'project' AND a.status <> 'working'))
  AND (NOT @with_photos::boolean OR EXISTS (SELECT 1 FROM media lp WHERE lp.content_id = e.content_id AND lp.role = 'photo'))
  AND (@before::bigint = 0 OR (e.worked_at, e.id) < (
      SELECT b.worked_at, b.id FROM asset_log_entries b JOIN assets ba ON ba.id = b.asset_id
      WHERE b.id = @before AND ba.workshop_id = @workshop_id))
ORDER BY e.worked_at DESC, e.id DESC
LIMIT @max_rows;

-- name: CountWorkshopLog :one
SELECT count(*)::int FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
WHERE a.workshop_id = @workshop_id AND (@members::boolean OR NOT a.people_only) AND a.kind IN ('device', 'tool', 'project')
  AND (@kind::text = '' OR a.kind = @kind::text) AND in_field(e.field, @field::text)
  AND (NOT @open_only::boolean OR (a.kind = 'device' AND a.status <> 'done') OR (a.kind = 'project' AND a.status <> 'working'))
  AND (NOT @with_photos::boolean OR EXISTS (SELECT 1 FROM media lp WHERE lp.content_id = e.content_id AND lp.role = 'photo'));

-- ---- bill of materials (projects) --------------------------------------------------------

-- name: ListBOM :many
-- A project's parts: how many it needs, how many went into it so far and the stock.
SELECT b.id, b.part_id, a.name AS part_name, a.unit, a.part_number, b.quantity AS needed, b.note, coalesce(b.job_id, 0)::bigint AS job_id,
       coalesce(u.used, 0)::numeric AS used, coalesce(a.quantity, 0)::numeric AS stock
FROM asset_bom b JOIN assets a ON a.id = b.part_id
LEFT JOIN bom_use(ARRAY[@asset_id::bigint]) u ON u.line_id = b.id
WHERE b.asset_id = @asset_id::bigint
ORDER BY a.name, b.id;

-- name: SetBOMLine :one
-- Add a part to a project's BOM (for one of its jobs), or set how many it needs.
INSERT INTO asset_bom (asset_id, part_id, quantity, note, job_id) VALUES (@asset_id, @part_id, @quantity, @note, sqlc.narg(job_id))
ON CONFLICT (asset_id, part_id, job_id) DO UPDATE SET quantity = EXCLUDED.quantity,
    note = CASE WHEN EXCLUDED.note = '' THEN asset_bom.note ELSE EXCLUDED.note END
RETURNING id;

-- name: SetBOMQuantity :execrows
UPDATE asset_bom SET quantity = @quantity WHERE id = @id AND asset_id = @asset_id;

-- name: SetBOMNote :execrows
UPDATE asset_bom SET note = @note WHERE id = @id AND asset_id = @asset_id;

-- name: SetBOMJob :execrows
UPDATE asset_bom SET job_id = sqlc.narg(job_id) WHERE id = @id AND asset_id = @asset_id;

-- name: AddToBOM :exec
-- A logbook entry found parts needed: they add to the item's list (a new
-- line, or more of one already there; its note gains the entry's).
INSERT INTO asset_bom (asset_id, part_id, quantity, note, job_id) VALUES (@asset_id, @part_id, @quantity, @note, sqlc.narg(job_id))
ON CONFLICT (asset_id, part_id, job_id) DO UPDATE SET
    quantity = least(asset_bom.quantity + EXCLUDED.quantity, 100000),
    note = CASE WHEN EXCLUDED.note = '' OR position(EXCLUDED.note IN asset_bom.note) > 0 THEN asset_bom.note
                WHEN asset_bom.note = '' THEN EXCLUDED.note
                ELSE left(asset_bom.note || ', ' || EXCLUDED.note, 200) END;

-- name: TakeFromBOM :execrows
-- An entry's parts needed were changed or taken off: fewer on the list...
UPDATE asset_bom SET quantity = quantity - @quantity
WHERE asset_id = @asset_id AND part_id = @part_id AND job_id IS NOT DISTINCT FROM sqlc.narg(job_id) AND quantity > @quantity;

-- name: DropFromBOM :exec
-- ...or, when none would be left, the line goes.
DELETE FROM asset_bom WHERE asset_id = @asset_id AND part_id = @part_id AND job_id IS NOT DISTINCT FROM sqlc.narg(job_id) AND quantity <= @quantity;

-- name: ListLogEntryNeeded :many
-- The parts found needed in logbook entries (members only), with the part's name.
SELECT n.entry_id, n.part_id, a.name AS part_name, a.unit, n.quantity, n.note
FROM asset_log_needed n JOIN assets a ON a.id = n.part_id
WHERE n.entry_id = ANY(@entry_ids::bigint[])
ORDER BY n.entry_id, n.id;

-- name: AddLogEntryNeeded :exec
INSERT INTO asset_log_needed (entry_id, asset_id, part_id, quantity, note) VALUES (@entry_id, @asset_id, @part_id, @quantity, @note);

-- name: DeleteLogEntryNeeded :exec
DELETE FROM asset_log_needed WHERE entry_id = $1;

-- name: DeleteBOMLine :execrows
DELETE FROM asset_bom WHERE id = @id AND asset_id = @asset_id;

-- name: CountBOM :one
SELECT count(*)::int FROM asset_bom WHERE asset_id = $1;

-- name: ShoppingList :many
-- What to buy: for the workshop's open jobs (repairs not done, projects not
-- working yet), per part, what they still need (needed minus already used,
-- per job) against the stock; and what it takes to keep a part's minimum on
-- the shelf. Only parts that fall short. for_items: the jobs that still need
-- it, as JSON [{id, kind, name, short}].
WITH open AS (
    SELECT p.id FROM assets p
    WHERE p.workshop_id = @workshop_id
      AND ((p.kind = 'project' AND p.status <> 'working') OR (p.kind = 'device' AND p.status <> 'done'))
), still AS (
    SELECT b.part_id, b.asset_id, sum(greatest(b.quantity - coalesce(u.used, 0), 0)) AS short
    FROM asset_bom b
    LEFT JOIN bom_use(ARRAY(SELECT o.id FROM open o)) u ON u.line_id = b.id
    LEFT JOIN item_jobs j ON j.id = b.job_id
    WHERE b.asset_id IN (SELECT o.id FROM open o) AND coalesce(j.status, 'todo') <> 'not_needed'
    GROUP BY b.part_id, b.asset_id
)
SELECT a.id AS part_id, a.name AS part_name, a.unit, a.part_number, a.spec, a.equivalents, coalesce(a.quantity, 0)::numeric AS stock,
       coalesce(a.min_stock, 0)::numeric AS min_stock,
       coalesce(j.needed, 0)::numeric AS needed,
       (coalesce(j.needed, 0) + coalesce(a.min_stock, 0) - greatest(coalesce(a.quantity, 0), 0))::numeric AS to_buy,
       coalesce(j.for_items, '[]')::text AS for_items
FROM assets a
LEFT JOIN (
    SELECT s.part_id, sum(s.short) AS needed,
           json_agg(json_build_object('id', pr.id, 'kind', pr.kind, 'vehicle_type', coalesce(pr.vehicle_type, ''), 'name', pr.name, 'short', s.short) ORDER BY pr.name)::text AS for_items
    FROM still s JOIN assets pr ON pr.id = s.asset_id WHERE s.short > 0 GROUP BY s.part_id
) j ON j.part_id = a.id
WHERE a.workshop_id = @workshop_id AND a.kind = 'part'
  AND coalesce(j.needed, 0) + coalesce(a.min_stock, 0) > greatest(coalesce(a.quantity, 0), 0)
ORDER BY a.name;

-- name: ListBeforeAfter :many
-- For the entries that finished a repair or project (done, working) and
-- have a photo: that photo ("after") and the item's first one ("before"):
-- its earliest logbook photo from another entry, else its own cover.
SELECT e.id AS entry_id,
       aft.key AS after_key, aft.thumb_key AS after_thumb, aft.width AS after_width, aft.height AS after_height,
       bef.key AS before_key, bef.thumb_key AS before_thumb, bef.width AS before_width, bef.height AS before_height
FROM asset_log_entries e
JOIN LATERAL (
    SELECT p.key::text AS key, p.thumb_key::text AS thumb_key, coalesce(p.width, 0)::int AS width, coalesce(p.height, 0)::int AS height
    FROM media p WHERE p.content_id = e.content_id AND p.role = 'photo' ORDER BY p.position, p.id LIMIT 1
) aft ON true
JOIN LATERAL (
    SELECT x.key, x.thumb_key, x.width, x.height FROM (
        (SELECT p.key::text AS key, p.thumb_key::text AS thumb_key, coalesce(p.width, 0)::int AS width, coalesce(p.height, 0)::int AS height, 0 AS src
         FROM media p JOIN asset_log_entries pe ON pe.content_id = p.content_id
         WHERE pe.asset_id = e.asset_id AND pe.id <> e.id AND p.role = 'photo' AND p.created_at <= e.created_at ORDER BY p.created_at, p.id LIMIT 1)
        UNION ALL
        (SELECT ap.key::text, ap.thumb_key::text, coalesce(ap.width, 0)::int, coalesce(ap.height, 0)::int, 1 AS src
         FROM assets ia JOIN media ap ON ap.content_id = ia.content_id AND ap.role = 'photo'
         WHERE ia.id = e.asset_id ORDER BY ap.position, ap.id LIMIT 1)
    ) x ORDER BY x.src LIMIT 1
) bef ON true
WHERE e.id = ANY(@entry_ids::bigint[]) AND e.status IN ('done', 'working') AND bef.key <> aft.key;
