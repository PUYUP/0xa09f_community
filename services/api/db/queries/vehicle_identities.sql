-- The numbers that say which vehicle it is: for its workshop's people only.
-- Nothing else may read this table; what a visitor sees never joins it.

-- name: VehicleIdentity :one
SELECT * FROM vehicle_identities WHERE asset_id = $1;

-- name: SetVehicleIdentity :exec
INSERT INTO vehicle_identities (asset_id, plate, vin, engine_no, gearbox_no, body_no, other)
VALUES (@asset_id, @plate, @vin, @engine_no, @gearbox_no, @body_no, @other)
ON CONFLICT (asset_id) DO UPDATE SET plate = excluded.plate, vin = excluded.vin, engine_no = excluded.engine_no,
    gearbox_no = excluded.gearbox_no, body_no = excluded.body_no, other = excluded.other, updated_at = now();

-- name: DropVehicleIdentity :exec
DELETE FROM vehicle_identities WHERE asset_id = $1;
