-- +goose Up
-- A member's profile photo. Like a workshop's logo: its file is media (role
-- avatar), stored as a 256x256 PNG plus a 128x128 one (-sm), and the
-- profile points at it by its storage key. When the profile lets go of it,
-- the media row goes (trigger media_on_release).
ALTER TABLE media DROP CONSTRAINT media_role_check;
ALTER TABLE media ADD CONSTRAINT media_role_check CHECK (role IN ('photo', 'document', 'logo', 'avatar'));
ALTER TABLE media ADD CONSTRAINT media_avatar CHECK (role <> 'avatar' OR key IS NOT NULL);

ALTER TABLE profiles ADD COLUMN avatar_key TEXT
    CONSTRAINT profiles_avatar_fkey REFERENCES media (key) ON DELETE SET NULL;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION media_on_release() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    old_key TEXT;
    new_key TEXT;
BEGIN
    IF TG_TABLE_NAME = 'workshops' THEN
        old_key := OLD.logo_key;
        new_key := CASE WHEN TG_OP = 'UPDATE' THEN NEW.logo_key END;
    ELSIF TG_TABLE_NAME = 'profiles' THEN
        old_key := OLD.avatar_key;
        new_key := CASE WHEN TG_OP = 'UPDATE' THEN NEW.avatar_key END;
    ELSE
        old_key := OLD.photo_key;
        new_key := CASE WHEN TG_OP = 'UPDATE' THEN NEW.photo_key END;
    END IF;
    IF old_key IS NOT NULL AND old_key IS DISTINCT FROM new_key THEN
        DELETE FROM media WHERE key = old_key AND content_id IS NULL;
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd
-- CREATE OR REPLACE drops the function's settings: set them again.
ALTER FUNCTION media_on_release() SET search_path FROM CURRENT;
CREATE TRIGGER media_on_release AFTER UPDATE OF avatar_key OR DELETE ON profiles
    FOR EACH ROW EXECUTE FUNCTION media_on_release();

-- +goose Down
DROP TRIGGER media_on_release ON profiles;
ALTER TABLE profiles DROP COLUMN avatar_key;
DELETE FROM media WHERE role = 'avatar';
ALTER TABLE media DROP CONSTRAINT media_avatar;
ALTER TABLE media DROP CONSTRAINT media_role_check;
ALTER TABLE media ADD CONSTRAINT media_role_check CHECK (role IN ('photo', 'document', 'logo'));
