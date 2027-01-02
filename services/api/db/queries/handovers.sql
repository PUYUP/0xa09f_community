-- Handing an item over to another workshop, with its history (handovers.go).

-- ---- offers -----------------------------------------------------------------------------

-- name: LockAsset :one
SELECT * FROM assets WHERE id = $1 FOR UPDATE;

-- name: AddHandover :one
INSERT INTO item_handovers (asset_id, item, kind, from_workshop_id, offered_by, to_user_id, to_email, note, with_documents, with_costs, with_identity)
VALUES (@asset_id, @item, @kind, @from_workshop_id, @offered_by, sqlc.narg(to_user_id), @to_email, @note, @with_documents, @with_costs, @with_identity)
RETURNING *;

-- name: AddMovedHandover :one
-- An item its own people moved: done at once.
INSERT INTO item_handovers (asset_id, item, kind, from_workshop_id, offered_by, to_workshop_id, with_documents, with_costs, with_identity, status, answered_at, answered_by)
VALUES (@asset_id, @item, @kind, @from_workshop_id, @moved_by, @to_workshop_id, @with_documents, @with_costs, @with_identity, 'moved', now(), @moved_by)
RETURNING id;

-- name: CountHandoversOfferedSince :one
SELECT count(*)::int FROM item_handovers WHERE offered_by = @offered_by AND status <> 'moved' AND created_at > @since;

-- name: ExpireStaleHandovers :exec
-- Lets the one-pending-offer index take a new one.
UPDATE item_handovers SET status = 'withdrawn', to_email = '', answered_at = now() WHERE asset_id = @asset_id::bigint AND status = 'pending' AND expires_at <= now();

-- name: WithdrawHandovers :many
-- The item is not offered any more: taken back, moved or deleted. Nobody
-- needs the address it was offered to after that.
UPDATE item_handovers SET status = 'withdrawn', to_email = '', answered_at = now(), answered_by = sqlc.narg(answered_by)
WHERE asset_id = @asset_id::bigint AND status = 'pending' RETURNING id;

-- name: PendingHandover :one
-- The offer an item is out on.
SELECT h.*, coalesce(t.handle, '')::text AS to_handle, coalesce(t.display_name, '')::text AS to_name,
       coalesce(o.handle, '')::text AS by_handle, coalesce(o.display_name, '')::text AS by_name
FROM item_handovers h
LEFT JOIN profiles t ON t.user_id = h.to_user_id
LEFT JOIN profiles o ON o.user_id = h.offered_by
WHERE h.asset_id = @asset_id::bigint AND h.status = 'pending' AND h.expires_at > now();

-- name: OfferFor :one
-- An offer as the one it is made to sees it: still open, the item still
-- where it was offered from, by someone who still may.
SELECT h.id, h.field, h.item, h.kind, coalesce((SELECT a.vehicle_type FROM assets a WHERE a.id = h.asset_id), '')::text AS vehicle_type, h.note, h.with_documents, h.with_costs,
       (h.with_identity AND EXISTS (SELECT 1 FROM vehicle_identities v WHERE v.asset_id = h.asset_id))::boolean AS with_identity, h.created_at, h.expires_at, h.asset_id::bigint AS asset_id,
       h.from_workshop_id::bigint AS from_workshop_id, h.offered_by,
       a.brand, a.model, a.people_only, a.content_id, w.name AS workshop_name, w.slug AS workshop_slug,
       coalesce(o.handle, '')::text AS by_handle, coalesce(o.display_name, '')::text AS by_name,
       can_see(@viewer::bigint, a.content_id)::boolean AS visible,
       EXISTS (SELECT 1 FROM visible_workshops(@viewer::bigint) v WHERE v.id = w.id)::boolean AS workshop_visible,
       (SELECT count(*) FROM asset_log_entries e WHERE e.asset_id = a.id)::int AS entries,
       ((SELECT count(*) FROM media m WHERE m.content_id = a.content_id AND m.role = 'photo')
        + (SELECT count(*) FROM asset_log_entries e JOIN media m ON m.content_id = e.content_id AND m.role = 'photo' WHERE e.asset_id = a.id))::int AS photos,
       (SELECT count(*) FROM media m WHERE m.content_id = a.content_id AND m.role = 'document')::int AS documents,
       coalesce((SELECT m.thumb_key FROM media m WHERE m.content_id = a.content_id AND m.role = 'photo' ORDER BY m.position, m.id LIMIT 1), '')::text AS cover
