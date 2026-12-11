-- +goose Up
-- A workshop's inventory: one table for every kind of thing, told apart by
-- `kind` (one item_id for photos, log books, provenance and the feed to point
-- at). Fields only one kind uses are nullable and guarded by CHECKs; when a
-- kind outgrows a few of them, move them to a 1:1 detail table.
--   device: something being repaired or restored (has a repair status)
--   tool:   instruments and tools of the workshop
--   part:   components in stock (has a quantity; only members see parts)
--
-- Community content rule: deleting a workshop never deletes its assets
-- (ON DELETE SET NULL, see rules_test.go); they stay with whoever made them.
CREATE TABLE assets (
    id          BIGSERIAL PRIMARY KEY,
    workshop_id BIGINT REFERENCES workshops (id) ON DELETE SET NULL,
    kind        TEXT NOT NULL CHECK (kind IN ('device', 'tool', 'part')),
    name        TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    brand       TEXT NOT NULL DEFAULT '' CHECK (char_length(brand) <= 80),
    model       TEXT NOT NULL DEFAULT '' CHECK (char_length(model) <= 80),
    year        INT CHECK (year BETWEEN 1800 AND 2100),
    serial      TEXT NOT NULL DEFAULT '' CHECK (char_length(serial) <= 80),
    notes       TEXT NOT NULL DEFAULT '' CHECK (char_length(notes) <= 5000),
    status      TEXT CHECK (status IN ('received', 'diagnosing', 'in_repair', 'testing', 'done')),
    quantity    INT CHECK (quantity >= 0),
    created_by  BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Kind-specific fields belong to their kind only.
    CONSTRAINT status_only_for_devices CHECK ((kind = 'device') = (status IS NOT NULL)),
    CONSTRAINT quantity_only_for_parts CHECK ((kind = 'part') = (quantity IS NOT NULL))
);
-- The list query: one workshop, one kind, most recently changed first.
CREATE INDEX assets_workshop_kind_idx ON assets (workshop_id, kind, updated_at DESC, id DESC);

-- Photos of an asset, in display order (the first is the cover). Each has a
-- large image and a thumbnail, both re-encoded JPEGs without metadata, and an
-- optional caption ("Rear panel: 2x BNC in, GPIB, fused power inlet"), also
-- used as the image's alt text.
CREATE TABLE asset_photos (
    id         BIGSERIAL PRIMARY KEY,
    asset_id   BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    key        TEXT NOT NULL,
    thumb_key  TEXT NOT NULL,
    width      INT NOT NULL,
    height     INT NOT NULL,
    caption    TEXT NOT NULL DEFAULT '' CHECK (char_length(caption) <= 500),
    position   INT NOT NULL,
    created_by BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX asset_photos_asset_idx ON asset_photos (asset_id, position, id);

-- Every change to a part's stock (+12 received, -2 used), so the quantity has
-- a history; assets.quantity is the running total, updated in the same
-- transaction.
CREATE TABLE stock_movements (
    id         BIGSERIAL PRIMARY KEY,
    asset_id   BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    delta      INT NOT NULL CHECK (delta <> 0),
    reason     TEXT NOT NULL DEFAULT '' CHECK (char_length(reason) <= 200),
    created_by BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX stock_movements_asset_idx ON stock_movements (asset_id, created_at DESC);

-- +goose Down
DROP TABLE stock_movements;
DROP TABLE asset_photos;
DROP TABLE assets;
