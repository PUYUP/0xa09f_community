-- +goose Up
-- What a vehicle is. These columns are for repairs and projects marked
-- 'vehicle' and for nothing else: vehicle_details sees to it that every one of
-- those has them, and that no electronics item, tool or part does.
ALTER TABLE assets
    ADD COLUMN vehicle_type  TEXT CHECK (vehicle_type IN ('car', 'motorcycle', 'other')),
    -- What its odometer counts.
    ADD COLUMN distance_unit TEXT CHECK (distance_unit IN ('km', 'mi')),
    -- Two generations with one model name are two different vehicles: "E30",
    -- "Mk1", "Series II".
    ADD COLUMN generation    TEXT NOT NULL DEFAULT '' CHECK (char_length(generation) <= 60),
    ADD COLUMN generation_key TEXT GENERATED ALWAYS AS (lower(regexp_replace(generation, '[^[:alnum:]]+', '', 'g'))) STORED,
    -- "M20B25", "A15"; the engine's own number is private (vehicle_identities).
    ADD COLUMN engine_code   TEXT NOT NULL DEFAULT '' CHECK (char_length(engine_code) <= 40);
UPDATE assets SET vehicle_type = 'other', distance_unit = 'km' WHERE field = 'vehicle' AND kind IN ('device', 'project');
ALTER TABLE assets ADD CONSTRAINT vehicle_details CHECK (
    CASE WHEN field = 'vehicle' AND kind IN ('device', 'project')
         THEN vehicle_type IS NOT NULL AND distance_unit IS NOT NULL
         ELSE vehicle_type IS NULL AND distance_unit IS NULL AND generation = '' AND engine_code = '' END);

-- What the odometer showed when the work was done, in what it counted then
-- (an instrument is sometimes swapped for one in miles).
ALTER TABLE asset_log_entries
    ADD COLUMN odometer      INTEGER,
    ADD COLUMN odometer_unit TEXT,
    ADD CONSTRAINT odometer_of_a_vehicle CHECK (
        (odometer IS NULL AND odometer_unit IS NULL)
        OR (odometer IS NOT NULL AND odometer BETWEEN 0 AND 9999999
            AND odometer_unit IS NOT NULL AND odometer_unit IN ('km', 'mi') AND field = 'vehicle'));
-- The latest one is shown on the vehicle.
CREATE INDEX asset_log_entries_odometer_idx ON asset_log_entries (asset_id, worked_at DESC, id DESC) WHERE odometer IS NOT NULL;
ALTER TABLE log_drafts
    ADD COLUMN odometer      INTEGER,
    ADD COLUMN odometer_unit TEXT,
    ADD CONSTRAINT odometer_of_a_vehicle CHECK (
        (odometer IS NULL AND odometer_unit IS NULL)
        OR (odometer IS NOT NULL AND odometer BETWEEN 0 AND 9999999
            AND odometer_unit IS NOT NULL AND odometer_unit IN ('km', 'mi') AND field IS NOT NULL AND field = 'vehicle'));

CREATE INDEX assets_generation_idx ON assets (brand_key, model_key, generation_key)
    WHERE field = 'vehicle' AND kind = 'device' AND brand_key <> '' AND model_key <> '';

-- Generation and engine code are searched with the item.
DROP INDEX assets_search_idx;
CREATE INDEX assets_search_idx ON assets USING GIN (asset_search_doc(name, brand, model || ' ' || generation || ' ' || engine_code, serial,
    notes || E'\n' || symptom || E'\n' || cause || E'\n' || fix)) WHERE kind <> 'part';

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION '00071 cannot be rolled back: restore a backup'; END $$;
-- +goose StatementEnd
