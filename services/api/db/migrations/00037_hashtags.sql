-- +goose Up
-- Hashtags: #smps, #tubes... in what people write (an item's notes, logbook
-- entries, comments; posts later) or put on an item by hand. One list of
-- tags; one table of what carries them, a column per kind of thing (each a
-- real foreign key: a tagging goes with what it tags), so a new kind is one
-- more column. workshop_id is where it lives, for who may see it.
CREATE TABLE tags (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT NOT NULL UNIQUE CHECK (name ~ '^[[:alnum:]][[:alnum:]_-]{1,39}$' AND name = lower(name)),
    label      TEXT NOT NULL CHECK (char_length(label) <= 40), -- as first written ("SMPS")
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE taggings (
    id          BIGSERIAL PRIMARY KEY,
    tag_id      BIGINT NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    asset_id    BIGINT REFERENCES assets (id) ON DELETE CASCADE,
    entry_id    BIGINT REFERENCES asset_log_entries (id) ON DELETE CASCADE,
    comment_id  BIGINT REFERENCES comments (id) ON DELETE CASCADE,
    workshop_id BIGINT REFERENCES workshops (id) ON DELETE SET NULL,
    source      TEXT NOT NULL CHECK (source IN ('text', 'manual')), -- #tag in the text, or chosen on the item
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT tags_one_thing CHECK (num_nonnulls(asset_id, entry_id, comment_id) = 1)
);
CREATE UNIQUE INDEX taggings_asset_uniq ON taggings (tag_id, asset_id, source) WHERE asset_id IS NOT NULL;
CREATE UNIQUE INDEX taggings_entry_uniq ON taggings (tag_id, entry_id) WHERE entry_id IS NOT NULL;
CREATE UNIQUE INDEX taggings_comment_uniq ON taggings (tag_id, comment_id) WHERE comment_id IS NOT NULL;
CREATE INDEX taggings_tag_idx ON taggings (tag_id, created_at DESC, id DESC);
CREATE INDEX taggings_asset_idx ON taggings (asset_id) WHERE asset_id IS NOT NULL;
CREATE INDEX taggings_entry_idx ON taggings (entry_id) WHERE entry_id IS NOT NULL;
CREATE INDEX taggings_comment_idx ON taggings (comment_id) WHERE comment_id IS NOT NULL;

-- What was written before: its #tags (outside code blocks is not told apart
-- here; the API does it from now on). A tag has a letter in it (#2 is not one).
-- +goose StatementBegin
CREATE FUNCTION backfill_hashtags(t TEXT) RETURNS TABLE (name TEXT, label TEXT) LANGUAGE sql IMMUTABLE AS $$
    SELECT DISTINCT ON (lower(m[1])) lower(m[1]), m[1]
    FROM regexp_matches(coalesce(t, ''), '(?:^|[^[:alnum:]_&/#])#([[:alnum:]][[:alnum:]_-]{1,39})', 'g') AS m
    WHERE m[1] ~ '[[:alpha:]]'
$$;
-- +goose StatementEnd

INSERT INTO tags (name, label)
SELECT DISTINCT ON (h.name) h.name, h.label FROM (
    SELECT (backfill_hashtags(notes)).* FROM assets
    UNION ALL SELECT (backfill_hashtags(body)).* FROM asset_log_entries
    UNION ALL SELECT (backfill_hashtags(body)).* FROM comments WHERE deleted_at IS NULL
) h
ON CONFLICT (name) DO NOTHING;

INSERT INTO taggings (tag_id, asset_id, workshop_id, source, created_at)
SELECT t.id, a.id, a.workshop_id, 'text', a.created_at
FROM assets a, backfill_hashtags(a.notes) h JOIN tags t ON t.name = h.name
ON CONFLICT DO NOTHING;
INSERT INTO taggings (tag_id, entry_id, workshop_id, source, created_at)
SELECT t.id, e.id, a.workshop_id, 'text', e.created_at
FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id, backfill_hashtags(e.body) h JOIN tags t ON t.name = h.name
ON CONFLICT DO NOTHING;
INSERT INTO taggings (tag_id, comment_id, workshop_id, source, created_at)
SELECT t.id, c.id, a.workshop_id, 'text', c.created_at
FROM comments c JOIN assets a ON a.id = c.asset_id, backfill_hashtags(c.body) h JOIN tags t ON t.name = h.name
WHERE c.deleted_at IS NULL
ON CONFLICT DO NOTHING;

DROP FUNCTION backfill_hashtags(TEXT);

-- +goose Down
DROP TABLE taggings;
DROP TABLE tags;