FROM item_handovers h
JOIN assets a ON a.id = h.asset_id AND a.workshop_id = h.from_workshop_id
JOIN workshops w ON w.id = h.from_workshop_id
JOIN workshop_members m ON m.workshop_id = w.id AND m.user_id = h.offered_by
     AND (m.role IN ('owner', 'admin') OR (m.role = 'member' AND a.created_by = h.offered_by))
LEFT JOIN profiles o ON o.user_id = h.offered_by
WHERE h.id = @id AND h.status = 'pending' AND h.expires_at > now()
  AND (h.to_user_id = @viewer::bigint OR (h.to_email <> '' AND h.to_email = @email::text));

-- name: ListOffersFor :many
-- What is offered to someone, the newest first; not by people they blocked.
SELECT h.id, h.field, h.item, h.kind, coalesce((SELECT a.vehicle_type FROM assets a WHERE a.id = h.asset_id), '')::text AS vehicle_type, h.created_at, h.expires_at, w.name AS workshop_name,
       coalesce(o.handle, '')::text AS by_handle, coalesce(o.display_name, '')::text AS by_name
FROM item_handovers h
JOIN assets a ON a.id = h.asset_id AND a.workshop_id = h.from_workshop_id
JOIN workshops w ON w.id = h.from_workshop_id
JOIN workshop_members m ON m.workshop_id = w.id AND m.user_id = h.offered_by
     AND (m.role IN ('owner', 'admin') OR (m.role = 'member' AND a.created_by = h.offered_by))
LEFT JOIN profiles o ON o.user_id = h.offered_by
WHERE h.status = 'pending' AND h.expires_at > now()
  AND (h.to_user_id = @viewer::bigint OR (h.to_email <> '' AND h.to_email = @email::text))
  AND NOT EXISTS (SELECT 1 FROM message_blocks b WHERE b.blocker_id = @viewer::bigint AND b.blocked_id = h.offered_by)
ORDER BY h.id DESC LIMIT 100;

-- name: LockHandover :one
SELECT * FROM item_handovers WHERE id = $1 AND status = 'pending' FOR UPDATE;

-- name: AnswerHandover :exec
UPDATE item_handovers SET status = @status, answered_at = now(), answered_by = @answered_by,
    to_user_id = @answered_by, to_email = '', to_workshop_id = sqlc.narg(to_workshop_id)
WHERE id = @id;

-- name: ListWorkshopHandovers :many
-- What went from a workshop to another, and what is on offer: the newest
-- first. Where it is now only when the viewer may look there.
SELECT h.id, h.field, h.item, h.kind, coalesce((SELECT a.vehicle_type FROM assets a WHERE a.id = h.asset_id), '')::text AS vehicle_type, h.status, h.created_at, h.expires_at, h.answered_at, h.with_documents, h.with_costs, h.to_email,
       coalesce(o.handle, '')::text AS by_handle, coalesce(o.display_name, '')::text AS by_name,
       coalesce(t.handle, '')::text AS to_handle, coalesce(t.display_name, '')::text AS to_name,
       coalesce(tw.name, '')::text AS to_workshop,
       CASE WHEN a.content_id IS NOT NULL AND can_see(@viewer::bigint, a.content_id) THEN a.id ELSE 0 END::bigint AS asset_id,
       coalesce(aw.slug, '')::text AS now_slug
FROM item_handovers h
LEFT JOIN profiles o ON o.user_id = h.offered_by
LEFT JOIN profiles t ON t.user_id = h.to_user_id
LEFT JOIN workshops tw ON tw.id = h.to_workshop_id AND tw.id IN (SELECT v.id FROM visible_workshops(@viewer::bigint) v)
LEFT JOIN assets a ON a.id = h.asset_id
LEFT JOIN workshops aw ON aw.id = a.workshop_id
WHERE h.from_workshop_id = @workshop_id::bigint
  AND (h.status IN ('accepted', 'moved') OR (h.status = 'pending' AND h.expires_at > now() AND h.asset_id IS NOT NULL))
  AND (@before::bigint = 0 OR h.id < @before::bigint)
ORDER BY h.id DESC LIMIT @max_rows;

-- name: CountWorkshopHandovers :one
SELECT count(*)::int FROM item_handovers h
WHERE h.from_workshop_id = @workshop_id::bigint
  AND (h.status IN ('accepted', 'moved') OR (h.status = 'pending' AND h.expires_at > now() AND h.asset_id IS NOT NULL));

-- name: ListWorkshopsToMoveTo :many
-- Someone's workshops where they may add items.
SELECT w.id, w.slug, w.name, w.visibility, w.fields FROM workshops w
JOIN workshop_members m ON m.workshop_id = w.id AND m.user_id = @user_id
WHERE m.role IN ('owner', 'admin', 'member') AND w.id <> @not_id::bigint
ORDER BY w.name, w.id;

