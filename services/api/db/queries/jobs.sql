-- ---- jobs inside a repair or project --------------------------------------------------

-- name: ListItemJobs :many
-- In their order, with what was written and how long it took.
SELECT j.id, j.name, j.note, j.status, j.budget, j.currency, j.done_at, j.created_at,
       coalesce(l.entries, 0)::int AS entries, coalesce(l.minutes, 0)::bigint AS minutes, coalesce(l.last_entry, 0)::bigint AS last_entry
FROM item_jobs j
LEFT JOIN LATERAL (
    SELECT count(*) AS entries, sum(e.minutes) AS minutes, (array_agg(e.id ORDER BY e.worked_at DESC, e.id DESC))[1] AS last_entry
    FROM asset_log_entries e WHERE e.job_id = j.id
) l ON true
WHERE j.asset_id = $1 ORDER BY j.position, j.id;

-- name: ListItemJobTasks :many
SELECT t.id, t.job_id, t.text, t.done_at FROM item_job_tasks t JOIN item_jobs j ON j.id = t.job_id
WHERE j.asset_id = $1 ORDER BY t.job_id, t.position, t.id;

-- name: GetItemJob :one
SELECT * FROM item_jobs WHERE id = @id AND asset_id = @asset_id;

-- name: CountItemJobs :one
SELECT count(*)::int FROM item_jobs WHERE asset_id = $1;

-- name: AddItemJob :one
-- At the end of the list.
INSERT INTO item_jobs (asset_id, name, note, status, budget, currency, created_by, done_at, position)
VALUES (@asset_id, @name, @note, @status, sqlc.narg(budget), sqlc.narg(currency), @created_by, CASE WHEN @status::text = 'done' THEN now() END,
        (SELECT coalesce(max(p.position), -1) + 1 FROM item_jobs p WHERE p.asset_id = @asset_id))
RETURNING *;

-- name: SetItemJob :one
UPDATE item_jobs SET name = @name, note = @note, status = @status, budget = sqlc.narg(budget), currency = sqlc.narg(currency),
    done_at = CASE WHEN @status::text = 'done' THEN coalesce(done_at, now()) END, updated_at = now()
WHERE id = @id AND asset_id = @asset_id
RETURNING *;

-- name: StartItemJob :exec
-- The first entry in a job starts it.
UPDATE item_jobs SET status = 'in_progress', updated_at = now() WHERE id = $1 AND status = 'todo';

-- name: FinishItemJob :exec
UPDATE item_jobs SET status = 'done', done_at = @done_at::timestamptz, updated_at = now() WHERE id = @id;

-- name: ReopenItemJob :exec
-- No entry finishes it any more.
UPDATE item_jobs j SET status = 'in_progress', done_at = NULL, updated_at = now()
WHERE j.id = $1 AND j.status = 'done' AND NOT EXISTS (SELECT 1 FROM asset_log_entries e WHERE e.job_id = j.id AND e.finished_job);

-- name: SetItemJobOrder :exec
UPDATE item_jobs j SET position = o.ord::int
FROM unnest(@ids::bigint[]) WITH ORDINALITY AS o(id, ord) WHERE j.id = o.id AND j.asset_id = @asset_id;

-- name: DeleteItemJob :execrows
-- Its entries and costs stay with the item (trigger job_gone).
DELETE FROM item_jobs WHERE id = @id AND asset_id = @asset_id;

-- name: CountJobTasks :one
SELECT count(*)::int FROM item_job_tasks WHERE job_id = $1;

-- name: AddJobTask :one
INSERT INTO item_job_tasks (job_id, text, position)
VALUES (@job_id, @text, (SELECT coalesce(max(p.position), -1) + 1 FROM item_job_tasks p WHERE p.job_id = @job_id))
RETURNING *;

-- name: SetJobTask :one
-- text '': unchanged; done NULL: unchanged.
UPDATE item_job_tasks t SET text = CASE WHEN @text::text = '' THEN t.text ELSE @text::text END,
    done_at = CASE WHEN sqlc.narg(done)::boolean IS NULL THEN t.done_at WHEN sqlc.narg(done)::boolean THEN coalesce(t.done_at, now()) END,
    done_by = CASE WHEN sqlc.narg(done)::boolean IS NULL THEN t.done_by WHEN sqlc.narg(done)::boolean THEN coalesce(t.done_by, @by::bigint) END
