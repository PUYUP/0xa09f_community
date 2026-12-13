-- +goose Up
-- Device models across workshops: "Philips CD-610", "philips cd 610" and
-- "PHILIPS CD610" are one model (/models/philips/cd610). The keys are the
-- brand and model in lower case, letters and digits only.
ALTER TABLE assets
    ADD COLUMN brand_key TEXT GENERATED ALWAYS AS (lower(regexp_replace(brand, '[^[:alnum:]]+', '', 'g'))) STORED,
    ADD COLUMN model_key TEXT GENERATED ALWAYS AS (lower(regexp_replace(model, '[^[:alnum:]]+', '', 'g'))) STORED;
CREATE INDEX assets_model_idx ON assets (brand_key, model_key)
    WHERE kind IN ('device', 'tool') AND brand_key <> '' AND model_key <> '';

-- +goose Down
DROP INDEX assets_model_idx;
ALTER TABLE assets DROP COLUMN model_key, DROP COLUMN brand_key;
