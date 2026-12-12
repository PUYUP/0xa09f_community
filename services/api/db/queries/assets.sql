-- name: CreateAsset :one
INSERT INTO assets (workshop_id, kind, name, brand, model, year, serial, notes, status, quantity,
                    owner_name, owner_address, owner_contact, created_by)
VALUES (@workshop_id, @kind, @name, @brand, @model, sqlc.narg(year), @serial, @notes, sqlc.narg(status), sqlc.narg(quantity),
        @owner_name, @owner_address, @owner_contact, @created_by)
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
    owner_name = @owner_name, owner_address = @owner_address, owner_contact = @owner_contact, updated_at = now()
WHERE id = @id
RETURNING *;

-- name: DeleteAsset :exec
DELETE FROM assets WHERE id = $1;

-- name: ListWorkshopAssets :many
-- One page of a workshop's inventory. kind '' means every kind the viewer
-- may see; parts are left out unless include_parts (members only).
-- words: search words (LIKE-escaped), each must appear in the name, brand,
-- model or serial, or in a tool unit's name or serial. status filters
-- devices, attention keeps tools with a unit needing attention.
SELECT a.*,
       coalesce((SELECT p.thumb_key FROM asset_photos p WHERE p.asset_id = a.id ORDER BY p.position, p.id LIMIT 1), '')::text AS cover_thumb_key,
       (SELECT count(*) FROM asset_photos p WHERE p.asset_id = a.id)::int AS photo_count,
       (SELECT count(*) FROM asset_units u WHERE u.asset_id = a.id)::int AS unit_count,
       (SELECT count(*) FROM asset_units u WHERE u.asset_id = a.id
          AND u.condition IN ('needs_calibration', 'partly_working', 'broken', 'in_repair'))::int AS units_needing_attention,
       count(*) OVER ()::int AS total_rows
