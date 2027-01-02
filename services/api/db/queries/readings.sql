-- ---- readings: what was measured, before and after ------------------------------------

-- name: ListReadingSheets :many
SELECT r.*, coalesce(t.name, r.tool_name)::text AS with_tool, coalesce(j.name, '')::text AS job_name
FROM reading_sheets r
LEFT JOIN assets t ON t.id = r.tool_id
LEFT JOIN item_jobs j ON j.id = r.job_id
WHERE r.asset_id = $1 ORDER BY r.id;

-- name: ListReadingRows :many
SELECT l.* FROM reading_rows l JOIN reading_sheets r ON r.id = l.sheet_id
WHERE r.asset_id = $1 ORDER BY l.sheet_id, l.position, l.id;

-- name: GetReadingSheet :one
SELECT * FROM reading_sheets WHERE id = @id AND asset_id = @asset_id;

-- name: CountReadingSheets :one
SELECT count(*)::int FROM reading_sheets WHERE asset_id = $1;

-- name: AddReadingSheet :one
INSERT INTO reading_sheets (asset_id, job_id, tool_id, name, note, before_on, after_on, created_by)
VALUES (@asset_id, sqlc.narg(job_id), sqlc.narg(tool_id), @name, @note, sqlc.narg(before_on), sqlc.narg(after_on), @created_by)
RETURNING *;

-- name: SetReadingSheet :execrows
-- Only the version that was read: 0 rows when someone else saved it since.
-- A tool chosen replaces the name of one that is gone.
UPDATE reading_sheets SET job_id = sqlc.narg(job_id), tool_id = sqlc.narg(tool_id), tool_name = CASE WHEN sqlc.narg(tool_id)::bigint IS NULL THEN tool_name ELSE '' END, name = @name, note = @note,
    before_on = sqlc.narg(before_on), after_on = sqlc.narg(after_on), version = version + 1, updated_at = now()
WHERE id = @id AND asset_id = @asset_id AND version = @version;

-- name: DeleteReadingSheet :execrows
DELETE FROM reading_sheets WHERE id = @id AND asset_id = @asset_id;

-- name: ClearReadingRows :exec
DELETE FROM reading_rows WHERE sheet_id = $1;

-- name: AddReadingRow :exec
INSERT INTO reading_rows (sheet_id, position, place, label, unit, min, max, expected, before, after, reference, note)
VALUES (@sheet_id, @position, @place, @label, @unit, sqlc.narg(min), sqlc.narg(max), @expected, @before, @after, @reference, @note);

-- name: ListOwnReadingSheets :many
-- Sheets of the workshop to start a new one from: the newest of each name, of
-- items this one's field goes with.
SELECT x.id, x.name, x.rows, x.item_name FROM (
    SELECT DISTINCT ON (lower(r.name)) r.id, r.name, i.name AS item_name, r.created_at,
           (SELECT count(*) FROM reading_rows l WHERE l.sheet_id = r.id)::int AS rows
    FROM reading_sheets r JOIN assets i ON i.id = r.asset_id
    WHERE i.workshop_id = @workshop_id::bigint AND fields_match(r.field, @field::text)
    ORDER BY lower(r.name), r.id DESC
) x ORDER BY x.created_at DESC LIMIT 50;

-- name: CopyableReadingRows :many
SELECT l.* FROM reading_rows l JOIN reading_sheets r ON r.id = l.sheet_id JOIN assets i ON i.id = r.asset_id
WHERE r.id = @id AND i.workshop_id = @workshop_id::bigint AND fields_match(r.field, @field::text)
ORDER BY l.position, l.id;

-- ---- checklists ----------------------------------------------------------------------------

-- name: ListChecklists :many
SELECT k.*, coalesce(j.name, '')::text AS job_name, coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM checklists k
LEFT JOIN item_jobs j ON j.id = k.job_id
LEFT JOIN profiles p ON p.user_id = k.finished_by
WHERE k.asset_id = $1 ORDER BY (k.finished_at IS NOT NULL), k.finished_at DESC, k.id;

-- name: ListChecklistItems :many
SELECT c.* FROM checklist_items c JOIN checklists k ON k.id = c.checklist_id
WHERE k.asset_id = $1 ORDER BY c.checklist_id, c.position, c.id;

-- name: GetChecklistForUpdate :one
SELECT * FROM checklists WHERE id = @id AND asset_id = @asset_id FOR UPDATE;

-- name: ItemsOfChecklist :many
SELECT * FROM checklist_items WHERE checklist_id = $1 ORDER BY position, id;

-- name: CountChecklists :one
SELECT count(*)::int FROM checklists WHERE asset_id = $1;

-- name: AddChecklist :one
INSERT INTO checklists (asset_id, job_id, name, note, created_by)
VALUES (@asset_id, sqlc.narg(job_id), @name, @note, @created_by) RETURNING *;

-- name: SetChecklist :exec
UPDATE checklists SET job_id = sqlc.narg(job_id), name = @name, note = @note, version = version + 1, updated_at = now() WHERE id = @id;

-- name: DeleteChecklist :execrows
DELETE FROM checklists WHERE id = @id AND asset_id = @asset_id;

-- name: AddChecklistItem :exec
INSERT INTO checklist_items (checklist_id, position, section, text) VALUES (@checklist_id, @position, @section, @text);

-- name: MoveChecklistItem :execrows
-- An item kept while the list is changed: what it says and where it is; its result stays.
UPDATE checklist_items SET position = @position, section = @section, text = @text WHERE id = @id AND checklist_id = @checklist_id;

-- name: KeepChecklistItems :exec
-- Those not in ids are taken off.
DELETE FROM checklist_items WHERE checklist_id = @checklist_id AND NOT (id = ANY(@ids::bigint[]));

-- name: CheckItem :execrows
UPDATE checklist_items SET result = @result, value = @value, note = @note WHERE id = @id AND checklist_id = @checklist_id;

-- name: FinishChecklist :exec
UPDATE checklists SET finished_at = now(), finished_by = @by, log_entry_id = @entry_id, updated_at = now() WHERE id = @id;

-- name: ListOwnChecklists :many
SELECT x.id, x.name, x.rows, x.item_name FROM (
    SELECT DISTINCT ON (lower(k.name)) k.id, k.name, i.name AS item_name, k.created_at,
           (SELECT count(*) FROM checklist_items l WHERE l.checklist_id = k.id)::int AS rows
    FROM checklists k JOIN assets i ON i.id = k.asset_id
    WHERE i.workshop_id = @workshop_id::bigint AND fields_match(k.field, @field::text)
    ORDER BY lower(k.name), k.id DESC
) x ORDER BY x.created_at DESC LIMIT 50;

-- name: CopyableChecklistItems :many
SELECT l.* FROM checklist_items l JOIN checklists k ON k.id = l.checklist_id JOIN assets i ON i.id = k.asset_id
WHERE k.id = @id AND i.workshop_id = @workshop_id::bigint AND fields_match(k.field, @field::text)
ORDER BY l.position, l.id;

-- name: ItemSheetCounts :one
-- For the tabs of an item: its sheets of readings, its checklists and those still open.
SELECT (SELECT count(*) FROM reading_sheets r WHERE r.asset_id = @asset_id::bigint)::int AS readings,
       (SELECT count(*) FROM checklists k WHERE k.asset_id = @asset_id::bigint)::int AS checklists,
       (SELECT count(*) FROM checklists k WHERE k.asset_id = @asset_id::bigint AND k.finished_at IS NULL)::int AS open_checklists;
