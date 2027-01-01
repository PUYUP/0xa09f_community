-- +goose Up

-- Following: an item, a workshop, a model (brand and model, of one field) or
-- a person. What happens there reaches its followers as one line per follow
-- under the bell, and at most one email a day (internal/news).

CREATE TABLE follows (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    -- exactly one of these four
    asset_id    BIGINT,
    workshop_id BIGINT REFERENCES workshops (id) ON DELETE CASCADE,
    person_id   BIGINT REFERENCES profiles (user_id) ON DELETE CASCADE,
    brand_key   TEXT,
    model_key   TEXT,
    -- of an item (kept as the item's) or a model: a radio and a car of the same name are two
    field       TEXT CHECK (field IN ('electronics', 'vehicle', 'both')),
    -- off: it is only on one's Following feed, nothing under the bell
    notify      BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (num_nonnulls(asset_id, workshop_id, person_id, model_key) = 1),
    CHECK ((brand_key IS NULL) = (model_key IS NULL)),
    CHECK ((field IS NOT NULL) = (asset_id IS NOT NULL OR model_key IS NOT NULL)),
    CHECK (model_key IS NULL OR field <> 'both'),
    CHECK (person_id <> user_id),
    FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON follows FOR EACH ROW EXECUTE FUNCTION field_from_item();

-- Each thing once per person; and who follows it.
CREATE UNIQUE INDEX follows_item_uniq ON follows (asset_id, user_id) WHERE asset_id IS NOT NULL;
CREATE UNIQUE INDEX follows_workshop_uniq ON follows (workshop_id, user_id) WHERE workshop_id IS NOT NULL;
CREATE UNIQUE INDEX follows_person_uniq ON follows (person_id, user_id) WHERE person_id IS NOT NULL;
CREATE UNIQUE INDEX follows_model_uniq ON follows (brand_key, model_key, field, user_id) WHERE model_key IS NOT NULL;
CREATE INDEX follows_user_idx ON follows (user_id, id DESC);

-- What happened and its followers were not told of yet. What is there already
-- is old news.
ALTER TABLE activities ADD COLUMN told BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE activities ALTER COLUMN told SET DEFAULT false;
CREATE INDEX activities_untold_idx ON activities (id) WHERE NOT told;

-- Whether someone may look at a content (0: a visitor).
CREATE FUNCTION can_see(viewer BIGINT, content BIGINT) RETURNS BOOLEAN LANGUAGE sql STABLE AS $$
    SELECT EXISTS (SELECT 1 FROM visible_contents(viewer) v WHERE v.id = content)
$$;

-- +goose Down
DROP FUNCTION can_see(BIGINT, BIGINT);
ALTER TABLE activities DROP COLUMN told;
DROP TABLE follows;
