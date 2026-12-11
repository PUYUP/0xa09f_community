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
SELECT a.*,
       coalesce((SELECT p.thumb_key FROM asset_photos p WHERE p.asset_id = a.id ORDER BY p.position, p.id LIMIT 1), '')::text AS cover_thumb_key,
       (SELECT count(*) FROM asset_photos p WHERE p.asset_id = a.id)::int AS photo_count,
       (SELECT count(*) FROM asset_units u WHERE u.asset_id = a.id)::int AS unit_count,
       (SELECT count(*) FROM asset_units u WHERE u.asset_id = a.id
          AND u.condition IN ('needs_calibration', 'partly_working', 'broken', 'in_repair'))::int AS units_needing_attention
FROM assets a
WHERE a.workshop_id = @workshop_id
  AND (@kind::text = '' OR a.kind = @kind::text)
  AND (a.kind <> 'part' OR @include_parts::boolean)
ORDER BY a.updated_at DESC, a.id DESC
LIMIT @max_rows OFFSET @skip_rows;

-- name: CountWorkshopAssets :many
-- How many of each kind, for the filter tabs.
SELECT kind, count(*)::int AS n FROM assets
WHERE workshop_id = @workshop_id AND (kind <> 'part' OR @include_parts::boolean)
GROUP BY kind;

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
INSERT INTO stock_movements (asset_id, delta, reason, created_by)
VALUES (@asset_id, @delta, @reason, @created_by)
RETURNING *;

-- name: ApplyStockDelta :one
-- Fails (CHECK quantity >= 0) rather than going below zero.
UPDATE assets SET quantity = quantity + @delta::int, updated_at = now()
WHERE id = @id AND kind = 'part'
RETURNING quantity::int;

-- name: ListStockMovements :many
SELECT m.id, m.delta, m.reason, m.created_at,
       coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM stock_movements m
LEFT JOIN profiles p ON p.user_id = m.created_by
WHERE m.asset_id = $1
ORDER BY m.created_at DESC, m.id DESC
LIMIT 50;

-- name: ListSitemapAssets :many
-- Devices and tools of public workshops (parts are members only).
SELECT a.id, a.updated_at, w.slug AS workshop_slug
FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE w.visibility = 'public' AND a.kind <> 'part'
ORDER BY a.updated_at DESC
LIMIT 40000;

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