WHERE t.id = @id AND t.job_id = @job_id
RETURNING *;

-- name: DeleteJobTask :execrows
DELETE FROM item_job_tasks WHERE id = @id AND job_id = @job_id;

-- name: SetJobTaskOrder :exec
UPDATE item_job_tasks t SET position = o.ord::int
FROM unnest(@ids::bigint[]) WITH ORDINALITY AS o(id, ord) WHERE t.id = o.id AND t.job_id = @job_id;

-- name: ItemMinutes :one
-- How long all of an item's entries took.
SELECT coalesce(sum(minutes), 0)::bigint FROM asset_log_entries WHERE asset_id = $1;

-- ---- costs ------------------------------------------------------------------------------

-- name: ItemCostTotals :many
-- What an item cost, per job (0: none), kind and currency: parts from the
-- stock by what had been paid for them (kind stock; currency '': how many of
-- them have no price), its own costs, and the shipping on its receipts.
SELECT coalesce(x.job_id, 0)::bigint AS job_id, x.kind::text AS kind, x.currency::text AS currency,
       sum(x.amount)::bigint AS amount, count(DISTINCT x.part_id)::int AS parts
FROM (
    SELECT coalesce(e.job_id, m.job_id) AS job_id, 'stock'::text AS kind, coalesce(u.currency, '')::text AS currency, coalesce(u.cost, 0)::bigint AS amount, m.asset_id AS part_id
    FROM stock_movements m
    LEFT JOIN asset_log_entries e ON e.id = m.log_entry_id
    LEFT JOIN LATERAL stock_use_cost(m.asset_id, m.created_at, m.id, -m.delta) u ON true
    WHERE m.device_id = @asset_id::bigint
    UNION ALL
    SELECT c.job_id, c.kind, c.currency, CASE WHEN c.kind = 'money_back' THEN -c.amount ELSE c.amount END, NULL
    FROM item_costs c WHERE c.asset_id = @asset_id::bigint
    UNION ALL
    SELECT NULL, 'shipping', r.currency, r.shipping, NULL
    FROM receipts r WHERE r.asset_id = @asset_id::bigint AND r.shipping > 0
) x
GROUP BY 1, 2, 3 ORDER BY 1, 2, 3;

-- name: ListItemCosts :many
SELECT c.*, coalesce(p.display_name, '')::text AS by_name, coalesce(p.handle, '')::text AS by_handle
FROM item_costs c LEFT JOIN profiles p ON p.user_id = c.created_by
WHERE c.asset_id = $1 ORDER BY c.paid_on DESC, c.id DESC;

-- name: ListItemReceipts :many
-- The receipts of purchases for an item, the last bought first.
SELECT r.id, r.shop, r.bought_on, r.shipping, r.currency,
       (SELECT count(*) FROM stock_movements m WHERE m.receipt_id = r.id)::int AS parts
FROM receipts r WHERE r.asset_id = @asset_id::bigint ORDER BY r.bought_on DESC, r.id DESC LIMIT 100;

-- name: CountItemCosts :one
SELECT count(*)::int FROM item_costs WHERE asset_id = $1;

-- name: AddItemCost :one
INSERT INTO item_costs (asset_id, job_id, kind, description, vendor, paid_on, amount, currency, created_by)
VALUES (@asset_id, sqlc.narg(job_id), @kind, @description, @vendor, @paid_on, @amount, @currency, @created_by)
RETURNING id;

-- name: SetItemCost :execrows
UPDATE item_costs SET job_id = sqlc.narg(job_id), kind = @kind, description = @description, vendor = @vendor, paid_on = @paid_on,
    amount = @amount, currency = @currency, updated_at = now()
WHERE id = @id AND asset_id = @asset_id;

-- name: DeleteItemCost :execrows
DELETE FROM item_costs WHERE id = @id AND asset_id = @asset_id;

-- name: SetItemBudget :exec
UPDATE assets SET budget = sqlc.narg(budget), budget_currency = sqlc.narg(currency), updated_at = now() WHERE id = @id;