-- ---- the move itself -----------------------------------------------------------------------
-- In one transaction with the item locked, in the order of moveItem.

-- name: UnlinkUsedTools :exec
-- The tools are the old workshop's: entries keep their names. Also where the
-- item, a tool, was used on others.
UPDATE asset_log_tools l SET name = t.name, tool_id = NULL
FROM assets t WHERE t.id = l.tool_id AND (l.asset_id = @item OR l.tool_id = @item);

-- name: UnlinkReadingTools :exec
UPDATE reading_sheets r SET tool_name = t.name, tool_id = NULL
FROM assets t WHERE t.id = r.tool_id AND (r.asset_id = @item OR r.tool_id = @item);

-- name: UnlinkFittedParts :exec
UPDATE asset_log_parts l SET name = p.name, part_number = p.part_number, part_id = NULL
FROM assets p WHERE p.id = l.part_id AND l.asset_id = @item;

-- name: ListUnwrittenParts :many
-- Parts used on the item without a logbook entry, per job.
SELECT coalesce(m.job_id, 0)::bigint AS job_id, p.name, p.part_number, p.unit, coalesce(p.origin, '')::text AS origin,
       sum(-m.delta)::numeric AS quantity, max(m.created_at)::timestamptz AS used_at
FROM stock_movements m JOIN assets p ON p.id = m.asset_id
WHERE m.device_id = @item::bigint AND m.log_entry_id IS NULL
GROUP BY 1, p.id, p.name, p.part_number, p.unit, p.origin
ORDER BY 1, max(m.created_at), p.id;

-- name: DeleteEntryActivity :exec
-- An entry that only puts something on record is no news.
DELETE FROM activities a USING asset_log_entries e WHERE e.id = @entry_id AND a.content_id = e.content_id;

-- name: StockCostsToItem :exec
-- What the parts from the stock cost, as costs of the item's own: the stock
-- stays behind.
INSERT INTO item_costs (asset_id, job_id, kind, description, paid_on, amount, currency, created_by)
SELECT @item::bigint, x.job_id, 'part', left(x.name, 160) || ' × ' || trim_scale(x.n) || CASE x.unit WHEN 'pcs' THEN '' ELSE ' ' || x.unit END, x.used_on, x.cost, x.currency, x.created_by
FROM (
    SELECT coalesce(e.job_id, m.job_id) AS job_id, p.name, p.unit, sum(-m.delta) AS n, max(m.created_at)::date AS used_on,
           sum(u.cost)::bigint AS cost, u.currency, min(m.created_by) AS created_by
    FROM stock_movements m
    JOIN assets p ON p.id = m.asset_id
    LEFT JOIN asset_log_entries e ON e.id = m.log_entry_id
    CROSS JOIN LATERAL stock_use_cost(m.asset_id, m.created_at, m.id, -m.delta) u
    WHERE m.device_id = @item::bigint
    GROUP BY 1, p.id, p.name, p.unit, u.currency
) x;

-- name: ReceiptCostsToItem :exec
INSERT INTO item_costs (asset_id, kind, description, vendor, paid_on, amount, currency, created_by)
SELECT @item::bigint, 'shipping', 'Shipping', r.shop, r.bought_on, r.shipping, r.currency, r.created_by
FROM receipts r WHERE r.asset_id = @item::bigint AND r.shipping > 0 AND r.currency IS NOT NULL;

-- name: DropItemCosts :exec
DELETE FROM item_costs WHERE asset_id = @item;

-- name: DropJobBudgets :exec
UPDATE item_jobs SET budget = NULL, currency = NULL WHERE asset_id = @item AND budget IS NOT NULL;

-- name: KeepMissingLines :exec
-- Of the parts needed only those still missing go along, as many as missing.
WITH used AS MATERIALIZED (
    SELECT b.id, b.quantity - u.used AS missing FROM asset_bom b JOIN bom_use(ARRAY[@item::bigint]) u ON u.line_id = b.id WHERE b.asset_id = @item::bigint
), gone AS (
    DELETE FROM asset_bom b USING used u WHERE b.id = u.id AND u.missing <= 0
)
UPDATE asset_bom b SET quantity = u.missing FROM used u WHERE b.id = u.id AND u.missing > 0 AND u.missing <> b.quantity;

