-- What came off a vehicle and in which bag it is. For its workshop's people
-- only: nothing a visitor sees may read removed_parts, sent_out or
-- sent_out_parts.

-- name: ListRemovedParts :many
-- By the number on the bag. out_id, shop, promised_on: where it is, when it is
-- out for work.
SELECT r.*, coalesce(j.name, '')::text AS job_name, coalesce(p.display_name, '')::text AS state_by_name, coalesce(p.handle, '')::text AS state_by_handle,
       coalesce(o.mark, '')::text AS mark, o.year AS mark_year, coalesce(s.id, 0)::bigint AS out_id, coalesce(s.shop, '')::text AS shop, s.promised_on
FROM removed_parts r
LEFT JOIN item_jobs j ON j.id = r.job_id
LEFT JOIN profiles p ON p.user_id = r.state_by
LEFT JOIN vehicle_originality o ON o.removed_part_id = r.id
LEFT JOIN sent_out_parts t ON t.removed_part_id = r.id AND t.state = 'out'
LEFT JOIN sent_out s ON s.id = t.sent_out_id
WHERE r.asset_id = @asset_id AND (@one::bigint = 0 OR r.id = @one)
ORDER BY r.number;

-- name: ListBagPhotos :many
SELECT m.id, m.removed_part_id::bigint AS bag_id, m.key::text AS key, m.thumb_key::text AS thumb_key, coalesce(m.width, 0)::int AS width, coalesce(m.height, 0)::int AS height, m.caption, m.scene
FROM media m JOIN removed_parts r ON r.id = m.removed_part_id
WHERE r.asset_id = @asset_id AND (@one::bigint = 0 OR r.id = @one)
ORDER BY m.id;

-- name: CountBags :one
-- For the tab: all, those whose place is still open, and the shipments with
-- something still out.
SELECT (SELECT count(*) FROM removed_parts r WHERE r.asset_id = @asset_id)::int AS total,
       (SELECT count(*) FROM removed_parts r WHERE r.asset_id = @asset_id AND r.state = 'off')::int AS off,
       (SELECT coalesce(max(r.number), 0) + 1 FROM removed_parts r WHERE r.asset_id = @asset_id)::int AS next_number,
       (SELECT count(*) FROM sent_out s WHERE s.asset_id = @asset_id)::int AS sent,
       (SELECT count(*) FROM sent_out s WHERE s.asset_id = @asset_id
          AND EXISTS (SELECT 1 FROM sent_out_parts t WHERE t.sent_out_id = s.id AND t.state = 'out'))::int AS sent_open,
       (SELECT count(*) FROM sent_out s WHERE s.asset_id = @asset_id AND s.promised_on < (now() AT TIME ZONE 'UTC')::date
          AND EXISTS (SELECT 1 FROM sent_out_parts t WHERE t.sent_out_id = s.id AND t.state = 'out'))::int AS sent_overdue;

-- name: BagNumbered :one
-- The bag with this number on it: what the code on its label says.
SELECT id FROM removed_parts WHERE asset_id = @asset_id AND number = @number;

-- name: GetRemovedPart :one
SELECT * FROM removed_parts WHERE id = @id AND asset_id = @asset_id FOR UPDATE;

-- name: AddRemovedPart :one
INSERT INTO removed_parts (asset_id, number, name, origin, side, fastener_count, fasteners, stored_at, verdict, kept, note, job_id, removed_on, created_by)
VALUES (@asset_id, @number, @name, @origin, @side, sqlc.narg(fastener_count), @fasteners, @stored_at, @verdict, @kept, @note, sqlc.narg(job_id), @removed_on, @created_by)
RETURNING id;

-- name: SetRemovedPart :exec
UPDATE removed_parts SET number = @number, name = @name, origin = @origin, side = @side, fastener_count = sqlc.narg(fastener_count), fasteners = @fasteners,
    stored_at = @stored_at, verdict = @verdict, kept = @kept, note = @note, job_id = sqlc.narg(job_id), removed_on = @removed_on, updated_at = now()
WHERE id = @id;

-- name: SetRemovedPartState :exec
UPDATE removed_parts SET state = @state, state_on = sqlc.narg(state_on), state_by = sqlc.narg(state_by), state_why = @state_why, updated_at = now() WHERE id = @id;

-- name: MoveRemovedParts :execrows
-- Several bags to another shelf or box at once.
UPDATE removed_parts SET stored_at = @stored_at, updated_at = now() WHERE asset_id = @asset_id AND id = ANY(@ids::bigint[]);

-- name: BagIsOutAt :one
SELECT s.shop FROM sent_out_parts t JOIN sent_out s ON s.id = t.sent_out_id WHERE t.removed_part_id = @bag_id::bigint AND t.state = 'out';

-- name: DeleteRemovedPart :execrows
DELETE FROM removed_parts WHERE id = @id AND asset_id = @asset_id;

-- name: CountBagPhotos :one
SELECT count(*)::int FROM media WHERE removed_part_id = @bag_id::bigint;

-- name: AddBagPhoto :one
INSERT INTO media (removed_part_id, role, key, thumb_key, width, height, created_by)
VALUES (@bag_id::bigint, 'bag', @key::text, @thumb_key::text, @width::int, @height::int, @created_by)
RETURNING id;

-- name: DeleteBagPhoto :one
DELETE FROM media m USING removed_parts r
WHERE m.id = @id AND m.removed_part_id = r.id AND r.id = @bag_id AND r.asset_id = @asset_id
RETURNING m.key::text AS key, m.thumb_key::text AS thumb_key;