FROM assets a
WHERE a.workshop_id = @workshop_id
  AND (@kind::text = '' OR a.kind = @kind::text)
  AND (NOT @inventory_only::boolean OR a.kind IN ('tool', 'part'))
  AND (a.kind <> 'part' OR @include_parts::boolean)
  AND NOT EXISTS (
      SELECT 1 FROM unnest(@words::text[]) w
      WHERE concat_ws(' ', a.name, a.brand, a.model, a.serial,
                      (SELECT string_agg(u.label || ' ' || u.serial, ' ') FROM asset_units u WHERE u.asset_id = a.id))
            NOT ILIKE '%' || w || '%' ESCAPE '\')
  AND (@status::text = '' OR a.status = @status::text)
  AND (NOT @open_only::boolean OR (a.kind = 'device' AND a.status <> 'done') OR (a.kind = 'project' AND a.status <> 'working'))
  AND (NOT @attention::boolean OR EXISTS (
      SELECT 1 FROM asset_units u WHERE u.asset_id = a.id
        AND u.condition IN ('needs_calibration', 'partly_working', 'broken', 'in_repair')))
ORDER BY a.updated_at DESC, a.id DESC
LIMIT @max_rows OFFSET @skip_rows;

-- name: CountWorkshopAssets :many
-- How many of each kind (matching the search words), for the filter tabs.
SELECT a.kind, count(*)::int AS n FROM assets a
WHERE a.workshop_id = @workshop_id AND (a.kind <> 'part' OR @include_parts::boolean)
  AND NOT EXISTS (
      SELECT 1 FROM unnest(@words::text[]) w
      WHERE concat_ws(' ', a.name, a.brand, a.model, a.serial,
                      (SELECT string_agg(u.label || ' ' || u.serial, ' ') FROM asset_units u WHERE u.asset_id = a.id))
            NOT ILIKE '%' || w || '%' ESCAPE '\')
GROUP BY a.kind;

-- ---- photos --------------------------------------------------------------------

-- name: ListAssetPhotos :many
SELECT * FROM asset_photos WHERE asset_id = $1 ORDER BY position, id;

-- name: CountAssetPhotos :one
SELECT count(*)::int FROM asset_photos WHERE asset_id = $1;

-- name: AddAssetPhoto :one
INSERT INTO asset_photos (asset_id, key, thumb_key, width, height, caption, position, created_by)
VALUES (@asset_id, @key, @thumb_key, @width, @height, @caption,
        (SELECT coalesce(max(q.position), 0) + 1 FROM asset_photos q WHERE q.asset_id = @asset_id), @created_by)
RETURNING *;

-- name: DeleteAssetPhoto :one
DELETE FROM asset_photos WHERE id = @id AND asset_id = @asset_id RETURNING key, thumb_key;

-- name: SetAssetPhotoCaption :execrows
UPDATE asset_photos SET caption = @caption WHERE id = @id AND asset_id = @asset_id;

-- name: MoveAssetPhotoFirst :exec
-- Make a photo the cover.
UPDATE asset_photos SET position = (SELECT coalesce(min(q.position), 0) - 1 FROM asset_photos q WHERE q.asset_id = @asset_id)
WHERE asset_photos.id = @id AND asset_photos.asset_id = @asset_id;

-- name: SetAssetPhotoOrder :exec
-- Put the photos in the given order: the first id becomes the cover.
UPDATE asset_photos SET position = o.ord::int
FROM unnest(@ids::bigint[]) WITH ORDINALITY AS o(id, ord)
WHERE asset_photos.id = o.id AND asset_photos.asset_id = @asset_id;

-- name: ListAllAssetPhotoKeys :many
-- Files to remove after an asset is deleted.
SELECT key, thumb_key FROM asset_photos WHERE asset_id = $1;

-- name: TouchAsset :exec
UPDATE assets SET updated_at = now() WHERE id = $1;

-- ---- stock ---------------------------------------------------------------------

-- name: AddStockMovement :one
INSERT INTO stock_movements (asset_id, delta, reason, device_id, log_entry_id, created_by)
VALUES (@asset_id, @delta, @reason, sqlc.narg(device_id), sqlc.narg(log_entry_id), @created_by)
RETURNING *;

-- name: ApplyStockDelta :one
-- Fails (CHECK quantity >= 0) rather than going below zero.
UPDATE assets SET quantity = quantity + @delta::int, updated_at = now()
WHERE id = @id AND kind = 'part'
RETURNING quantity::int;


-- name: ListSitemapAssets :many
-- Devices and tools of public workshops (parts are members only).
SELECT a.id, a.kind, a.updated_at, w.slug AS workshop_slug
FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE w.visibility = 'public' AND a.kind <> 'part'
ORDER BY a.id
LIMIT @max_rows OFFSET @skip_rows;

-- name: CountSitemapAssets :one
SELECT count(*)::int FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE w.visibility = 'public' AND a.kind <> 'part';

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
INSERT INTO asset_log_entries (asset_id, body, status, created_by)
VALUES (@asset_id, @body, sqlc.narg(status), @created_by)
RETURNING *;

-- name: GetAssetLogEntry :one
SELECT * FROM asset_log_entries WHERE id = @id AND asset_id = @asset_id;

-- name: UpdateAssetLogEntry :one
UPDATE asset_log_entries SET body = @body, updated_at = now()
WHERE id = @id AND asset_id = @asset_id
RETURNING *;

-- name: DeleteAssetLogEntry :execrows
DELETE FROM asset_log_entries WHERE id = @id AND asset_id = @asset_id;

-- name: SetAssetStatus :exec
UPDATE assets SET status = @status, updated_at = now() WHERE id = @id AND kind IN ('device', 'project');

-- name: ListWorkshopLog :many
-- The latest logbook entries of a workshop's devices and tools, for its feed.
SELECT e.id, e.body, e.status, e.created_at,
       a.id AS asset_id, a.kind AS asset_kind, a.name AS asset_name,
       coalesce((SELECT ph.thumb_key FROM asset_photos ph WHERE ph.asset_id = a.id ORDER BY ph.position, ph.id LIMIT 1), '')::text AS cover_thumb_key,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM asset_log_entries e
JOIN assets a ON a.id = e.asset_id
LEFT JOIN profiles p ON p.user_id = e.created_by
WHERE a.workshop_id = @workshop_id AND a.kind IN ('device', 'tool', 'project')
ORDER BY e.created_at DESC, e.id DESC
LIMIT @max_rows;

-- ---- parts used on devices ------------------------------------------------------------



-- name: GetWorkshopDevice :one
SELECT id, name FROM assets WHERE id = @id AND workshop_id = @workshop_id AND kind IN ('device', 'project', 'tool');

-- ---- documents ----------------------------------------------------------------------

-- name: ListAssetDocuments :many
SELECT * FROM asset_documents WHERE asset_id = $1 ORDER BY created_at, id;

-- name: CountAssetDocuments :one
SELECT count(*)::int FROM asset_documents WHERE asset_id = $1;

-- name: AddAssetDocument :one
INSERT INTO asset_documents (asset_id, title, url, file_key, file_size, created_by)
VALUES (@asset_id, @title, sqlc.narg(url), sqlc.narg(file_key), sqlc.narg(file_size), @created_by)
RETURNING *;

-- name: DeleteAssetDocument :one
DELETE FROM asset_documents WHERE id = @id AND asset_id = @asset_id RETURNING file_key;

-- name: ListAllAssetDocumentKeys :many
-- Files to remove after an asset is deleted.
SELECT file_key::text FROM asset_documents WHERE asset_id = $1 AND file_key IS NOT NULL;

-- name: GetWorkshopPartForUpdate :one
-- A part of the workshop, locked while its stock changes.
SELECT * FROM assets WHERE id = @id AND workshop_id = @workshop_id AND kind = 'part' FOR UPDATE;

-- name: ListLogEntryParts :many
-- The parts used in these logbook entries (one line per part), with each
-- part's stock now.
SELECT m.log_entry_id::bigint AS log_entry_id, m.asset_id AS part_id, a.name AS part_name,
       sum(-m.delta)::int AS quantity, coalesce(a.quantity, 0)::int AS stock
FROM stock_movements m
JOIN assets a ON a.id = m.asset_id
WHERE m.log_entry_id = ANY(@ids::bigint[])
GROUP BY m.log_entry_id, m.asset_id, a.name, a.quantity
ORDER BY m.log_entry_id, min(m.id);

-- ---- logbook photos -------------------------------------------------------------------

-- name: ListLogEntryPhotos :many
SELECT * FROM asset_log_photos WHERE entry_id = ANY(@ids::bigint[]) ORDER BY entry_id, id;

-- name: CountLogEntryPhotos :one
SELECT count(*)::int FROM asset_log_photos WHERE entry_id = $1;

-- name: AddLogEntryPhoto :one
INSERT INTO asset_log_photos (entry_id, asset_id, key, thumb_key, width, height, caption, created_by)
VALUES (@entry_id, @asset_id, @key, @thumb_key, @width, @height, @caption, @created_by)
RETURNING *;

-- name: DeleteLogEntryPhoto :one
DELETE FROM asset_log_photos WHERE id = @id AND entry_id = @entry_id RETURNING key, thumb_key;

-- name: ListLogPhotoKeysOfEntry :many
SELECT key, thumb_key FROM asset_log_photos WHERE entry_id = $1;

-- name: ListLogPhotoKeysOfAsset :many
SELECT key, thumb_key FROM asset_log_photos WHERE asset_id = $1;

-- name: SetLogPhotoCaption :execrows
UPDATE asset_log_photos SET caption = @caption WHERE id = @id AND entry_id = @entry_id;

-- name: ListLogEntryMovements :many
-- An entry's stock movements, to change the parts it used.
SELECT id, asset_id, (-delta)::int AS quantity FROM stock_movements WHERE log_entry_id = $1 ORDER BY id;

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
ORDER BY created_at DESC, id DESC LIMIT 1;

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
  AND (@before::bigint = 0 OR (e.created_at, e.id) < (SELECT b.created_at, b.id FROM asset_log_entries b WHERE b.id = @before AND b.asset_id = @asset_id))
  AND (@from_id::bigint = 0 OR (e.created_at, e.id) <= (SELECT f.created_at, f.id FROM asset_log_entries f WHERE f.id = @from_id AND f.asset_id = @asset_id))
ORDER BY e.created_at DESC, e.id DESC
LIMIT @max_rows;

-- name: CountAssetLog :one
SELECT count(*)::int FROM asset_log_entries WHERE asset_id = $1;

-- name: ListAssetLogPhotosPage :many
-- Every photo of an item's logbook, newest first, with its entry.
SELECT p.*, e.created_at AS entry_created_at
FROM asset_log_photos p
JOIN asset_log_entries e ON e.id = p.entry_id
WHERE p.asset_id = @asset_id
  AND (@before::bigint = 0 OR (e.created_at, p.id) < (
      SELECT be.created_at, b.id FROM asset_log_photos b JOIN asset_log_entries be ON be.id = b.entry_id
      WHERE b.id = @before AND b.asset_id = @asset_id))
ORDER BY e.created_at DESC, p.id DESC
LIMIT @max_rows;

-- name: CountAssetLogPhotos :one
SELECT count(*)::int FROM asset_log_photos WHERE asset_id = $1;

-- name: ListStockMovementsPage :many
SELECT m.id, m.delta, m.reason, m.created_at, m.device_id,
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
SELECT m.id, -m.delta AS quantity, m.reason, m.created_at, m.asset_id AS part_id, a.name AS part_name,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM stock_movements m
JOIN assets a ON a.id = m.asset_id
LEFT JOIN profiles p ON p.user_id = m.created_by
WHERE m.device_id = @device_id
  AND (@before::bigint = 0 OR (m.created_at, m.id) < (SELECT b.created_at, b.id FROM stock_movements b WHERE b.id = @before AND b.device_id = @device_id))
ORDER BY m.created_at DESC, m.id DESC
LIMIT @max_rows;

-- name: PartsUsedTotals :one
-- How many uses and how many pieces went into a device or tool.
SELECT count(*)::int AS uses, coalesce(sum(-delta), 0)::int AS pieces FROM stock_movements WHERE device_id = $1;

-- ---- tools used in logbook entries --------------------------------------------------------

-- name: ListLogEntryTools :many
SELECT t.entry_id, t.tool_id, a.name AS tool_name
FROM asset_log_tools t JOIN assets a ON a.id = t.tool_id
WHERE t.entry_id = ANY(@ids::bigint[])
ORDER BY t.entry_id, t.id;

-- name: GetWorkshopTool :one
SELECT id, name FROM assets WHERE id = @id AND workshop_id = @workshop_id AND kind = 'tool';

-- name: AddLogEntryTool :exec
INSERT INTO asset_log_tools (entry_id, asset_id, tool_id) VALUES (@entry_id, @asset_id, @tool_id)
ON CONFLICT (entry_id, tool_id) DO NOTHING;

-- name: ClearLogEntryTools :exec
DELETE FROM asset_log_tools WHERE entry_id = $1;

-- name: CountLogEntryTools :one
SELECT count(*)::int FROM asset_log_tools WHERE entry_id = $1;

-- name: ListToolUsesPage :many
-- The jobs a tool was used on (logbook entries of other items), newest first.
SELECT t.id, e.id AS entry_id, e.created_at AS entry_created_at, e.body AS entry_body,
       a.id AS asset_id, a.name AS asset_name, a.kind AS asset_kind
FROM asset_log_tools t
JOIN asset_log_entries e ON e.id = t.entry_id
JOIN assets a ON a.id = t.asset_id
WHERE t.tool_id = @tool_id
  AND (@before::bigint = 0 OR (e.created_at, t.id) < (
      SELECT be.created_at, b.id FROM asset_log_tools b JOIN asset_log_entries be ON be.id = b.entry_id
      WHERE b.id = @before AND b.tool_id = @tool_id))
ORDER BY e.created_at DESC, t.id DESC
LIMIT @max_rows;

-- name: CountToolUses :one
SELECT count(*)::int FROM asset_log_tools WHERE tool_id = $1;

-- ---- the workshop's logbook (all its devices and tools) -----------------------------------------

-- name: ListWorkshopLogPage :many
-- Logbook entries of a workshop's devices, projects and tools, newest first,
-- with their item; kind keeps one kind ('' every kind), open_only devices not
-- done and projects not working yet, with_photos entries that have photos. `before`: the last entry already shown.
SELECT e.id, e.body, e.status, e.created_by, e.created_at, e.updated_at,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle,
       a.id AS asset_id, a.kind AS asset_kind, a.name AS asset_name, coalesce(a.status, '')::text AS asset_status,
       coalesce((SELECT ph.thumb_key FROM asset_photos ph WHERE ph.asset_id = a.id ORDER BY ph.position, ph.id LIMIT 1), '')::text AS cover_thumb_key
FROM asset_log_entries e
JOIN assets a ON a.id = e.asset_id
LEFT JOIN profiles p ON p.user_id = e.created_by
WHERE a.workshop_id = @workshop_id AND a.kind IN ('device', 'tool', 'project')
  AND (@kind::text = '' OR a.kind = @kind::text)
  AND (NOT @open_only::boolean OR (a.kind = 'device' AND a.status <> 'done') OR (a.kind = 'project' AND a.status <> 'working'))
  AND (NOT @with_photos::boolean OR EXISTS (SELECT 1 FROM asset_log_photos lp WHERE lp.entry_id = e.id))
  AND (@before::bigint = 0 OR (e.created_at, e.id) < (
      SELECT b.created_at, b.id FROM asset_log_entries b JOIN assets ba ON ba.id = b.asset_id
      WHERE b.id = @before AND ba.workshop_id = @workshop_id))
ORDER BY e.created_at DESC, e.id DESC
LIMIT @max_rows;

-- name: CountWorkshopLog :one
SELECT count(*)::int FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
WHERE a.workshop_id = @workshop_id AND a.kind IN ('device', 'tool', 'project')
  AND (@kind::text = '' OR a.kind = @kind::text)
  AND (NOT @open_only::boolean OR (a.kind = 'device' AND a.status <> 'done') OR (a.kind = 'project' AND a.status <> 'working'))
  AND (NOT @with_photos::boolean OR EXISTS (SELECT 1 FROM asset_log_photos lp WHERE lp.entry_id = e.id));

-- ---- bill of materials (projects) --------------------------------------------------------

-- name: ListBOM :many
-- A project's parts: how many it needs, how many went into it so far and the stock.
SELECT b.id, b.part_id, a.name AS part_name, b.quantity AS needed, b.note,
       coalesce((SELECT sum(-m.delta) FROM stock_movements m WHERE m.device_id = b.asset_id AND m.asset_id = b.part_id), 0)::int AS used,
       coalesce(a.quantity, 0)::int AS stock
FROM asset_bom b JOIN assets a ON a.id = b.part_id
WHERE b.asset_id = $1
ORDER BY a.name, b.id;

-- name: SetBOMLine :one
-- Add a part to a project's BOM, or set how many it needs.
INSERT INTO asset_bom (asset_id, part_id, quantity, note) VALUES (@asset_id, @part_id, @quantity, @note)
ON CONFLICT (asset_id, part_id) DO UPDATE SET quantity = EXCLUDED.quantity,
    note = CASE WHEN EXCLUDED.note = '' THEN asset_bom.note ELSE EXCLUDED.note END
RETURNING id;

-- name: SetBOMQuantity :execrows
UPDATE asset_bom SET quantity = @quantity WHERE id = @id AND asset_id = @asset_id;

-- name: SetBOMNote :execrows
UPDATE asset_bom SET note = @note WHERE id = @id AND asset_id = @asset_id;

-- name: AddToBOM :exec
-- A logbook entry found parts needed: they add to the item's list (a new
-- line, or more of one already there; its note gains the entry's).
INSERT INTO asset_bom (asset_id, part_id, quantity, note) VALUES (@asset_id, @part_id, @quantity, @note)
ON CONFLICT (asset_id, part_id) DO UPDATE SET
    quantity = least(asset_bom.quantity + EXCLUDED.quantity, 100000),
    note = CASE WHEN EXCLUDED.note = '' OR position(EXCLUDED.note IN asset_bom.note) > 0 THEN asset_bom.note
                WHEN asset_bom.note = '' THEN EXCLUDED.note
                ELSE left(asset_bom.note || ', ' || EXCLUDED.note, 200) END;

-- name: TakeFromBOM :execrows
-- An entry's parts needed were changed or taken off: fewer on the list...
UPDATE asset_bom SET quantity = quantity - @quantity
WHERE asset_id = @asset_id AND part_id = @part_id AND quantity > @quantity;

-- name: DropFromBOM :exec
-- ...or, when none would be left, the line goes.
DELETE FROM asset_bom WHERE asset_id = @asset_id AND part_id = @part_id AND quantity <= @quantity;

-- name: ListLogEntryNeeded :many
-- The parts found needed in logbook entries (members only), with the part's name.
SELECT n.entry_id, n.part_id, a.name AS part_name, n.quantity, n.note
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
-- What to buy for the workshop's open jobs (repairs not done, projects not
-- working yet): per part, what they still need (needed minus already used,
-- per job) against the stock; only parts that fall short. for_items: the jobs
-- that still need it, as JSON [{id, kind, name, short}].
WITH still AS (
    SELECT b.part_id, b.asset_id,
           greatest(b.quantity - coalesce((SELECT sum(-m.delta) FROM stock_movements m
                                           WHERE m.device_id = b.asset_id AND m.asset_id = b.part_id), 0), 0) AS short
    FROM asset_bom b JOIN assets p ON p.id = b.asset_id
    WHERE p.workshop_id = @workshop_id
      AND ((p.kind = 'project' AND p.status <> 'working') OR (p.kind = 'device' AND p.status <> 'done'))
)
SELECT a.id AS part_id, a.name AS part_name, coalesce(a.quantity, 0)::int AS stock,
       sum(s.short)::int AS needed, (sum(s.short) - greatest(coalesce(a.quantity, 0), 0))::int AS to_buy,
       json_agg(json_build_object('id', pr.id, 'kind', pr.kind, 'name', pr.name, 'short', s.short) ORDER BY pr.name)::text AS for_items
FROM still s JOIN assets a ON a.id = s.part_id JOIN assets pr ON pr.id = s.asset_id
WHERE s.short > 0
GROUP BY a.id, a.name, a.quantity
HAVING sum(s.short) > greatest(coalesce(a.quantity, 0), 0)
ORDER BY a.name;

-- ---- help wanted --------------------------------------------------------------------

-- name: SetHelpWanted :exec
-- Asking (again) keeps the time it was first asked; the note can change.
UPDATE assets SET help_wanted_at = coalesce(help_wanted_at, now()), help_note = @note, help_by = coalesce(help_by, @by::bigint)
WHERE id = @id;

-- name: ClearHelpWanted :exec
UPDATE assets SET help_wanted_at = NULL, help_note = '', help_by = NULL WHERE id = $1;

-- name: ListHelpWanted :many
-- Repairs and projects asking for help, newest first, in the workshops the
-- viewer may see (public ones, "a09f members" ones when signed in, their
-- own). kind: '' or 'device' or 'project'. before: the last one shown.
SELECT a.id, a.kind, a.name, coalesce(a.status, '')::text AS status, a.help_wanted_at::timestamptz AS help_wanted_at, a.help_note,
       coalesce((SELECT ph.thumb_key FROM asset_photos ph WHERE ph.asset_id = a.id ORDER BY ph.position, ph.id LIMIT 1), '')::text AS cover_thumb_key,
       w.slug AS workshop_slug, w.name AS workshop_name,
       coalesce(p.handle, '')::text AS by_handle, coalesce(p.display_name, '')::text AS by_name,
       (SELECT count(*) FROM comments c WHERE c.asset_id = a.id AND c.entry_id IS NULL AND c.deleted_at IS NULL AND c.hidden_at IS NULL)::int AS answers,
       coalesce((SELECT max(c.created_at) FROM comments c WHERE c.asset_id = a.id AND c.entry_id IS NULL AND c.deleted_at IS NULL AND c.hidden_at IS NULL), a.help_wanted_at)::timestamptz AS last_answer_at
FROM assets a
JOIN workshops w ON w.id = a.workshop_id
LEFT JOIN profiles p ON p.user_id = a.help_by
WHERE a.help_wanted_at IS NOT NULL AND a.kind IN ('device', 'project')
  AND (@kind::text = '' OR a.kind = @kind)
  AND (w.visibility = 'public' OR (@viewer::bigint <> 0 AND w.visibility = 'members')
       OR EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = w.id AND m.user_id = @viewer))
  AND (@before::bigint = 0 OR (a.help_wanted_at, a.id) < (SELECT b.help_wanted_at, b.id FROM assets b WHERE b.id = @before))
ORDER BY a.help_wanted_at DESC, a.id DESC
LIMIT @max_rows;

-- name: CountHelpWanted :one
SELECT count(*)::int FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE a.help_wanted_at IS NOT NULL AND a.kind IN ('device', 'project')
  AND (w.visibility = 'public' OR (@viewer::bigint <> 0 AND w.visibility = 'members')
       OR EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = w.id AND m.user_id = @viewer));

-- name: HelpAudience :many
-- Who hears that a repair or project asks for help: its workshop's people,
-- and whoever commented on it (unless the workshop is private: its people only).
SELECT m.user_id FROM workshop_members m WHERE m.workshop_id = @workshop_id
UNION
SELECT c.author_id::bigint FROM comments c
WHERE c.asset_id = @asset_id AND c.author_id IS NOT NULL AND c.deleted_at IS NULL AND @with_commenters::boolean;
