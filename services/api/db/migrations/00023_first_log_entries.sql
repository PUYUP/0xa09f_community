-- +goose Up
-- Repairs and projects now start their logbook when they are added (the
-- starting status, when and by whom). Those added before get that first
-- entry too, dated when they were added. Only items with no status entry at
-- all: their status has not changed since (the edit form logs changes), so
-- the entry records the status they were added with.
INSERT INTO asset_log_entries (asset_id, body, status, created_by, created_at, updated_at)
SELECT a.id, '', a.status, a.created_by, a.created_at, a.created_at
FROM assets a
WHERE a.kind IN ('device', 'project') AND a.status IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM asset_log_entries e WHERE e.asset_id = a.id AND e.status IS NOT NULL);

-- +goose Down
-- The entries cannot be told apart from ones written by hand; nothing to undo.
SELECT 1;
