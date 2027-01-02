-- +goose Up

-- A vehicle's model is its brand, model and generation: an E30 and an E36 are
-- both called 325i, and what fails on one says little about the other. Each
-- generation has a page of its own (/models/vehicles/bmw/325i/e30); the
-- model's page lists them. Electronics, tools and parts have no generation
-- (vehicle_details), so there the key is '' and nothing changes.

-- What has a model page: repairs, tools, and a project built on a vehicle (any
-- other project is someone's own, not a model).
CREATE FUNCTION has_model(kind TEXT, field TEXT) RETURNS BOOLEAN LANGUAGE sql IMMUTABLE AS $$
    SELECT kind IN ('device', 'tool') OR (kind = 'project' AND field = 'vehicle')
$$;

DROP INDEX assets_model_idx;
DROP INDEX assets_generation_idx;
CREATE INDEX assets_model_idx ON assets (brand_key, model_key, generation_key, field)
    WHERE has_model(kind, field) AND brand_key <> '' AND model_key <> '';

-- Following one generation, or ('') the model whatever its generation.
ALTER TABLE follows
    ADD COLUMN generation_key TEXT NOT NULL DEFAULT '',
    ADD CONSTRAINT generation_of_a_vehicle CHECK (generation_key = '' OR (model_key IS NOT NULL AND field = 'vehicle'));
DROP INDEX follows_model_uniq;
CREATE UNIQUE INDEX follows_model_uniq ON follows (brand_key, model_key, generation_key, field, user_id) WHERE model_key IS NOT NULL;

-- +goose Down
DELETE FROM follows WHERE generation_key <> '';
DROP INDEX follows_model_uniq;
CREATE UNIQUE INDEX follows_model_uniq ON follows (brand_key, model_key, field, user_id) WHERE model_key IS NOT NULL;
ALTER TABLE follows DROP COLUMN generation_key;
DROP INDEX assets_model_idx;
CREATE INDEX assets_model_idx ON assets (brand_key, model_key, field)
    WHERE kind IN ('device', 'tool') AND brand_key <> '' AND model_key <> '';
CREATE INDEX assets_generation_idx ON assets (brand_key, model_key, generation_key)
    WHERE field = 'vehicle' AND kind = 'device' AND brand_key <> '' AND model_key <> '';
DROP FUNCTION has_model(TEXT, TEXT);
