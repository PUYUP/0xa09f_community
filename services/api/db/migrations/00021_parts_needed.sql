-- +goose Up
-- Repairs wait for parts too: "Awaiting parts" between Diagnosing and In repair
-- (the same value as a project's).
ALTER TABLE assets DROP CONSTRAINT status_by_kind;
ALTER TABLE assets ADD CONSTRAINT status_by_kind CHECK (
    (kind = 'device' AND status IN ('received', 'diagnosing', 'waiting_parts', 'in_repair', 'testing', 'done'))
 OR (kind = 'project' AND status IN ('idea', 'waiting_parts', 'breadboard', 'building', 'testing', 'working'))
 OR (kind IN ('tool', 'part') AND status IS NULL)
);

-- Where a needed part goes ("C12, C13", "R14"): a repair's reference
-- designators, a project's note.
ALTER TABLE asset_bom ADD COLUMN note TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 200);

-- Parts found needed in a logbook entry ("C12 bulging: 2x 47uF"): the entry
-- keeps them, and they add to the item's parts needed (its bill of materials).
CREATE TABLE asset_log_needed (
    id         BIGSERIAL PRIMARY KEY,
    entry_id   BIGINT NOT NULL REFERENCES asset_log_entries (id) ON DELETE CASCADE,
    asset_id   BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE, -- the repair or project
    part_id    BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    quantity   INT NOT NULL CHECK (quantity BETWEEN 1 AND 100000),
    note       TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 200),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (entry_id, part_id)
);
CREATE INDEX asset_log_needed_part_idx ON asset_log_needed (part_id);

-- +goose Down
DROP TABLE asset_log_needed;
ALTER TABLE asset_bom DROP COLUMN note;
UPDATE assets SET status = 'diagnosing' WHERE kind = 'device' AND status = 'waiting_parts';
UPDATE asset_log_entries e SET status = 'diagnosing' FROM assets a
WHERE a.id = e.asset_id AND a.kind = 'device' AND e.status = 'waiting_parts';
ALTER TABLE assets DROP CONSTRAINT status_by_kind;
ALTER TABLE assets ADD CONSTRAINT status_by_kind CHECK (
    (kind = 'device' AND status IN ('received', 'diagnosing', 'in_repair', 'testing', 'done'))
 OR (kind = 'project' AND status IN ('idea', 'waiting_parts', 'breadboard', 'building', 'testing', 'working'))
 OR (kind IN ('tool', 'part') AND status IS NULL)
);
