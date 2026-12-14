-- +goose Up
-- Comments are on a piece of content: an item (its discussion), a logbook
-- entry, and posts later. on_content_id is that thread; the item or entry
-- it is comes from the view `threads` (nothing copied).

CREATE VIEW threads AS
SELECT ct.id AS content_id, ct.kind,
       coalesce(a.id, e.asset_id) AS asset_id,
       e.id AS entry_id
FROM contents ct
LEFT JOIN assets a ON a.content_id = ct.id
LEFT JOIN asset_log_entries e ON e.content_id = ct.id
WHERE ct.kind IN ('item', 'entry');

ALTER TABLE comments ADD COLUMN on_content_id BIGINT;
UPDATE comments c SET on_content_id = CASE WHEN c.entry_id IS NULL
        THEN (SELECT a.content_id FROM assets a WHERE a.id = c.asset_id)
        ELSE (SELECT e.content_id FROM asset_log_entries e WHERE e.id = c.entry_id) END;
ALTER TABLE comments ALTER COLUMN on_content_id SET NOT NULL,
    ADD CONSTRAINT comments_on_content_fkey FOREIGN KEY (on_content_id) REFERENCES contents (id) ON DELETE CASCADE;
CREATE INDEX comments_thread_idx ON comments (on_content_id, created_at);

-- Muting a thread: the content it is on.
ALTER TABLE comment_mutes ADD COLUMN content_id BIGINT;
UPDATE comment_mutes m SET content_id = CASE WHEN m.entry_id = 0
        THEN (SELECT a.content_id FROM assets a WHERE a.id = m.asset_id)
        ELSE (SELECT e.content_id FROM asset_log_entries e WHERE e.id = m.entry_id) END;
DELETE FROM comment_mutes WHERE content_id IS NULL;
ALTER TABLE comment_mutes DROP CONSTRAINT comment_mutes_pkey,
    DROP COLUMN asset_id, DROP COLUMN entry_id,
    ALTER COLUMN content_id SET NOT NULL,
    ADD CONSTRAINT comment_mutes_content_fkey FOREIGN KEY (content_id) REFERENCES contents (id) ON DELETE CASCADE,
    ADD PRIMARY KEY (user_id, content_id);

-- The triggers that read a comment's item now read its thread.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION content_on_insert() RETURNS trigger LANGUAGE plpgsql AS $$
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
    ELSIF TG_TABLE_NAME = 'asset_log_entries' THEN
        SELECT a.workshop_id, a.kind = 'part' INTO ws, part FROM assets a WHERE a.id = NEW.asset_id;
        INSERT INTO contents (kind, workshop_id, author_id, live, created_at)
        VALUES ('entry', ws, NEW.created_by, NOT coalesce(part, false), NEW.created_at)
        RETURNING id INTO NEW.content_id;
    ELSE -- comments: where its thread lives
        SELECT t.workshop_id INTO ws FROM contents t WHERE t.id = NEW.on_content_id;
        INSERT INTO contents (kind, workshop_id, author_id, live, created_at)
        VALUES ('comment', ws, NEW.author_id, NEW.deleted_at IS NULL AND NEW.hidden_at IS NULL, NEW.created_at)
        RETURNING id INTO NEW.content_id;
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION content_on_asset_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE contents SET workshop_id = NEW.workshop_id, live = NEW.kind <> 'part' WHERE id = NEW.content_id;
    UPDATE contents c SET workshop_id = NEW.workshop_id, live = NEW.kind <> 'part'
    FROM asset_log_entries e WHERE e.asset_id = NEW.id AND c.id = e.content_id;
    -- comments on it and on its entries
    UPDATE contents c SET workshop_id = NEW.workshop_id
    FROM comments m JOIN threads t ON t.content_id = m.on_content_id
    WHERE t.asset_id = NEW.id AND c.id = m.content_id;
    RETURN NULL;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION activity_on_comment() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM threads t JOIN assets a ON a.id = t.asset_id
               WHERE t.content_id = NEW.on_content_id AND a.workshop_id IS NOT NULL AND a.kind IN ('device', 'tool', 'project')) THEN
        INSERT INTO activities (content_id, verb, actor_id, created_at)
        VALUES (NEW.content_id, 'created', NEW.author_id, NEW.created_at);
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd

DROP INDEX comments_discussion_idx;
DROP INDEX comments_entry_idx;
ALTER TABLE comments DROP COLUMN asset_id, DROP COLUMN entry_id;

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION '00040 cannot be rolled back: restore a backup'; END $$;
-- +goose StatementEnd
