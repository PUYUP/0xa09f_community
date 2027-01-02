-- +goose Up
-- The numbers that say which vehicle this one is, and so whose it is: its
-- plate, its VIN or frame number, the number on its engine. For the
-- workshop's people only. They are kept apart from the item on purpose:
-- search, lists, the Feed and the public page read assets and cannot show by
-- accident what is not in it.
CREATE TABLE vehicle_identities (
    asset_id   BIGINT PRIMARY KEY,
    field      TEXT NOT NULL CONSTRAINT identity_of_a_vehicle CHECK (field = 'vehicle'),
    plate      TEXT NOT NULL DEFAULT '' CHECK (char_length(plate) <= 30),
    vin        TEXT NOT NULL DEFAULT '' CHECK (char_length(vin) <= 80), -- or the chassis or frame number
    engine_no  TEXT NOT NULL DEFAULT '' CHECK (char_length(engine_no) <= 80),
    gearbox_no TEXT NOT NULL DEFAULT '' CHECK (char_length(gearbox_no) <= 80),
    body_no    TEXT NOT NULL DEFAULT '' CHECK (char_length(body_no) <= 80),
    other      TEXT NOT NULL DEFAULT '' CHECK (char_length(other) <= 500), -- key numbers, the radio's code
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT identity_says_something CHECK (plate || vin || engine_no || gearbox_no || body_no || other <> ''),
    FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON vehicle_identities
    FOR EACH ROW EXECUTE FUNCTION field_from_item();

-- A vehicle's "serial number" was public with the item: it is one of these.
INSERT INTO vehicle_identities (asset_id, field, vin)
SELECT id, field, serial FROM assets WHERE field = 'vehicle' AND kind IN ('device', 'project') AND btrim(serial) <> '';
UPDATE assets SET serial = '' WHERE field = 'vehicle' AND kind IN ('device', 'project') AND serial <> '';
ALTER TABLE assets ADD CONSTRAINT vehicle_serial_is_private
    CHECK (serial = '' OR field <> 'vehicle' OR kind NOT IN ('device', 'project'));

-- Handed over with it, unless the one who gives it says otherwise.
ALTER TABLE item_handovers ADD COLUMN with_identity BOOLEAN NOT NULL DEFAULT TRUE;

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION '00072 cannot be rolled back: restore a backup'; END $$;
-- +goose StatementEnd
