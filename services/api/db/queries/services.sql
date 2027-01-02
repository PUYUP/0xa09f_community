-- name: ListWorkshopServices :many
SELECT * FROM workshop_services WHERE workshop_id = $1 ORDER BY position, id;

-- name: WorkshopServiceCategories :many
-- What the workshop offers, for chips under its name (each kind once).
SELECT category FROM workshop_services WHERE workshop_id = $1
GROUP BY category ORDER BY min(position), min(id);

-- name: CountWorkshopServices :one
SELECT count(*)::int FROM workshop_services WHERE workshop_id = $1;

-- name: GetWorkshopService :one
SELECT * FROM workshop_services WHERE id = $1;

-- name: CreateWorkshopService :one
-- New services go last.
INSERT INTO workshop_services (workshop_id, field, category, name, description, price, position)
VALUES (@workshop_id, @field, @category, @name, @description, @price,
        (SELECT coalesce(max(position), 0) + 1 FROM workshop_services WHERE workshop_id = @workshop_id))
RETURNING *;

-- name: UpdateWorkshopService :one
UPDATE workshop_services
SET field = @field, category = @category, name = @name, description = @description, price = @price, updated_at = now()
WHERE id = @id
RETURNING *;

-- name: DeleteWorkshopService :exec
DELETE FROM workshop_services WHERE id = $1;


-- name: SetWorkshopServicePosition :exec
UPDATE workshop_services SET position = @position WHERE id = @id;

-- name: LockWorkshopServices :many
-- The workshop's services in order, locked while they are reordered.
SELECT id FROM workshop_services WHERE workshop_id = $1 ORDER BY position, id FOR UPDATE;

-- name: WorkshopServiceRepairCounts :many
-- Each service's repairs: how many, and how many are done; for visitors not
-- those only for the workshop's people.
SELECT a.service_id::bigint AS service_id, count(*)::int AS repairs, count(*) FILTER (WHERE a.status = 'done')::int AS done
FROM assets a JOIN workshop_services s ON s.id = a.service_id
WHERE s.workshop_id = @workshop_id AND (@members::boolean OR NOT a.people_only)
GROUP BY a.service_id;
