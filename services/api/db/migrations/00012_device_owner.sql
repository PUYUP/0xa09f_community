-- +goose Up
-- Who a device under repair belongs to, so the workshop can return it: name,
-- address and how to reach them. Personal data of people who may not be on
-- a09f at all: the API shows it only to the workshop's own people, never in
-- lists, the sitemap or to visitors. Devices only.
ALTER TABLE assets
    ADD COLUMN owner_name    TEXT NOT NULL DEFAULT '' CHECK (char_length(owner_name) <= 120),
    ADD COLUMN owner_address TEXT NOT NULL DEFAULT '' CHECK (char_length(owner_address) <= 500),
    ADD COLUMN owner_contact TEXT NOT NULL DEFAULT '' CHECK (char_length(owner_contact) <= 200),
    ADD CONSTRAINT owner_only_for_devices CHECK (
        kind = 'device' OR (owner_name = '' AND owner_address = '' AND owner_contact = '')
    );

-- +goose Down
ALTER TABLE assets
    DROP CONSTRAINT owner_only_for_devices,
    DROP COLUMN owner_name,
    DROP COLUMN owner_address,
    DROP COLUMN owner_contact;
