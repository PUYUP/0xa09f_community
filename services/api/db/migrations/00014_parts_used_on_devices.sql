-- +goose Up
-- Parts used for a device: a stock movement (taking parts out) can name the
-- device they went into, so the device shows its parts and the part's
-- history shows where they went. The device going away keeps the history.
ALTER TABLE stock_movements
    ADD COLUMN device_id BIGINT REFERENCES assets (id) ON DELETE SET NULL,
    ADD CONSTRAINT device_only_when_used CHECK (device_id IS NULL OR delta < 0);
CREATE INDEX stock_movements_device_idx ON stock_movements (device_id, created_at DESC) WHERE device_id IS NOT NULL;

-- +goose Down
DROP INDEX stock_movements_device_idx;
ALTER TABLE stock_movements DROP CONSTRAINT device_only_when_used, DROP COLUMN device_id;
