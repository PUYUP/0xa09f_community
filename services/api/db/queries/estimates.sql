-- name: NextEstimateNumber :one
-- Locks the workshop's row until the estimate is stored, like invoices.
UPDATE workshops SET last_estimate = last_estimate + 1 WHERE id = $1 RETURNING last_estimate;

-- name: AddEstimate :one
INSERT INTO estimates (workshop_id, asset_id, number, issued_on, valid_until, customer_name, customer_address, customer_contact, item, currency, discount, note, created_by)
VALUES (@workshop_id, @asset_id, @number, @issued_on, sqlc.narg(valid_until), @customer_name, @customer_address, @customer_contact, @item, @currency, @discount, @note, @created_by)
RETURNING id;

-- name: SetEstimate :exec
UPDATE estimates SET issued_on = @issued_on, valid_until = sqlc.narg(valid_until), customer_name = @customer_name, customer_address = @customer_address,
    customer_contact = @customer_contact, item = @item, discount = @discount, note = @note, updated_at = now()
WHERE id = @id;

-- name: SetEstimateStatus :exec
-- sent_on stays once it was sent; a draft was not sent after all.
UPDATE estimates SET status = @status, answered_on = sqlc.narg(answered_on), updated_at = now(),
    sent_on = CASE WHEN @status = 'draft' THEN NULL ELSE coalesce(sent_on, sqlc.narg(sent_on)) END
WHERE id = @id;

-- name: DeleteEstimate :execrows
DELETE FROM estimates WHERE id = @id AND workshop_id = @workshop_id;

-- name: GetEstimate :one
SELECT e.*, coalesce(a.name, '')::text AS asset_name
FROM estimates e LEFT JOIN assets a ON a.id = e.asset_id
WHERE e.id = @id AND e.workshop_id = @workshop_id;

-- name: GetEstimateForUpdate :one
SELECT * FROM estimates WHERE id = @id AND workshop_id = @workshop_id FOR UPDATE;

-- name: ListEstimateLines :many
SELECT kind, description, quantity, unit, unit_price FROM estimate_lines WHERE estimate_id = $1 ORDER BY id;

-- name: AddEstimateLine :exec
INSERT INTO estimate_lines (estimate_id, kind, description, quantity, unit, unit_price) VALUES (@estimate_id, @kind, @description, @quantity, @unit, @unit_price);

-- name: DeleteEstimateLines :exec
DELETE FROM estimate_lines WHERE estimate_id = $1;

-- name: ListEstimates :many
-- A workshop's estimates, the newest number first; `before`: the last number
-- already shown; open: not answered yet only; asset: one repair's (0: all).
SELECT e.id, e.number, e.status, e.issued_on, e.valid_until, e.customer_name, e.item, e.currency,
       (coalesce((SELECT sum(round(l.quantity * l.unit_price)) FROM estimate_lines l WHERE l.estimate_id = e.id), 0) - e.discount)::bigint AS total,
       (SELECT count(*) FROM invoices i WHERE i.estimate_id = e.id)::int AS invoices
FROM estimates e
WHERE e.workshop_id = @workshop_id AND (@before::int = 0 OR e.number < @before) AND (NOT @open::boolean OR e.status IN ('draft', 'sent'))
  AND (@asset::bigint = 0 OR e.asset_id = @asset)
ORDER BY e.number DESC
LIMIT @max_rows;

-- name: CountEstimates :one
SELECT count(*)::int AS estimates, (count(*) FILTER (WHERE status IN ('draft', 'sent')))::int AS open FROM estimates WHERE workshop_id = $1;

-- name: InvoicesOfEstimate :many
SELECT id, number FROM invoices WHERE estimate_id = @estimate_id::bigint ORDER BY number;

-- name: WorkedHours :many
-- How long a repair took, by job, in the order of the jobs; what is in none last.
SELECT coalesce(j.name, '')::text AS job, sum(e.minutes)::bigint AS minutes
FROM asset_log_entries e LEFT JOIN item_jobs j ON j.id = e.job_id
WHERE e.asset_id = $1 AND e.minutes > 0
GROUP BY j.id, j.name, j.position ORDER BY (j.id IS NULL), j.position, j.id;

-- name: NeededForEstimate :many
-- The parts a repair needs, a line each, with what one costs at its last price
-- (currency '': not known).
SELECT a.name, a.unit, sum(b.quantity)::numeric AS quantity, coalesce(p.currency, '')::text AS currency, coalesce(p.cost, 0)::bigint AS cost, coalesce(p.delta, 1)::numeric AS bought
FROM asset_bom b JOIN assets a ON a.id = b.part_id
LEFT JOIN LATERAL (
    SELECT m.cost, m.currency, m.delta FROM stock_movements m WHERE m.asset_id = a.id AND m.cost IS NOT NULL AND m.delta > 0 ORDER BY m.created_at DESC, m.id DESC LIMIT 1
) p ON true
WHERE b.asset_id = $1
GROUP BY a.id, a.name, a.unit, p.cost, p.currency, p.delta ORDER BY min(b.id);
