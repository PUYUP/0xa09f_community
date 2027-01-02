-- +goose Up
-- Calibrations of a tool's units: when, against what, what was found, and
-- when the next one is due.

ALTER TABLE asset_units
    ADD CONSTRAINT asset_units_id_asset_key UNIQUE (id, asset_id), -- what hangs on a unit is of the same tool
    -- Of the latest calibration below (a trigger keeps them), for lists.
    ADD COLUMN calibrated_on   DATE,
    ADD COLUMN calibration_due DATE;

CREATE TABLE unit_calibrations (
    id            BIGSERIAL PRIMARY KEY,
    asset_id      BIGINT NOT NULL,                                -- the tool
    field         TEXT NOT NULL,
    unit_id       BIGINT NOT NULL,
    calibrated_on DATE NOT NULL,
    due_on        DATE,                                           -- NULL: no next one planned
    done_by       TEXT NOT NULL DEFAULT '' CHECK (char_length(done_by) <= 120),     -- a laboratory, or oneself
    reference     TEXT NOT NULL DEFAULT '' CHECK (char_length(reference) <= 200),   -- what it was held against
    certificate   TEXT NOT NULL DEFAULT '' CHECK (char_length(certificate) <= 80),  -- its number
    found         TEXT NOT NULL DEFAULT '' CHECK (found IN ('', 'within', 'outside')), -- its limits, before anything was changed
    adjusted      BOOLEAN NOT NULL DEFAULT false,
    note          TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 1000),
    sheet_id      BIGINT REFERENCES reading_sheets (id) ON DELETE SET NULL,         -- what was measured
    log_entry_id  BIGINT REFERENCES asset_log_entries (id) ON DELETE SET NULL,      -- in the tool's logbook
    reminded_at   TIMESTAMPTZ,                                    -- its people were told the next one is due
    created_by    BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT next_calibration_is_later CHECK (due_on > calibrated_on),
    CONSTRAINT unit_calibrations_unit_fkey FOREIGN KEY (unit_id, asset_id) REFERENCES asset_units (id, asset_id) ON DELETE CASCADE,
    CONSTRAINT unit_calibrations_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE INDEX unit_calibrations_unit_idx ON unit_calibrations (unit_id, calibrated_on DESC, id DESC);
CREATE INDEX unit_calibrations_asset_idx ON unit_calibrations (asset_id, field);
CREATE INDEX unit_calibrations_due_idx ON unit_calibrations (due_on) WHERE reminded_at IS NULL AND due_on IS NOT NULL;
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON unit_calibrations FOR EACH ROW EXECUTE FUNCTION field_from_item();

-- +goose StatementBegin
CREATE FUNCTION unit_calibrated() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    last RECORD;
BEGIN
    SELECT c.calibrated_on, c.due_on INTO last FROM unit_calibrations c
    WHERE c.unit_id = coalesce(NEW.unit_id, OLD.unit_id) ORDER BY c.calibrated_on DESC, c.id DESC LIMIT 1;
    UPDATE asset_units SET calibrated_on = last.calibrated_on, calibration_due = last.due_on WHERE id = coalesce(NEW.unit_id, OLD.unit_id);
    RETURN NULL;
END $$;
-- +goose StatementEnd
ALTER FUNCTION unit_calibrated() SET search_path FROM CURRENT;
CREATE TRIGGER unit_calibrated AFTER INSERT OR DELETE OR UPDATE OF calibrated_on, due_on ON unit_calibrations FOR EACH ROW EXECUTE FUNCTION unit_calibrated();

-- Past its date; a retired one needs none. Days are those of UTC, as everywhere.
CREATE FUNCTION calibration_overdue(due DATE, condition TEXT) RETURNS BOOLEAN LANGUAGE sql STABLE AS $$
    SELECT due IS NOT NULL AND condition <> 'retired' AND due < (now() AT TIME ZONE 'UTC')::date
$$;

-- +goose Down
DROP FUNCTION calibration_overdue(DATE, TEXT);
DROP TABLE unit_calibrations;
DROP FUNCTION unit_calibrated();
ALTER TABLE asset_units DROP CONSTRAINT asset_units_id_asset_key, DROP COLUMN calibration_due, DROP COLUMN calibrated_on;
