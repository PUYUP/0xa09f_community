-- How original each part of a vehicle is. Whoever sees the vehicle reads it:
-- ask for the item first.

-- name: ListOriginality :many
-- bag: of the workshop's people only, take it out for others.
SELECT o.*, coalesce(r.number, 0)::int AS bag FROM vehicle_originality o LEFT JOIN removed_parts r ON r.id = o.removed_part_id
WHERE o.asset_id = $1 ORDER BY lower(o.component), o.id;

-- name: CountOriginality :one
SELECT count(*)::int FROM vehicle_originality WHERE asset_id = $1;

-- name: AddOriginality :one
INSERT INTO vehicle_originality (asset_id, component, mark, year, note, created_by)
VALUES (@asset_id, @component, @mark, sqlc.narg(year), @note, @created_by) RETURNING id;

-- name: SetOriginality :execrows
UPDATE vehicle_originality SET component = @component, mark = @mark, year = sqlc.narg(year), note = @note, updated_at = now() WHERE id = @id AND asset_id = @asset_id;

-- name: DeleteOriginality :execrows
DELETE FROM vehicle_originality WHERE id = @id AND asset_id = @asset_id;

-- name: MarkBag :exec
-- Said with its bag. What was written in the list since (its name, a note) stays;
-- a bag that is renamed takes its name in the list along.
INSERT INTO vehicle_originality (asset_id, component, mark, year, removed_part_id, created_by)
VALUES (@asset_id, @component, @mark, sqlc.narg(year), @bag_id::bigint, @created_by)
ON CONFLICT ON CONSTRAINT originality_bag_key DO UPDATE SET mark = excluded.mark, year = excluded.year, updated_at = now(),
    component = CASE WHEN vehicle_originality.component = @was::text THEN excluded.component ELSE vehicle_originality.component END;

-- name: UnmarkBag :exec
DELETE FROM vehicle_originality WHERE removed_part_id = @bag_id::bigint;
