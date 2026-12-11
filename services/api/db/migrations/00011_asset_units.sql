-- +goose Up
-- The physical units of a tool: one inventory entry ("Fluke 87V multimeter")
-- can stand for two of them, each with its own serial number and condition
-- ("Working", "Broken"...). The tool's quantity is the number of its units.
-- (Devices are single things being repaired; parts are counted in stock.)
CREATE TABLE asset_units (
    id             BIGSERIAL PRIMARY KEY,
    asset_id       BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    label          TEXT NOT NULL DEFAULT '' CHECK (char_length(label) <= 60),
    serial         TEXT NOT NULL DEFAULT '' CHECK (char_length(serial) <= 80),
    condition      TEXT NOT NULL DEFAULT 'working'
                   CHECK (condition IN ('working', 'needs_calibration', 'partly_working', 'broken', 'in_repair', 'retired')),
    condition_note TEXT NOT NULL DEFAULT '' CHECK (char_length(condition_note) <= 500),
    position       INT NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX asset_units_asset_idx ON asset_units (asset_id, position, id);

-- Every existing tool becomes one working unit; its serial moves to the unit.
INSERT INTO asset_units (asset_id, serial, position, created_at, updated_at)
SELECT id, serial, 1, created_at, created_at FROM assets WHERE kind = 'tool';
UPDATE assets SET serial = '' WHERE kind = 'tool';

-- +goose Down
UPDATE assets a SET serial = u.serial
FROM (SELECT DISTINCT ON (asset_id) asset_id, serial FROM asset_units ORDER BY asset_id, position, id) u
WHERE a.id = u.asset_id AND a.kind = 'tool';
DROP TABLE asset_units;