-- name: ListBagPhotoKeys :many
-- Files to remove with a bag (one), or with the vehicle (0: all of them).
SELECT m.key::text AS key, m.thumb_key::text AS thumb_key FROM media m JOIN removed_parts r ON r.id = m.removed_part_id
WHERE r.asset_id = @asset_id AND (@one::bigint = 0 OR r.id = @one);

-- ---- out for work -----------------------------------------------------------------------

-- name: ListSentOut :many
-- Those with something still out first, by the day it was promised for.
SELECT s.*, coalesce(j.name, '')::text AS job_name, c.amount, c.currency,
       EXISTS (SELECT 1 FROM sent_out_parts t WHERE t.sent_out_id = s.id AND t.state = 'out')::boolean AS open
FROM sent_out s LEFT JOIN item_jobs j ON j.id = s.job_id LEFT JOIN item_costs c ON c.id = s.cost_id
WHERE s.asset_id = @asset_id AND (@one::bigint = 0 OR s.id = @one)
ORDER BY open DESC, CASE WHEN EXISTS (SELECT 1 FROM sent_out_parts t WHERE t.sent_out_id = s.id AND t.state = 'out') THEN s.promised_on END NULLS LAST, s.sent_on DESC, s.id DESC;

-- name: ListSentOutParts :many
SELECT t.*, coalesce(r.number, 0)::int AS bag FROM sent_out_parts t LEFT JOIN removed_parts r ON r.id = t.removed_part_id
WHERE t.asset_id = @asset_id AND (@one::bigint = 0 OR t.sent_out_id = @one) ORDER BY t.id;

-- name: CountSentOut :one
SELECT count(*)::int FROM sent_out WHERE asset_id = $1;

-- name: GetSentOut :one
SELECT * FROM sent_out WHERE id = @id AND asset_id = @asset_id FOR UPDATE;

-- name: AddSentOut :one
-- One that should be back already is not announced: who writes it down knows.
INSERT INTO sent_out (asset_id, shop, contact, work, note, sent_on, promised_on, job_id, created_by, reminded_at)
VALUES (@asset_id, @shop, @contact, @work, @note, @sent_on, sqlc.narg(promised_on), sqlc.narg(job_id), @created_by,
        CASE WHEN sqlc.narg(promised_on)::date < (now() AT TIME ZONE 'UTC')::date THEN now() END)
RETURNING id;

-- name: SetSentOut :exec
-- Promised for another day: its people are told again when that has passed.
UPDATE sent_out SET shop = @shop, contact = @contact, work = @work, note = @note, sent_on = @sent_on, promised_on = sqlc.narg(promised_on), job_id = sqlc.narg(job_id), updated_at = now(),
    reminded_at = CASE WHEN promised_on IS NOT DISTINCT FROM sqlc.narg(promised_on)::date THEN reminded_at
                       WHEN sqlc.narg(promised_on)::date < (now() AT TIME ZONE 'UTC')::date THEN now() END
WHERE id = @id;

-- name: SetSentOutCost :exec
UPDATE sent_out SET cost_id = sqlc.narg(cost_id), updated_at = now() WHERE id = @id;

-- name: SetSentOutAmount :exec
-- The cost itself can also be changed among the vehicle's costs.
UPDATE item_costs SET amount = @amount, currency = @currency, vendor = @vendor, description = @description, job_id = sqlc.narg(job_id), updated_at = now() WHERE id = @id;

-- name: DeleteSentOut :execrows
DELETE FROM sent_out WHERE id = @id AND asset_id = @asset_id;

-- name: AddSentOutPart :exec
INSERT INTO sent_out_parts (sent_out_id, asset_id, removed_part_id, name, quantity)
VALUES (@sent_out_id, @asset_id, sqlc.narg(bag_id), @name, @quantity);

-- name: SetSentOutPart :execrows
UPDATE sent_out_parts SET name = @name, quantity = @quantity WHERE id = @id AND sent_out_id = @sent_out_id;

-- name: KeepSentOutParts :exec
-- The lines taken off the list.
DELETE FROM sent_out_parts WHERE sent_out_id = @sent_out_id AND NOT id = ANY(@ids::bigint[]);

-- name: SetSentOutPartState :execrows
UPDATE sent_out_parts SET state = @state, state_on = sqlc.narg(state_on), state_why = @state_why WHERE id = @id AND sent_out_id = @sent_out_id;

-- name: CountSentOutOverdue :one
-- Vehicles of a workshop with something that should have been back, for the line
-- above the list.
SELECT count(*)::int FROM assets a WHERE a.workshop_id = @workshop_id AND a.kind = @kind AND a.field = 'vehicle'
  AND EXISTS (SELECT 1 FROM sent_out s JOIN sent_out_parts t ON t.sent_out_id = s.id AND t.state = 'out'
              WHERE s.asset_id = a.id AND s.promised_on < (now() AT TIME ZONE 'UTC')::date);

-- name: TakeOverdueSentOut :many
-- Those promised for a day that has passed, whose people were not told: marked
-- as told. left_out: how many parts are still there.
UPDATE sent_out s SET reminded_at = now()
FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE a.id = s.asset_id AND s.id IN (
    SELECT q.id FROM sent_out q JOIN assets qa ON qa.id = q.asset_id
    WHERE q.reminded_at IS NULL AND q.promised_on < (now() AT TIME ZONE 'UTC')::date AND qa.workshop_id IS NOT NULL
    ORDER BY q.id LIMIT 100 FOR UPDATE OF q SKIP LOCKED)
RETURNING s.id, s.created_by, s.shop, s.promised_on, (SELECT count(*) FROM sent_out_parts t WHERE t.sent_out_id = s.id AND t.state = 'out')::int AS left_out,
          a.id AS asset_id, a.name AS asset_name, a.kind AS asset_kind, w.id AS workshop_id, w.slug AS workshop_slug, w.name AS workshop_name;
