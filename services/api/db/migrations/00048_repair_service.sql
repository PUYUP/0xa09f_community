-- +goose Up
-- The service a repair was done under ("Multimeter calibration"): one of its
-- workshop's services, chosen on the repair. A service's page counts its
-- repairs and lists them. Removing the service keeps the repair.
ALTER TABLE assets
    ADD COLUMN service_id BIGINT REFERENCES workshop_services (id) ON DELETE SET NULL,
    ADD CONSTRAINT service_only_for_devices CHECK (service_id IS NULL OR kind = 'device');
CREATE INDEX assets_service_idx ON assets (service_id) WHERE service_id IS NOT NULL;

-- +goose Down
ALTER TABLE assets DROP CONSTRAINT service_only_for_devices, DROP COLUMN service_id;
