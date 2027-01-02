-- Parts of a vehicle with a page of their own (its radio, its engine), and the
-- vehicle they are of. Each side is shown to who may see the other.

-- name: VehicleOfPiece :one
SELECT v.id, v.kind, v.name, coalesce(v.vehicle_type, '')::text AS vehicle_type, w.slug, w.name AS workshop_name, (p.created_at)::timestamptz AS since
FROM vehicle_pieces p JOIN assets v ON v.id = p.vehicle_id JOIN workshops w ON w.id = v.workshop_id
WHERE p.asset_id = @asset_id AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(v.people_only, v.workshop_id, @viewer);

-- name: ListPieces :many
SELECT a.id, a.kind, a.field, a.name, a.brand, a.model, coalesce(a.vehicle_type, '')::text AS vehicle_type, coalesce(a.status, '')::text AS status, coalesce(a.outcome, '')::text AS outcome,
       coalesce((SELECT cm.thumb_key FROM media cm WHERE cm.content_id = a.content_id AND cm.role = 'photo' ORDER BY cm.position, cm.id LIMIT 1), '')::text AS cover_thumb_key,
       (SELECT count(*) FROM asset_log_entries e WHERE e.asset_id = a.id)::int AS entries, w.slug, w.name AS workshop_name
FROM vehicle_pieces p JOIN assets a ON a.id = p.asset_id JOIN workshops w ON w.id = a.workshop_id
WHERE p.vehicle_id = @vehicle_id AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(a.people_only, a.workshop_id, @viewer)
ORDER BY p.created_at, a.id;

-- name: VehiclesOfPieces :many
-- For a list: which of these items are of a vehicle, and of which.
SELECT p.asset_id, v.id, v.name, v.kind, coalesce(v.vehicle_type, '')::text AS vehicle_type, w.slug
FROM vehicle_pieces p JOIN assets v ON v.id = p.vehicle_id JOIN workshops w ON w.id = v.workshop_id
WHERE p.asset_id = ANY(@ids::bigint[]) AND w.id IN (SELECT id FROM visible_workshops(@viewer::bigint)) AND shown_to(v.people_only, v.workshop_id, @viewer);

-- name: LockItems :exec
-- Always in the same order, so that two links at once do not wait for each other.
SELECT id FROM assets WHERE id = ANY(@ids::bigint[]) ORDER BY id FOR UPDATE;

-- name: PieceState :one
-- The vehicle it is of now (0: none), and what stands in the way of linking
-- them: the vehicle is itself part of another, or the piece has pieces.
SELECT coalesce((SELECT p.vehicle_id FROM vehicle_pieces p WHERE p.asset_id = @asset_id), 0)::bigint AS now,
       EXISTS (SELECT 1 FROM vehicle_pieces p WHERE p.asset_id = @vehicle_id)::boolean AS vehicle_is_piece,
       EXISTS (SELECT 1 FROM vehicle_pieces p WHERE p.vehicle_id = @asset_id)::boolean AS has_pieces;

-- name: SetVehicleOfPiece :exec
INSERT INTO vehicle_pieces (asset_id, vehicle_id, created_by) VALUES (@asset_id, @vehicle_id, @created_by)
ON CONFLICT (asset_id) DO UPDATE SET vehicle_id = EXCLUDED.vehicle_id, created_by = EXCLUDED.created_by, created_at = now() WHERE vehicle_pieces.vehicle_id <> EXCLUDED.vehicle_id;

-- name: TakePieceOut :execrows
-- vehicle_id 0: of whichever vehicle it is.
DELETE FROM vehicle_pieces WHERE asset_id = @asset_id AND (@vehicle_id::bigint = 0 OR vehicle_id = @vehicle_id);
