-- +goose Up
-- One row for every piece of content people make: an item (repair, project,
-- tool, part), a logbook entry, a comment; posts later. What works on any
-- content (tags now; likes, reports, bookmarks later) points here once, with
-- a real foreign key, instead of a column per kind.
--
-- Each content table carries content_id (its row here). Triggers keep the two
-- together, so the code (and psql, the admin, the seed scripts) never has to:
--   insert a thing  → its contents row is made first;
--   delete a thing  → its contents row goes (and with it its tags...);
--   delete contents → the thing goes too (ON DELETE CASCADE both ways).
-- workshop_id (where it lives, for who may see it) and live (false: a removed
-- or hidden comment, or a part, which is never listed on its own) are kept up
-- to date from the things themselves.
CREATE TABLE contents (
    id          BIGSERIAL PRIMARY KEY,
    kind        TEXT NOT NULL CHECK (kind IN ('item', 'entry', 'comment')),
    workshop_id BIGINT REFERENCES workshops (id) ON DELETE SET NULL,
    author_id   BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    live        BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX contents_workshop_idx ON contents (workshop_id);
CREATE INDEX contents_author_idx ON contents (author_id, created_at DESC) WHERE author_id IS NOT NULL;

-- What is there already: a contents row each (ids taken first, rows after).
ALTER TABLE assets ADD COLUMN content_id BIGINT;
ALTER TABLE asset_log_entries ADD COLUMN content_id BIGINT;
ALTER TABLE comments ADD COLUMN content_id BIGINT;
UPDATE assets SET content_id = nextval('contents_id_seq');
UPDATE asset_log_entries SET content_id = nextval('contents_id_seq');
UPDATE comments SET content_id = nextval('contents_id_seq');
INSERT INTO contents (id, kind, workshop_id, author_id, live, created_at)
SELECT content_id, 'item', workshop_id, created_by, kind <> 'part', created_at FROM assets;
INSERT INTO contents (id, kind, workshop_id, author_id, live, created_at)
SELECT e.content_id, 'entry', a.workshop_id, e.created_by, a.kind <> 'part', e.created_at
FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id;
INSERT INTO contents (id, kind, workshop_id, author_id, live, created_at)
SELECT c.content_id, 'comment', a.workshop_id, c.author_id, c.deleted_at IS NULL AND c.hidden_at IS NULL, c.created_at
FROM comments c JOIN assets a ON a.id = c.asset_id;

ALTER TABLE assets ALTER COLUMN content_id SET NOT NULL,
    ADD CONSTRAINT assets_content_uniq UNIQUE (content_id),
    ADD CONSTRAINT assets_content_fkey FOREIGN KEY (content_id) REFERENCES contents (id) ON DELETE CASCADE;
ALTER TABLE asset_log_entries ALTER COLUMN content_id SET NOT NULL,
    ADD CONSTRAINT asset_log_entries_content_uniq UNIQUE (content_id),
    ADD CONSTRAINT asset_log_entries_content_fkey FOREIGN KEY (content_id) REFERENCES contents (id) ON DELETE CASCADE;
ALTER TABLE comments ALTER COLUMN content_id SET NOT NULL,
    ADD CONSTRAINT comments_content_uniq UNIQUE (content_id),
    ADD CONSTRAINT comments_content_fkey FOREIGN KEY (content_id) REFERENCES contents (id) ON DELETE CASCADE;

-- Inserting a thing makes its contents row (unless it names one).
-- +goose StatementBegin
CREATE FUNCTION content_on_insert() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    ws BIGINT;
    part BOOLEAN;
BEGIN
    IF NEW.content_id IS NOT NULL THEN
        RETURN NEW;
    END IF;
    IF TG_TABLE_NAME = 'assets' THEN
        INSERT INTO contents (kind, workshop_id, author_id, live, created_at)
        VALUES ('item', NEW.workshop_id, NEW.created_by, NEW.kind <> 'part', NEW.created_at)
        RETURNING id INTO NEW.content_id;
    ELSE
        SELECT a.workshop_id, a.kind = 'part' INTO ws, part FROM assets a WHERE a.id = NEW.asset_id;
        IF TG_TABLE_NAME = 'asset_log_entries' THEN
            INSERT INTO contents (kind, workshop_id, author_id, live, created_at)
            VALUES ('entry', ws, NEW.created_by, NOT coalesce(part, false), NEW.created_at)
            RETURNING id INTO NEW.content_id;
        ELSE
            INSERT INTO contents (kind, workshop_id, author_id, live, created_at)
            VALUES ('comment', ws, NEW.author_id, NEW.deleted_at IS NULL AND NEW.hidden_at IS NULL, NEW.created_at)
            RETURNING id INTO NEW.content_id;
        END IF;
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- Deleting a thing (also by cascade, e.g. an item's entries) deletes its row.
-- +goose StatementBegin
CREATE FUNCTION content_on_delete() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM contents WHERE id = OLD.content_id;
    RETURN NULL;
END $$;
-- +goose StatementEnd

-- An item moved, or its kind changed: it and everything on it follow.
-- +goose StatementBegin
CREATE FUNCTION content_on_asset_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE contents SET workshop_id = NEW.workshop_id, live = NEW.kind <> 'part' WHERE id = NEW.content_id;
    UPDATE contents c SET workshop_id = NEW.workshop_id, live = NEW.kind <> 'part'
    FROM asset_log_entries e WHERE e.asset_id = NEW.id AND c.id = e.content_id;
    UPDATE contents c SET workshop_id = NEW.workshop_id
    FROM comments m WHERE m.asset_id = NEW.id AND c.id = m.content_id;
    RETURN NULL;
END $$;
-- +goose StatementEnd

-- A comment removed or hidden (or brought back): live follows.
-- +goose StatementBegin
CREATE FUNCTION content_on_comment_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE contents SET live = NEW.deleted_at IS NULL AND NEW.hidden_at IS NULL WHERE id = NEW.content_id;
    RETURN NULL;
END $$;
-- +goose StatementEnd

ALTER FUNCTION content_on_insert() SET search_path FROM CURRENT;
ALTER FUNCTION content_on_delete() SET search_path FROM CURRENT;
ALTER FUNCTION content_on_asset_update() SET search_path FROM CURRENT;
ALTER FUNCTION content_on_comment_update() SET search_path FROM CURRENT;

CREATE TRIGGER content_on_insert BEFORE INSERT ON assets FOR EACH ROW EXECUTE FUNCTION content_on_insert();
CREATE TRIGGER content_on_insert BEFORE INSERT ON asset_log_entries FOR EACH ROW EXECUTE FUNCTION content_on_insert();
CREATE TRIGGER content_on_insert BEFORE INSERT ON comments FOR EACH ROW EXECUTE FUNCTION content_on_insert();
CREATE TRIGGER content_on_delete AFTER DELETE ON assets FOR EACH ROW EXECUTE FUNCTION content_on_delete();
CREATE TRIGGER content_on_delete AFTER DELETE ON asset_log_entries FOR EACH ROW EXECUTE FUNCTION content_on_delete();
CREATE TRIGGER content_on_delete AFTER DELETE ON comments FOR EACH ROW EXECUTE FUNCTION content_on_delete();
CREATE TRIGGER content_on_asset_update AFTER UPDATE OF workshop_id, kind ON assets
    FOR EACH ROW WHEN (OLD.workshop_id IS DISTINCT FROM NEW.workshop_id OR OLD.kind <> NEW.kind)
    EXECUTE FUNCTION content_on_asset_update();
CREATE TRIGGER content_on_comment_update AFTER UPDATE OF deleted_at, hidden_at ON comments
    FOR EACH ROW EXECUTE FUNCTION content_on_comment_update();

-- Tags go on contents: one column, whatever the kind.
ALTER TABLE taggings ADD COLUMN content_id BIGINT;
UPDATE taggings g SET content_id = coalesce(
    (SELECT a.content_id FROM assets a WHERE a.id = g.asset_id),
    (SELECT e.content_id FROM asset_log_entries e WHERE e.id = g.entry_id),
    (SELECT c.content_id FROM comments c WHERE c.id = g.comment_id));
DELETE FROM taggings WHERE content_id IS NULL;
ALTER TABLE taggings DROP CONSTRAINT tags_one_thing,
    DROP COLUMN asset_id, DROP COLUMN entry_id, DROP COLUMN comment_id, DROP COLUMN workshop_id,
    ALTER COLUMN content_id SET NOT NULL,
    ADD CONSTRAINT taggings_content_fkey FOREIGN KEY (content_id) REFERENCES contents (id) ON DELETE CASCADE;
CREATE UNIQUE INDEX taggings_uniq ON taggings (content_id, tag_id, source);
CREATE INDEX taggings_recent_idx ON taggings (created_at DESC);

-- +goose Down
DROP TABLE taggings;
DROP TRIGGER content_on_insert ON assets;
DROP TRIGGER content_on_insert ON asset_log_entries;
DROP TRIGGER content_on_insert ON comments;
DROP TRIGGER content_on_delete ON assets;
DROP TRIGGER content_on_delete ON asset_log_entries;
DROP TRIGGER content_on_delete ON comments;
DROP TRIGGER content_on_asset_update ON assets;
DROP TRIGGER content_on_comment_update ON comments;
DROP FUNCTION content_on_insert();
DROP FUNCTION content_on_delete();
DROP FUNCTION content_on_asset_update();
DROP FUNCTION content_on_comment_update();
ALTER TABLE assets DROP COLUMN content_id;
ALTER TABLE asset_log_entries DROP COLUMN content_id;
ALTER TABLE comments DROP COLUMN content_id;
DROP TABLE contents;
CREATE TABLE taggings (
    id          BIGSERIAL PRIMARY KEY,
    tag_id      BIGINT NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    asset_id    BIGINT REFERENCES assets (id) ON DELETE CASCADE,
    entry_id    BIGINT REFERENCES asset_log_entries (id) ON DELETE CASCADE,
    comment_id  BIGINT REFERENCES comments (id) ON DELETE CASCADE,
    workshop_id BIGINT REFERENCES workshops (id) ON DELETE SET NULL,
    source      TEXT NOT NULL CHECK (source IN ('text', 'manual')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT tags_one_thing CHECK (num_nonnulls(asset_id, entry_id, comment_id) = 1)
);
