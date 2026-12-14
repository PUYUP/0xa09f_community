-- +goose Up
-- Every file in one table: photos (an item's, a logbook entry's, a
-- comment's; posts later), documents (a file, or a link) and workshop logos.
-- A file is on a piece of content (content_id: it goes with it), or not on
-- one yet: a working note's photo (log_draft_notes.photo_key) or a
-- workshop's logo (workshops.logo_key), which point at it by its storage
-- key. When those let go of it, triggers remove its row. Removing the stored
-- file itself is the API's job, as before.
CREATE TABLE media (
    id         BIGSERIAL PRIMARY KEY,
    content_id BIGINT REFERENCES contents (id) ON DELETE CASCADE,
    role       TEXT NOT NULL CHECK (role IN ('photo', 'document', 'logo')),
    key        TEXT UNIQUE,                                  -- the file in storage (NULL: a document given as a link)
    thumb_key  TEXT,                                         -- photos
    url        TEXT CHECK (char_length(url) <= 2000),        -- a document given as a link
    width      INT,
    height     INT,
    size       BIGINT,                                       -- documents
    caption    TEXT NOT NULL DEFAULT '' CHECK (char_length(caption) <= 500), -- a photo's caption, a document's title
    position   INT NOT NULL DEFAULT 0,                       -- order among its content's photos (the first: the cover)
    created_by BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT media_photo CHECK (role <> 'photo' OR (key IS NOT NULL AND thumb_key IS NOT NULL)),
    CONSTRAINT media_document CHECK (role <> 'document' OR ((url IS NULL) <> (key IS NULL) AND char_length(caption) BETWEEN 1 AND 200)),
    CONSTRAINT media_logo CHECK (role <> 'logo' OR key IS NOT NULL)
);
CREATE INDEX media_content_idx ON media (content_id, role, position, id) WHERE content_id IS NOT NULL;

-- What is there already (in the order it was added). A file listed twice
-- (the same stored key on two rows) is kept once: the first.
INSERT INTO media (content_id, role, key, thumb_key, width, height, caption, position, created_by, created_at)
SELECT a.content_id, 'photo', p.key, p.thumb_key, p.width, p.height, p.caption, p.position, p.created_by, p.created_at
FROM asset_photos p JOIN assets a ON a.id = p.asset_id ORDER BY p.id
ON CONFLICT (key) DO NOTHING;
INSERT INTO media (content_id, role, key, thumb_key, width, height, caption, created_by, created_at)
SELECT e.content_id, 'photo', p.key, p.thumb_key, p.width, p.height, p.caption, p.created_by, p.created_at
FROM asset_log_photos p JOIN asset_log_entries e ON e.id = p.entry_id ORDER BY p.id
ON CONFLICT (key) DO NOTHING;
INSERT INTO media (content_id, role, key, thumb_key, width, height, created_by, created_at)
SELECT c.content_id, 'photo', p.key, p.thumb_key, p.width, p.height, c.author_id, p.created_at
FROM comment_photos p JOIN comments c ON c.id = p.comment_id ORDER BY p.id
ON CONFLICT (key) DO NOTHING;
INSERT INTO media (content_id, role, key, url, size, caption, created_by, created_at)
SELECT a.content_id, 'document', d.file_key, d.url, d.file_size, d.title, d.created_by, d.created_at
FROM asset_documents d JOIN assets a ON a.id = d.asset_id ORDER BY d.id
ON CONFLICT (key) DO NOTHING;
INSERT INTO media (role, key, thumb_key, width, height, created_by, created_at)
SELECT 'photo', n.photo_key, n.photo_thumb, n.photo_w, n.photo_h, d.author_id, n.created_at
FROM log_draft_notes n JOIN log_drafts d ON d.id = n.draft_id WHERE n.photo_key IS NOT NULL ORDER BY n.id
ON CONFLICT (key) DO NOTHING;
INSERT INTO media (role, key, created_at)
SELECT 'logo', w.logo_key, w.updated_at FROM workshops w WHERE w.logo_key IS NOT NULL
ON CONFLICT (key) DO NOTHING;

DROP TABLE asset_photos;
DROP TABLE asset_log_photos;
DROP TABLE comment_photos;
DROP TABLE asset_documents;

-- A working note's photo and a workshop's logo point at their file.
ALTER TABLE log_draft_notes DROP COLUMN photo_thumb, DROP COLUMN photo_w, DROP COLUMN photo_h,
    ADD CONSTRAINT log_draft_notes_photo_fkey FOREIGN KEY (photo_key) REFERENCES media (key) ON DELETE SET NULL;
ALTER TABLE workshops
    ADD CONSTRAINT workshops_logo_fkey FOREIGN KEY (logo_key) REFERENCES media (key) ON DELETE SET NULL;

-- When they let go of a file that is on no content, its row goes.
-- +goose StatementBegin
CREATE FUNCTION media_on_release() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    old_key TEXT;
    new_key TEXT;
BEGIN
    IF TG_TABLE_NAME = 'workshops' THEN
        old_key := OLD.logo_key;
        new_key := CASE WHEN TG_OP = 'UPDATE' THEN NEW.logo_key END;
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
ALTER FUNCTION media_on_release() SET search_path FROM CURRENT;
CREATE TRIGGER media_on_release AFTER UPDATE OF photo_key OR DELETE ON log_draft_notes
    FOR EACH ROW EXECUTE FUNCTION media_on_release();
CREATE TRIGGER media_on_release AFTER UPDATE OF logo_key OR DELETE ON workshops
    FOR EACH ROW EXECUTE FUNCTION media_on_release();

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION '00042 cannot be rolled back: restore a backup'; END $$;
-- +goose StatementEnd
