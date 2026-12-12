-- +goose Up
-- The Feed's own table: one row per thing that happened in a workshop, with
-- an index per workshop and one across a09f, so a page of the Feed stays one
-- index scan however large the logbooks grow. Written by triggers on the
-- tables themselves (whoever writes: the API, seeds, the admin), and gone
-- with what it points at (ON DELETE CASCADE). Comments removed by their
-- author while replies stay, or hidden, are left out when read.
--   entry:   a logbook entry (first: the item was started with it)
--   comment: a comment or reply
--   item:    a repair, project or tool added without a logbook entry
-- Parts are for members only: they have no rows.
CREATE TABLE activities (
    id          BIGSERIAL PRIMARY KEY,
    -- NULL once its workshop is deleted (content outlives workshops): out of every feed.
    workshop_id BIGINT REFERENCES workshops (id) ON DELETE SET NULL,
    asset_id    BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    type        TEXT   NOT NULL CHECK (type IN ('entry', 'comment', 'item')),
    entry_id    BIGINT REFERENCES asset_log_entries (id) ON DELETE CASCADE,
    comment_id  BIGINT REFERENCES comments (id) ON DELETE CASCADE,
    actor_id    BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    first       BOOLEAN NOT NULL DEFAULT false,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX activities_workshop_idx ON activities (workshop_id, created_at DESC, id DESC);
CREATE INDEX activities_all_idx ON activities (created_at DESC, id DESC);
CREATE UNIQUE INDEX activities_entry_uniq ON activities (entry_id) WHERE entry_id IS NOT NULL AND type = 'entry';
CREATE UNIQUE INDEX activities_comment_uniq ON activities (comment_id) WHERE comment_id IS NOT NULL;
CREATE INDEX activities_asset_idx ON activities (asset_id);

-- +goose StatementBegin
CREATE FUNCTION activity_on_asset() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.workshop_id IS NOT NULL AND NEW.kind IN ('device', 'tool', 'project') THEN
        INSERT INTO activities (workshop_id, asset_id, type, actor_id, first, created_at)
        VALUES (NEW.workshop_id, NEW.id, 'item', NEW.created_by, true, NEW.created_at);
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION activity_on_entry() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    w BIGINT;
    k TEXT;
    is_first BOOLEAN;
BEGIN
    SELECT workshop_id, kind INTO w, k FROM assets WHERE id = NEW.asset_id;
    IF w IS NULL OR k NOT IN ('device', 'tool', 'project') THEN
        RETURN NULL;
    END IF;
    is_first := NOT EXISTS (SELECT 1 FROM asset_log_entries o WHERE o.asset_id = NEW.asset_id AND o.id <> NEW.id);
    -- An item started with its first entry shows once, as that entry.
    IF is_first THEN
        DELETE FROM activities WHERE type = 'item' AND asset_id = NEW.asset_id;
    END IF;
    INSERT INTO activities (workshop_id, asset_id, type, entry_id, actor_id, first, created_at)
    VALUES (w, NEW.asset_id, 'entry', NEW.id, NEW.created_by, is_first, NEW.created_at);
    RETURN NULL;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION activity_on_comment() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    w BIGINT;
BEGIN
    SELECT workshop_id INTO w FROM assets WHERE id = NEW.asset_id AND kind IN ('device', 'tool', 'project');
    IF w IS NOT NULL THEN
        INSERT INTO activities (workshop_id, asset_id, type, entry_id, comment_id, actor_id, created_at)
        VALUES (w, NEW.asset_id, 'comment', NEW.entry_id, NEW.id, NEW.author_id, NEW.created_at);
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd

CREATE TRIGGER activity_on_asset AFTER INSERT ON assets FOR EACH ROW EXECUTE FUNCTION activity_on_asset();
CREATE TRIGGER activity_on_entry AFTER INSERT ON asset_log_entries FOR EACH ROW EXECUTE FUNCTION activity_on_entry();
CREATE TRIGGER activity_on_comment AFTER INSERT ON comments FOR EACH ROW EXECUTE FUNCTION activity_on_comment();

-- What happened before this table: the same rows, from the tables themselves.
INSERT INTO activities (workshop_id, asset_id, type, entry_id, actor_id, first, created_at)
SELECT a.workshop_id, e.asset_id, 'entry', e.id, e.created_by,
       NOT EXISTS (SELECT 1 FROM asset_log_entries o WHERE o.asset_id = e.asset_id AND o.id < e.id), e.created_at
FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
WHERE a.workshop_id IS NOT NULL AND a.kind IN ('device', 'tool', 'project')
ORDER BY e.created_at, e.id;

INSERT INTO activities (workshop_id, asset_id, type, entry_id, comment_id, actor_id, created_at)
SELECT a.workshop_id, c.asset_id, 'comment', c.entry_id, c.id, c.author_id, c.created_at
FROM comments c JOIN assets a ON a.id = c.asset_id
WHERE a.workshop_id IS NOT NULL AND a.kind IN ('device', 'tool', 'project')
ORDER BY c.created_at, c.id;

INSERT INTO activities (workshop_id, asset_id, type, actor_id, first, created_at)
SELECT a.workshop_id, a.id, 'item', a.created_by, true, a.created_at
FROM assets a
WHERE a.workshop_id IS NOT NULL AND a.kind IN ('device', 'tool', 'project')
  AND NOT EXISTS (SELECT 1 FROM asset_log_entries o WHERE o.asset_id = a.id)
ORDER BY a.created_at, a.id;

-- +goose Down
DROP TRIGGER activity_on_comment ON comments;
DROP TRIGGER activity_on_entry ON asset_log_entries;
DROP TRIGGER activity_on_asset ON assets;
DROP FUNCTION activity_on_comment();
DROP FUNCTION activity_on_entry();
DROP FUNCTION activity_on_asset();
DROP TABLE activities;
