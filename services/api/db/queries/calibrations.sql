-- ---- calibrations of a tool's units ----------------------------------------------------

-- name: ListCalibrations :many
-- Of every unit of a tool, the latest first. sheet: what was measured.
SELECT c.*, coalesce(r.name, '')::text AS sheet
FROM unit_calibrations c LEFT JOIN reading_sheets r ON r.id = c.sheet_id
WHERE c.asset_id = $1 ORDER BY c.calibrated_on DESC, c.id DESC LIMIT 500;

-- name: GetUnitForCalibration :one
SELECT * FROM asset_units WHERE id = @id AND asset_id = @asset_id FOR UPDATE;

-- name: CountCalibrations :one
SELECT count(*)::int FROM unit_calibrations WHERE unit_id = $1;

-- name: AddCalibration :one
-- One that is due already is not announced: who writes it down knows.
INSERT INTO unit_calibrations (asset_id, unit_id, calibrated_on, due_on, done_by, reference, certificate, found, adjusted, note, sheet_id, log_entry_id, created_by, reminded_at)
VALUES (@asset_id, @unit_id, @calibrated_on, sqlc.narg(due_on), @done_by, @reference, @certificate, @found, @adjusted, @note, sqlc.narg(sheet_id), sqlc.narg(log_entry_id), @created_by,
        CASE WHEN sqlc.narg(due_on)::date <= (now() AT TIME ZONE 'UTC')::date THEN now() END)
RETURNING *;

-- name: SetCalibration :one
-- Another date for the next one: its people are told again when it is due.
UPDATE unit_calibrations SET calibrated_on = @calibrated_on, due_on = sqlc.narg(due_on), done_by = @done_by, reference = @reference, certificate = @certificate,
    found = @found, adjusted = @adjusted, note = @note, sheet_id = sqlc.narg(sheet_id),
    reminded_at = CASE WHEN due_on IS NOT DISTINCT FROM sqlc.narg(due_on)::date THEN reminded_at
                       WHEN sqlc.narg(due_on)::date <= (now() AT TIME ZONE 'UTC')::date THEN now() END
WHERE id = @id AND asset_id = @asset_id
RETURNING *;

-- name: DeleteCalibration :execrows
DELETE FROM unit_calibrations WHERE id = @id AND asset_id = @asset_id;

-- name: CalibratedUnitWorks :exec
-- "Needs calibration" is done with.
UPDATE asset_units SET condition = 'working', updated_at = now() WHERE id = $1 AND condition = 'needs_calibration';

-- name: CountOverdueTools :one
-- Tools with a unit past its calibration date, for the line above the list.
SELECT count(*)::int FROM assets a
WHERE a.workshop_id = @workshop_id AND a.kind = 'tool' AND in_field(a.field, @field::text)
  AND EXISTS (SELECT 1 FROM asset_units u WHERE u.asset_id = a.id AND calibration_overdue(u.calibration_due, u.condition));

-- name: TakeDueCalibrations :many
-- Those due within 14 days (time to send it away), whose people were not told:
-- marked as told.
-- current: it is the unit's latest, and the unit is in use.
UPDATE unit_calibrations c SET reminded_at = now()
FROM asset_units u JOIN assets a ON a.id = u.asset_id JOIN workshops w ON w.id = a.workshop_id
WHERE u.id = c.unit_id AND c.id IN (
    SELECT q.id FROM unit_calibrations q JOIN assets qa ON qa.id = q.asset_id
    WHERE q.reminded_at IS NULL AND q.due_on <= (now() AT TIME ZONE 'UTC')::date + 14 AND qa.workshop_id IS NOT NULL
    ORDER BY q.id LIMIT 100 FOR UPDATE OF q SKIP LOCKED)
RETURNING c.id, c.created_by, c.due_on, u.id AS unit_id, u.label, (SELECT count(*) FROM asset_units n WHERE n.asset_id = a.id)::int AS units,
          (u.condition <> 'retired' AND NOT EXISTS (SELECT 1 FROM unit_calibrations l WHERE l.unit_id = c.unit_id AND (l.calibrated_on, l.id) > (c.calibrated_on, c.id)))::boolean AS current,
          a.id AS asset_id, a.name AS asset_name, w.id AS workshop_id, w.slug AS workshop_slug, w.name AS workshop_name;

-- name: CalibrationPeople :many
-- Who keeps things in order: the owner and admins, and who wrote it down (also
-- for parts that should have been back, package sentout).
SELECT m.user_id FROM workshop_members m
WHERE m.workshop_id = @workshop_id AND (m.role IN ('owner', 'admin') OR (m.user_id = sqlc.narg(writer)::bigint AND m.role <> 'viewer'))
ORDER BY m.user_id;
