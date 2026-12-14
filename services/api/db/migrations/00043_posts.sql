-- +goose Up
-- Posts: photos with a caption (#tags work), shared on one's profile (seen by
-- everyone) or in a workshop (seen as the workshop is). A post is content:
-- its photos are media on it, comments are on it (on_content_id), likes,
-- tags, reports and the Feed point at it.

-- Content seen by everyone wherever it lives (a post on a profile). Comments
-- take it from what they are on.
ALTER TABLE contents ADD COLUMN public BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE contents DROP CONSTRAINT contents_kind_check,
    ADD CONSTRAINT contents_kind_check CHECK (kind IN ('item', 'entry', 'comment', 'post'));

CREATE TABLE posts (
    id          BIGSERIAL PRIMARY KEY,
    content_id  BIGINT NOT NULL UNIQUE REFERENCES contents (id) ON DELETE CASCADE,
    -- A person's posts go with their account.
    author_id   BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    -- NULL: on the author's profile (a workshop's post whose workshop was
    -- deleted is seen by nobody: contents.public stays false).
    workshop_id BIGINT REFERENCES workshops (id) ON DELETE SET NULL,
    caption     TEXT NOT NULL DEFAULT '' CHECK (char_length(caption) <= 2200),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    edited_at   TIMESTAMPTZ
);
CREATE INDEX posts_author_idx ON posts (author_id, created_at DESC, id DESC);
CREATE INDEX posts_workshop_idx ON posts (workshop_id, created_at DESC, id DESC) WHERE workshop_id IS NOT NULL;

-- Content rows: posts too; a comment is public when what it is on is.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION content_on_insert() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    ws BIGINT;
    part BOOLEAN;
    pub BOOLEAN;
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
    ELSIF TG_TABLE_NAME = 'posts' THEN
        INSERT INTO contents (kind, workshop_id, author_id, public, created_at)
        VALUES ('post', NEW.workshop_id, NEW.author_id, NEW.workshop_id IS NULL, NEW.created_at)
        RETURNING id INTO NEW.content_id;
    ELSE -- comments: where their thread lives
        SELECT t.workshop_id, t.public INTO ws, pub FROM contents t WHERE t.id = NEW.on_content_id;
        INSERT INTO contents (kind, workshop_id, author_id, public, live, created_at)
        VALUES ('comment', ws, NEW.author_id, coalesce(pub, false), NEW.deleted_at IS NULL AND NEW.hidden_at IS NULL, NEW.created_at)
        RETURNING id INTO NEW.content_id;
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd

CREATE TRIGGER content_on_insert BEFORE INSERT ON posts FOR EACH ROW EXECUTE FUNCTION content_on_insert();
CREATE TRIGGER content_on_delete AFTER DELETE ON posts FOR EACH ROW EXECUTE FUNCTION content_on_delete();

-- A post shows in the Feed (its comments do not: they are under it).
-- +goose StatementBegin
CREATE FUNCTION activity_on_post() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO activities (content_id, verb, actor_id, created_at)
    VALUES (NEW.content_id, 'created', NEW.author_id, NEW.created_at);
    RETURN NULL;
END $$;
-- +goose StatementEnd
ALTER FUNCTION activity_on_post() SET search_path FROM CURRENT;
CREATE TRIGGER activity_on_post AFTER INSERT ON posts FOR EACH ROW EXECUTE FUNCTION activity_on_post();

-- Threads: posts are one too.
CREATE OR REPLACE VIEW threads AS
SELECT ct.id AS content_id, ct.kind,
       coalesce(a.id, e.asset_id) AS asset_id,
       e.id AS entry_id,
       p.id AS post_id
FROM contents ct
LEFT JOIN assets a ON a.content_id = ct.id
LEFT JOIN asset_log_entries e ON e.content_id = ct.id
LEFT JOIN posts p ON p.content_id = ct.id
WHERE ct.kind IN ('item', 'entry', 'post');

-- Who may see what: public content, or where it lives.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION visible_contents(viewer BIGINT) RETURNS TABLE (id BIGINT) LANGUAGE sql STABLE AS $$
    SELECT ct.id FROM contents ct
    WHERE ct.public OR ct.workshop_id IN (SELECT v.id FROM visible_workshops(viewer) v)
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION '00043 cannot be rolled back: restore a backup'; END $$;
-- +goose StatementEnd