-- name: ListMissingParts :many
-- The parts behind those lines.
SELECT p.* FROM assets p WHERE p.id IN (SELECT b.part_id FROM asset_bom b WHERE b.asset_id = @item::bigint) ORDER BY p.id;

-- name: SamePartIn :one
-- The same part in another workshop, of a field that goes with the item's
-- (taken: already stands for another one of the list).
SELECT p.id FROM assets p
WHERE p.workshop_id = @workshop_id::bigint AND p.kind = 'part' AND lower(p.name) = lower(@name::text) AND lower(p.part_number) = lower(@part_number::text)
  AND p.unit = @unit::text AND fields_match(@field::text, p.field) AND NOT p.id = ANY(@taken::bigint[])
ORDER BY p.id LIMIT 1;

-- name: CopyPart :one
-- A part as the new workshop's own, none in stock. Not the notes, the place
-- and the prices: those are the old workshop's.
INSERT INTO assets (workshop_id, kind, field, name, brand, model, part_number, unit, spec, equivalents, quantity, created_by)
SELECT @workshop_id::bigint, 'part', @field::text, p.name, p.brand, p.model, p.part_number, p.unit, p.spec, p.equivalents, 0, @created_by::bigint
FROM assets p WHERE p.id = @part_id::bigint
RETURNING id;

-- name: PointBOMAt :exec
UPDATE asset_bom SET part_id = @to_part::bigint WHERE asset_id = @item::bigint AND part_id = @from_part::bigint;

-- name: PointNeededAt :exec
UPDATE asset_log_needed SET part_id = @to_part::bigint WHERE asset_id = @item::bigint AND part_id = @from_part::bigint;

-- name: DropNeededFrom :exec
-- What entries said was needed and came since: it is in the parts fitted.
DELETE FROM asset_log_needed n USING assets p WHERE n.asset_id = @item::bigint AND p.id = n.part_id AND p.workshop_id IS DISTINCT FROM @workshop_id::bigint;

-- name: UnlinkStockFromItem :exec
-- The stock's own history stays, by the item's name.
UPDATE stock_movements m SET device_id = NULL, job_id = NULL, log_entry_id = NULL,
    reason = left(CASE WHEN m.reason = '' THEN 'Used on ' || @name::text ELSE m.reason || ' (used on ' || @name::text || ')' END, 200)
WHERE m.device_id = @item::bigint;

-- name: UnlinkReceipts :exec
UPDATE receipts SET asset_id = NULL WHERE asset_id = @item::bigint;

-- name: UnlinkInvoices :exec
UPDATE invoices SET asset_id = NULL WHERE asset_id = @item::bigint;

-- name: UnlinkEstimates :exec
UPDATE estimates SET asset_id = NULL WHERE asset_id = @item::bigint;

-- name: ReturnDrafts :exec
-- Notes not posted yet are their author's: those who do not work in the new
-- workshop keep them in the old one, as quick logs without an item.
UPDATE log_drafts d SET asset_id = NULL, job_id = NULL, finished_job = false, status = '', workshop_id = @from_workshop_id::bigint
WHERE d.asset_id = @item::bigint
  AND NOT EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = @to_workshop_id::bigint AND m.user_id = d.author_id AND m.role IN ('owner', 'admin', 'member'));

-- name: DropItemDocuments :many
DELETE FROM media m USING assets a WHERE a.id = @item AND m.content_id = a.content_id AND m.role = 'document' RETURNING m.key;

-- name: MoveAsset :one
-- To the new workshop. By someone else's hand the history so far is kept as
-- it is from now on (handed_over_at), and it is its new owner's item.
UPDATE assets a SET workshop_id = @workshop_id::bigint, field = @field, people_only = @people_only, service_id = NULL,
    owner_name = CASE WHEN @keep_owner::boolean THEN a.owner_name ELSE '' END,
    owner_address = CASE WHEN @keep_owner::boolean THEN a.owner_address ELSE '' END,
    owner_contact = CASE WHEN @keep_owner::boolean THEN a.owner_contact ELSE '' END,
    budget = CASE WHEN @keep_budget::boolean THEN a.budget END,
    budget_currency = CASE WHEN @keep_budget::boolean THEN a.budget_currency END,
    created_by = CASE WHEN @handed_over::boolean OR NOT EXISTS (
            SELECT 1 FROM workshop_members m WHERE m.workshop_id = @workshop_id::bigint AND m.user_id = a.created_by) THEN @by_user::bigint ELSE a.created_by END,
    handed_over_at = CASE WHEN @handed_over::boolean THEN now() ELSE a.handed_over_at END,
    updated_at = now()
WHERE a.id = @id
RETURNING *;
