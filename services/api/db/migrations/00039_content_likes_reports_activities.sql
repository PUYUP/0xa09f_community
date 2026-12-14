-- +goose Up
-- Likes, reports and the Feed's events point at contents, like tags: one
-- column for any kind of content (posts too, later), and nothing copied
-- that can change (where a thing lives, whether it is removed) - that is
-- read from contents.

-- ---- likes: one table for anything liked ---------------------------------------------
CREATE TABLE likes (
    content_id BIGINT NOT NULL REFERENCES contents (id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (content_id, user_id)
);
CREATE INDEX likes_user_idx ON likes (user_id, created_at DESC);
INSERT INTO likes (content_id, user_id, created_at)
SELECT e.content_id, l.user_id, l.created_at FROM entry_likes l JOIN asset_log_entries e ON e.id = l.entry_id;
INSERT INTO likes (content_id, user_id, created_at)
SELECT c.content_id, l.user_id, l.created_at FROM comment_likes l JOIN comments c ON c.id = l.comment_id;
DROP TABLE entry_likes;
DROP TABLE comment_likes;

-- ---- reports to the a09f team (Django Admin): any content ------------------------------
CREATE TABLE reports (
    id          BIGSERIAL PRIMARY KEY,
    content_id  BIGINT NOT NULL REFERENCES contents (id) ON DELETE CASCADE,
    reporter_id BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    reason      TEXT NOT NULL DEFAULT '' CHECK (char_length(reason) <= 500),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    resolved_at TIMESTAMPTZ,
    UNIQUE (content_id, reporter_id)
);
INSERT INTO reports (content_id, reporter_id, reason, created_at, resolved_at)
SELECT c.content_id, r.reporter_id, r.reason, r.created_at, r.resolved_at
FROM comment_reports r JOIN comments c ON c.id = r.comment_id;
DROP TABLE comment_reports;

-- ---- activities: what happened to which content, by whom, when ------------------------
--   verb 'created': the content was made (an item added without a logbook
--                   entry, an entry - first: the item was started with it -,
--                   a comment);
--   verb 'help':    help asked on an item (help_request_id);
--   verb 'solved':  that help request solved.
-- Where it lives and whether it is still shown come from contents.
ALTER TABLE activities ADD COLUMN content_id BIGINT, ADD COLUMN verb TEXT;
UPDATE activities act SET content_id = CASE act.type
        WHEN 'entry' THEN (SELECT e.content_id FROM asset_log_entries e WHERE e.id = act.entry_id)
        WHEN 'comment' THEN (SELECT c.content_id FROM comments c WHERE c.id = act.comment_id)
        ELSE (SELECT a.content_id FROM assets a WHERE a.id = act.asset_id) END,
    verb = CASE WHEN act.type IN ('item', 'entry', 'comment') THEN 'created' ELSE act.type END;
DELETE FROM activities WHERE content_id IS NULL;

DROP TRIGGER activity_on_asset ON assets;
DROP TRIGGER activity_on_entry ON asset_log_entries;
DROP TRIGGER activity_on_comment ON comments;
DROP TRIGGER activity_on_help_request ON help_requests;
DROP FUNCTION activity_on_asset();
DROP FUNCTION activity_on_entry();
DROP FUNCTION activity_on_comment();
DROP FUNCTION activity_on_help_request();

DROP INDEX activities_workshop_idx;
DROP INDEX activities_entry_uniq;
DROP INDEX activities_comment_uniq;
DROP INDEX activities_asset_idx;
ALTER TABLE activities DROP CONSTRAINT activities_type_check,
    DROP COLUMN type, DROP COLUMN workshop_id, DROP COLUMN asset_id, DROP COLUMN entry_id, DROP COLUMN comment_id,
    ALTER COLUMN content_id SET NOT NULL, ALTER COLUMN verb SET NOT NULL,
    ADD CONSTRAINT activities_content_fkey FOREIGN KEY (content_id) REFERENCES contents (id) ON DELETE CASCADE,
    ADD CONSTRAINT activities_verb_check CHECK (verb IN ('created', 'help', 'solved'));
CREATE UNIQUE INDEX activities_created_uniq ON activities (content_id) WHERE verb = 'created';
CREATE INDEX activities_content_idx ON activities (content_id, created_at DESC);

-- Written by triggers, whoever writes (the API, seeds, the admin). Parts and
-- things outside a workshop have none.
-- +goose StatementBegin
CREATE FUNCTION activity_on_asset() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.workshop_id IS NOT NULL AND NEW.kind IN ('device', 'tool', 'project') THEN
        INSERT INTO activities (content_id, verb, actor_id, first, created_at)
        VALUES (NEW.content_id, 'created', NEW.created_by, true, NEW.created_at);
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION activity_on_entry() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    a assets%ROWTYPE;
    is_first BOOLEAN;
BEGIN
    SELECT * INTO a FROM assets WHERE id = NEW.asset_id;
    IF a.workshop_id IS NULL OR a.kind NOT IN ('device', 'tool', 'project') THEN
        RETURN NULL;
    END IF;
    is_first := NOT EXISTS (SELECT 1 FROM asset_log_entries o WHERE o.asset_id = NEW.asset_id AND o.id <> NEW.id);
    -- An item started with its first entry shows once, as that entry.
    IF is_first THEN
        DELETE FROM activities WHERE content_id = a.content_id AND verb = 'created';
    END IF;
    INSERT INTO activities (content_id, verb, actor_id, first, created_at)
    VALUES (NEW.content_id, 'created', NEW.created_by, is_first, NEW.created_at);
    RETURN NULL;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION activity_on_comment() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM assets WHERE id = NEW.asset_id AND workshop_id IS NOT NULL AND kind IN ('device', 'tool', 'project')) THEN
        INSERT INTO activities (content_id, verb, actor_id, created_at)
        VALUES (NEW.content_id, 'created', NEW.author_id, NEW.created_at);
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION activity_on_help_request() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    item BIGINT;
BEGIN
    SELECT content_id INTO item FROM assets WHERE id = NEW.asset_id AND workshop_id IS NOT NULL AND kind IN ('device', 'project');
    IF item IS NULL THEN
        RETURN NULL;
    END IF;
    IF TG_OP = 'INSERT' THEN
        INSERT INTO activities (content_id, verb, help_request_id, actor_id, created_at)
        VALUES (item, 'help', NEW.id, NEW.asked_by, NEW.asked_at);
    ELSIF OLD.closed_at IS NULL AND NEW.closed_at IS NOT NULL AND NEW.outcome = 'solved' THEN
        INSERT INTO activities (content_id, verb, help_request_id, actor_id, created_at)
        VALUES (item, 'solved', NEW.id, NEW.closed_by, NEW.closed_at);
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd

ALTER FUNCTION activity_on_asset() SET search_path FROM CURRENT;
ALTER FUNCTION activity_on_entry() SET search_path FROM CURRENT;
ALTER FUNCTION activity_on_comment() SET search_path FROM CURRENT;
ALTER FUNCTION activity_on_help_request() SET search_path FROM CURRENT;
CREATE TRIGGER activity_on_asset AFTER INSERT ON assets FOR EACH ROW EXECUTE FUNCTION activity_on_asset();
CREATE TRIGGER activity_on_entry AFTER INSERT ON asset_log_entries FOR EACH ROW EXECUTE FUNCTION activity_on_entry();
CREATE TRIGGER activity_on_comment AFTER INSERT ON comments FOR EACH ROW EXECUTE FUNCTION activity_on_comment();
CREATE TRIGGER activity_on_help_request AFTER INSERT OR UPDATE OF closed_at ON help_requests
    FOR EACH ROW EXECUTE FUNCTION activity_on_help_request();

-- +goose Down
-- Not reversible in place (the old tables are gone): restore a backup instead.
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION '00039 cannot be rolled back: restore a backup'; END $$;
-- +goose StatementEnd
