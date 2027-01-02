-- name: AddReceipt :one
INSERT INTO receipts (workshop_id, shop, bought_on, currency, shipping, note, created_by, asset_id)
VALUES (@workshop_id, @shop, @bought_on, sqlc.narg(currency), sqlc.narg(shipping), @note, @created_by, sqlc.narg(asset_id))
RETURNING id;

-- name: SetReceipt :exec
UPDATE receipts SET shop = @shop, bought_on = @bought_on, currency = sqlc.narg(currency), shipping = sqlc.narg(shipping),
    note = @note, asset_id = sqlc.narg(asset_id), updated_at = now()
WHERE id = @id;

-- name: GetReceipt :one
SELECT r.*, coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle,
       coalesce(a.name, '')::text AS asset_name, coalesce(a.kind, '')::text AS asset_kind, coalesce(a.vehicle_type, '')::text AS vehicle_type
FROM receipts r LEFT JOIN profiles p ON p.user_id = r.created_by LEFT JOIN assets a ON a.id = r.asset_id
WHERE r.id = @id AND r.workshop_id = @workshop_id;

-- name: GetReceiptForUpdate :one
SELECT * FROM receipts WHERE id = @id AND workshop_id = @workshop_id FOR UPDATE;

-- name: DeleteReceipt :exec
-- Its files' rows go too; take its lines off first (they would stay as parts added).
DELETE FROM receipts WHERE id = $1;

-- name: ListReceipts :many
-- A workshop's receipts, the last bought first; `before`: the last id already shown.
SELECT r.id, r.shop, r.bought_on, r.currency, r.shipping, r.gone_parts, r.gone_cost,
       l.parts, l.cost, l.unpriced, l.names,
       (SELECT count(*) FROM media f WHERE f.receipt_id = r.id)::int AS files
FROM receipts r
CROSS JOIN LATERAL (
    SELECT count(*)::int AS parts, coalesce(sum(m.cost), 0)::bigint AS cost,
           (count(*) FILTER (WHERE m.cost IS NULL))::int AS unpriced,
           coalesce((array_agg(a.name ORDER BY m.id))[1:4], '{}')::text[] AS names
    FROM stock_movements m JOIN assets a ON a.id = m.asset_id WHERE m.receipt_id = r.id
) l
WHERE r.workshop_id = @workshop_id
  AND (@before::bigint = 0 OR (r.bought_on, r.id) < (SELECT b.bought_on, b.id FROM receipts b WHERE b.id = @before AND b.workshop_id = @workshop_id))
ORDER BY r.bought_on DESC, r.id DESC
LIMIT @max_rows;

-- name: ReceiptTotals :many
-- All of a workshop's receipts together, per currency ('' those without a price).
SELECT coalesce(r.currency, '')::text AS currency, count(*)::int AS receipts,
       coalesce(sum(coalesce(r.shipping, 0) + r.gone_cost
           + coalesce((SELECT sum(m.cost) FROM stock_movements m WHERE m.receipt_id = r.id), 0)), 0)::bigint AS cost
FROM receipts r WHERE r.workshop_id = $1
GROUP BY 1 ORDER BY 1;

-- name: ListReceiptLines :many
SELECT m.id, m.asset_id AS part_id, a.name AS part_name, m.delta AS quantity, a.unit, m.cost, coalesce(a.quantity, 0)::numeric AS stock
FROM stock_movements m JOIN assets a ON a.id = m.asset_id
WHERE m.receipt_id = $1 ORDER BY m.id;

-- name: AddReceiptLine :exec
-- created_at: when it was bought (the history and "last price" follow it).
INSERT INTO stock_movements (asset_id, delta, receipt_id, created_by, cost, currency, shop, created_at)
VALUES (@asset_id, @delta, @receipt_id, @created_by, sqlc.narg(cost), sqlc.narg(currency), @shop, @created_at);

-- name: SetReceiptLine :exec
UPDATE stock_movements SET delta = @delta, cost = sqlc.narg(cost), currency = sqlc.narg(currency) WHERE id = @id;

-- name: SetReceiptLinesShop :exec
UPDATE stock_movements SET shop = @shop WHERE receipt_id = @receipt_id;

-- name: SetReceiptLinesBought :exec
UPDATE stock_movements SET created_at = @created_at WHERE receipt_id = @receipt_id;

-- name: StockMovementReceipt :one
-- The receipt a line of a part's history is on, if any.
SELECT receipt_id FROM stock_movements WHERE id = @id AND asset_id = @asset_id;

-- name: ListReceiptFiles :many
SELECT id, key::text AS key, thumb_key, coalesce(width, 0)::int AS width, coalesce(height, 0)::int AS height,
       coalesce(size, 0)::bigint AS size, caption AS name
FROM media WHERE receipt_id = @receipt_id::bigint ORDER BY id;

-- name: CountReceiptFiles :one
SELECT count(*)::int FROM media WHERE receipt_id = @receipt_id::bigint;

-- name: AddReceiptFile :exec
INSERT INTO media (receipt_id, role, key, thumb_key, width, height, size, caption, created_by)
VALUES (@receipt_id::bigint, 'receipt', @key::text, sqlc.narg(thumb_key), sqlc.narg(width), sqlc.narg(height), @size::bigint, @name, @created_by);

-- name: DeleteReceiptFile :one
DELETE FROM media WHERE id = @id AND receipt_id = @receipt_id::bigint RETURNING key::text AS key, thumb_key;

-- name: ListReceiptFileKeysOfWorkshop :many
-- Files to remove after a workshop is deleted.
SELECT f.key::text AS key, f.thumb_key FROM media f JOIN receipts r ON r.id = f.receipt_id WHERE r.workshop_id = $1;
