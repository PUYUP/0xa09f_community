-- +goose Up
-- "Help wanted" on a repair or project: what its people are stuck on, so
-- anyone can find it (the Needs help list across workshops, the Feed) and
-- answer in its discussion. Cleared when solved or no longer needed.
ALTER TABLE assets
    ADD COLUMN help_wanted_at TIMESTAMPTZ,
    ADD COLUMN help_note      TEXT NOT NULL DEFAULT '' CHECK (char_length(help_note) <= 1000),
    ADD COLUMN help_by        BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL;
CREATE INDEX assets_help_wanted_idx ON assets (help_wanted_at DESC, id DESC) WHERE help_wanted_at IS NOT NULL;

-- The Feed: "Budi asked for help with …" (gone again when the help is no
-- longer wanted; asking again is a new row).
ALTER TABLE activities DROP CONSTRAINT activities_type_check;
ALTER TABLE activities ADD CONSTRAINT activities_type_check CHECK (type IN ('entry', 'comment', 'item', 'help'));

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

-- +goose Down
DROP TRIGGER activity_on_help ON assets;
DROP FUNCTION activity_on_help();
DELETE FROM activities WHERE type = 'help';
ALTER TABLE activities DROP CONSTRAINT activities_type_check;
ALTER TABLE activities ADD CONSTRAINT activities_type_check CHECK (type IN ('entry', 'comment', 'item'));
DROP INDEX assets_help_wanted_idx;
ALTER TABLE assets DROP COLUMN help_by, DROP COLUMN help_note, DROP COLUMN help_wanted_at;
