-- +goose Up
-- Projects: things being built (an Arduino weather station, a valve preamp
-- kit), next to devices being repaired. A project has a build status, a
-- logbook, parts and tools used, photos and documents like a device, and a
-- bill of materials: the parts it needs, against what was used and what is
-- in stock (the shopping list).
ALTER TABLE assets DROP CONSTRAINT assets_kind_check;
ALTER TABLE assets ADD CONSTRAINT assets_kind_check CHECK (kind IN ('device', 'tool', 'part', 'project'));

ALTER TABLE assets DROP CONSTRAINT assets_status_check;
ALTER TABLE assets DROP CONSTRAINT status_only_for_devices;
ALTER TABLE assets ADD CONSTRAINT status_by_kind CHECK (
    (kind = 'device' AND status IN ('received', 'diagnosing', 'in_repair', 'testing', 'done'))
 OR (kind = 'project' AND status IN ('idea', 'waiting_parts', 'breadboard', 'building', 'testing', 'working'))
 OR (kind IN ('tool', 'part') AND status IS NULL)
);

ALTER TABLE asset_log_entries DROP CONSTRAINT asset_log_entries_status_check;
ALTER TABLE asset_log_entries ADD CONSTRAINT asset_log_entries_status_check CHECK (status IN (
    'received', 'diagnosing', 'in_repair', 'testing', 'done',
    'idea', 'waiting_parts', 'breadboard', 'building', 'working'));

CREATE TABLE asset_bom (
    id         BIGSERIAL PRIMARY KEY,
    asset_id   BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE, -- the project
    part_id    BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    quantity   INT NOT NULL CHECK (quantity BETWEEN 1 AND 100000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (asset_id, part_id)
);
CREATE INDEX asset_bom_part_idx ON asset_bom (part_id);

-- +goose Down
DROP TABLE asset_bom;
DELETE FROM assets WHERE kind = 'project';
DELETE FROM asset_log_entries WHERE status IN ('idea', 'waiting_parts', 'breadboard', 'building', 'working');
ALTER TABLE asset_log_entries DROP CONSTRAINT asset_log_entries_status_check;
ALTER TABLE asset_log_entries ADD CONSTRAINT asset_log_entries_status_check CHECK (status IN ('received', 'diagnosing', 'in_repair', 'testing', 'done'));
ALTER TABLE assets DROP CONSTRAINT status_by_kind;
ALTER TABLE assets ADD CONSTRAINT status_only_for_devices CHECK ((kind = 'device') = (status IS NOT NULL));
ALTER TABLE assets ADD CONSTRAINT assets_status_check CHECK (status IN ('received', 'diagnosing', 'in_repair', 'testing', 'done'));
ALTER TABLE assets DROP CONSTRAINT assets_kind_check;
ALTER TABLE assets ADD CONSTRAINT assets_kind_check CHECK (kind IN ('device', 'tool', 'part'));
