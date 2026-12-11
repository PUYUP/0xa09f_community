-- +goose Up
-- Parts used in a logbook entry: its stock movements point back to it, so the
-- entry lists them. Using parts from the logbook works even when the stock
-- says there are none (someone forgot to add them): the part's stock may then
-- go below zero, which the part's page shows as a count to fix. Taking parts
-- from the part's own page still stops at zero.
ALTER TABLE stock_movements
    ADD COLUMN log_entry_id BIGINT REFERENCES asset_log_entries (id) ON DELETE SET NULL;
CREATE INDEX stock_movements_log_entry_idx ON stock_movements (log_entry_id) WHERE log_entry_id IS NOT NULL;

ALTER TABLE assets DROP CONSTRAINT assets_quantity_check;
ALTER TABLE assets ADD CONSTRAINT quantity_in_range CHECK (quantity BETWEEN -1000000 AND 1000000);

-- An entry may be only its parts: the API checks that an entry says something.
ALTER TABLE asset_log_entries DROP CONSTRAINT log_entry_says_something;

-- +goose Down
UPDATE asset_log_entries SET body = 'Used parts.' WHERE body = '' AND status IS NULL;
ALTER TABLE asset_log_entries ADD CONSTRAINT log_entry_says_something CHECK (body <> '' OR status IS NOT NULL);
UPDATE assets SET quantity = 0 WHERE quantity < 0;
ALTER TABLE assets DROP CONSTRAINT quantity_in_range;
ALTER TABLE assets ADD CONSTRAINT assets_quantity_check CHECK (quantity >= 0);
DROP INDEX stock_movements_log_entry_idx;
ALTER TABLE stock_movements DROP COLUMN log_entry_id;
