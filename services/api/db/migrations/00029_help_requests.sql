-- +goose Up
-- Help requests with their history: each time a repair or project asked for
-- help, what it was stuck on, and how it ended (solved, with the comment
-- that helped, or withdrawn). At most one open at a time per item. Replaces
-- the help_* columns of assets (00028).
CREATE TABLE help_requests (
    id                BIGSERIAL PRIMARY KEY,
    asset_id          BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    note              TEXT NOT NULL CHECK (note <> '' AND char_length(note) <= 1000),
    asked_by          BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    asked_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    closed_at         TIMESTAMPTZ,              -- NULL: still asking
    closed_by         BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    outcome           TEXT CHECK (outcome IN ('solved', 'withdrawn')),
    helped_comment_id BIGINT REFERENCES comments (id) ON DELETE SET NULL,
    CONSTRAINT closed_with_outcome CHECK ((closed_at IS NULL) = (outcome IS NULL))
);
CREATE UNIQUE INDEX help_requests_open ON help_requests (asset_id) WHERE closed_at IS NULL;
CREATE INDEX help_requests_asked_idx ON help_requests (asked_at DESC, id DESC) WHERE closed_at IS NULL;
CREATE INDEX help_requests_solved_idx ON help_requests (closed_at DESC, id DESC) WHERE outcome = 'solved';
CREATE INDEX help_requests_asset_idx ON help_requests (asset_id, asked_at DESC);

-- What is asking now (nothing was kept of what was solved before).
INSERT INTO help_requests (asset_id, note, asked_by, asked_at)
SELECT id, help_note, help_by, help_wanted_at FROM assets
WHERE help_wanted_at IS NOT NULL AND help_note <> '';

-- The Feed: "asked for help" stays as history; "solved" is added.
ALTER TABLE activities ADD COLUMN help_request_id BIGINT REFERENCES help_requests (id) ON DELETE CASCADE;
ALTER TABLE activities DROP CONSTRAINT activities_type_check;
ALTER TABLE activities ADD CONSTRAINT activities_type_check CHECK (type IN ('entry', 'comment', 'item', 'help', 'solved'));
UPDATE activities act SET help_request_id = h.id
FROM help_requests h WHERE act.type = 'help' AND h.asset_id = act.asset_id AND h.closed_at IS NULL;
DELETE FROM activities WHERE type = 'help' AND help_request_id IS NULL;

DROP TRIGGER activity_on_help ON assets;
DROP FUNCTION activity_on_help();
DROP INDEX assets_help_wanted_idx;
ALTER TABLE assets DROP COLUMN help_by, DROP COLUMN help_note, DROP COLUMN help_wanted_at;

-- +goose StatementBegin
CREATE FUNCTION activity_on_help_request() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    w BIGINT;
BEGIN
    SELECT workshop_id INTO w FROM assets WHERE id = NEW.asset_id AND kind IN ('device', 'project');
    IF w IS NULL THEN
        RETURN NULL;
    END IF;
    IF TG_OP = 'INSERT' THEN
        INSERT INTO activities (workshop_id, asset_id, type, help_request_id, actor_id, created_at)
        VALUES (w, NEW.asset_id, 'help', NEW.id, NEW.asked_by, NEW.asked_at);
    ELSIF OLD.closed_at IS NULL AND NEW.closed_at IS NOT NULL AND NEW.outcome = 'solved' THEN
        INSERT INTO activities (workshop_id, asset_id, type, help_request_id, comment_id, actor_id, created_at)
        VALUES (w, NEW.asset_id, 'solved', NEW.id, NULL, NEW.closed_by, NEW.closed_at);
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd

CREATE TRIGGER activity_on_help_request AFTER INSERT OR UPDATE OF closed_at ON help_requests
    FOR EACH ROW EXECUTE FUNCTION activity_on_help_request();

-- +goose Down
DROP TRIGGER activity_on_help_request ON help_requests;
DROP FUNCTION activity_on_help_request();
ALTER TABLE assets
    ADD COLUMN help_wanted_at TIMESTAMPTZ,
    ADD COLUMN help_note      TEXT NOT NULL DEFAULT '' CHECK (char_length(help_note) <= 1000),
    ADD COLUMN help_by        BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL;
CREATE INDEX assets_help_wanted_idx ON assets (help_wanted_at DESC, id DESC) WHERE help_wanted_at IS NOT NULL;
UPDATE assets a SET help_wanted_at = h.asked_at, help_note = h.note, help_by = h.asked_by
FROM help_requests h WHERE h.asset_id = a.id AND h.closed_at IS NULL;
DELETE FROM activities WHERE type IN ('help', 'solved');
ALTER TABLE activities DROP CONSTRAINT activities_type_check;
ALTER TABLE activities ADD CONSTRAINT activities_type_check CHECK (type IN ('entry', 'comment', 'item', 'help'));
ALTER TABLE activities DROP COLUMN help_request_id;
DROP TABLE help_requests;
-- +goose StatementBegin
CREATE FUNCTION activity_on_help() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.help_wanted_at IS NOT DISTINCT FROM OLD.help_wanted_at THEN
        RETURN NULL;
    END IF;
    DELETE FROM activities WHERE type = 'help' AND asset_id = NEW.id;
    IF NEW.help_wanted_at IS NOT NULL AND NEW.workshop_id IS NOT NULL AND NEW.kind IN ('device', 'project') THEN
        INSERT INTO activities (workshop_id, asset_id, type, actor_id, created_at)
        VALUES (NEW.workshop_id, NEW.id, 'help', NEW.help_by, NEW.help_wanted_at);
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd
CREATE TRIGGER activity_on_help AFTER UPDATE OF help_wanted_at ON assets FOR EACH ROW EXECUTE FUNCTION activity_on_help();
