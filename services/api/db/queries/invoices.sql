-- name: NextInvoiceNumber :one
-- Locks the workshop's row until the invoice is stored, so two at once get
-- different numbers.
UPDATE workshops SET last_invoice = last_invoice + 1 WHERE id = $1 RETURNING last_invoice;

-- name: AddInvoice :one
INSERT INTO invoices (workshop_id, asset_id, number, issued_on, customer_name, customer_address, customer_contact, item, currency, discount, note, created_by, estimate_id, warranty_until, warranty_note)
VALUES (@workshop_id, @asset_id, @number, @issued_on, @customer_name, @customer_address, @customer_contact, @item, @currency, @discount, @note, @created_by, sqlc.narg(estimate_id), sqlc.narg(warranty_until), @warranty_note)
RETURNING id;

-- name: SetInvoice :exec
UPDATE invoices SET issued_on = @issued_on, customer_name = @customer_name, customer_address = @customer_address,
    customer_contact = @customer_contact, item = @item, discount = @discount, note = @note,
    warranty_until = sqlc.narg(warranty_until), warranty_note = @warranty_note, updated_at = now()
WHERE id = @id;

-- name: SetInvoicePaid :execrows
UPDATE invoices SET paid_on = sqlc.narg(paid_on), updated_at = now() WHERE id = @id AND workshop_id = @workshop_id;

-- name: DeleteInvoice :execrows
DELETE FROM invoices WHERE id = @id AND workshop_id = @workshop_id;

-- name: GetInvoice :one
SELECT i.*, coalesce(a.name, '')::text AS asset_name, coalesce(e.number, 0)::int AS estimate_number
FROM invoices i LEFT JOIN assets a ON a.id = i.asset_id LEFT JOIN estimates e ON e.id = i.estimate_id
WHERE i.id = @id AND i.workshop_id = @workshop_id;

-- name: GetInvoiceForUpdate :one
SELECT * FROM invoices WHERE id = @id AND workshop_id = @workshop_id FOR UPDATE;

-- name: ListInvoiceLines :many
SELECT kind, description, quantity, unit, unit_price FROM invoice_lines WHERE invoice_id = $1 ORDER BY id;

-- name: AddInvoiceLine :exec
INSERT INTO invoice_lines (invoice_id, kind, description, quantity, unit, unit_price) VALUES (@invoice_id, @kind, @description, @quantity, @unit, @unit_price);

-- name: DeleteInvoiceLines :exec
DELETE FROM invoice_lines WHERE invoice_id = $1;

-- name: ListInvoices :many
-- A workshop's invoices, the newest number first; `before`: the last number
-- already shown; unpaid: those not paid yet only; asset: one repair's (0: all).
SELECT i.id, i.number, i.issued_on, i.paid_on, i.warranty_until, i.customer_name, i.item, i.currency,
       (coalesce((SELECT sum(round(l.quantity * l.unit_price)) FROM invoice_lines l WHERE l.invoice_id = i.id), 0) - i.discount)::bigint AS total
FROM invoices i
WHERE i.workshop_id = @workshop_id AND (@before::int = 0 OR i.number < @before) AND (NOT @unpaid::boolean OR i.paid_on IS NULL)
  AND (@asset::bigint = 0 OR i.asset_id = @asset)
ORDER BY i.number DESC
LIMIT @max_rows;

-- name: InvoiceTotals :many
-- All of a workshop's invoices together, per currency: how many, how many are
-- not paid yet, and what those come to.
SELECT i.currency, count(*)::int AS invoices, (count(*) FILTER (WHERE i.paid_on IS NULL))::int AS unpaid,
       coalesce(sum(coalesce((SELECT sum(round(l.quantity * l.unit_price)) FROM invoice_lines l WHERE l.invoice_id = i.id), 0) - i.discount)
           FILTER (WHERE i.paid_on IS NULL), 0)::bigint AS to_pay
FROM invoices i WHERE i.workshop_id = $1
GROUP BY i.currency ORDER BY i.currency;

-- name: CountInvoices :one
SELECT count(*)::int AS invoices, (count(*) FILTER (WHERE paid_on IS NULL))::int AS unpaid FROM invoices WHERE workshop_id = $1;

-- name: PartsForInvoice :many
-- The parts that went into a repair, a line each, with what they cost in all
-- (currency '': not known, or in more than one).
SELECT a.name, a.unit, sum(-m.delta)::numeric AS quantity,
       (CASE WHEN count(*) = count(u.cost) AND min(u.currency) = max(u.currency) THEN sum(u.cost) ELSE 0 END)::bigint AS cost,
       (CASE WHEN count(*) = count(u.cost) AND min(u.currency) = max(u.currency) THEN min(u.currency) ELSE '' END)::text AS currency
FROM stock_movements m
JOIN assets a ON a.id = m.asset_id
LEFT JOIN LATERAL stock_use_cost(m.asset_id, m.created_at, m.id, -m.delta) u ON true
WHERE m.device_id = $1
GROUP BY a.id, a.name, a.unit HAVING sum(-m.delta) > 0
ORDER BY min(m.id);
