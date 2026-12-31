-- +goose Up
-- Search splits what is typed at everything but letters and digits
-- (searchQuery() in internal/httpapi/search.go), but PostgreSQL kept "-123",
-- "3.3" and "AC/DC" as one word: TR-123, 3.3V and AC/DC were not found, even
-- typed as written. The text is now split the same way: punctuation becomes a
-- space first. No function calls another: an index is built with an empty
-- search_path. The indexes hold the old words, so they are built again.

DROP INDEX workshops_search_idx;
DROP INDEX assets_search_idx;
DROP INDEX asset_log_entries_search_idx;
DROP INDEX comments_search_idx;
DROP INDEX posts_search_idx;
DROP INDEX profiles_search_idx;

-- Plain text: notes, comments.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION text_search_doc(body TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT to_tsvector('english', regexp_replace(body, '[!-/:-@\[-`{-~]+', ' ', 'g'))
$$;
-- +goose StatementEnd

-- HTML: logbook entries, captions. Tags and entities (&amp;) are not words.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION html_search_doc(body TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT to_tsvector('english', regexp_replace(regexp_replace(body, '</?[A-Za-z][^>]*>|&#?[A-Za-z0-9]+;', ' ', 'g'), '[!-/:-@\[-`{-~]+', ' ', 'g'))
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION workshop_search_doc(name TEXT, description TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT setweight(to_tsvector('english', regexp_replace(name, '[!-/:-@\[-`{-~]+', ' ', 'g')), 'A')
        || setweight(to_tsvector('english', regexp_replace(description, '[!-/:-@\[-`{-~]+', ' ', 'g')), 'B')
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION asset_search_doc(name TEXT, brand TEXT, model TEXT, serial TEXT, notes TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT setweight(to_tsvector('english', regexp_replace(name, '[!-/:-@\[-`{-~]+', ' ', 'g')), 'A')
        || setweight(to_tsvector('english', regexp_replace(brand || ' ' || model || ' ' || serial, '[!-/:-@\[-`{-~]+', ' ', 'g')), 'B')
        || setweight(to_tsvector('english', regexp_replace(notes, '[!-/:-@\[-`{-~]+', ' ', 'g')), 'C')
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION profile_search_doc(handle TEXT, display_name TEXT, bio TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT setweight(to_tsvector('simple', regexp_replace(coalesce(handle, '') || ' ' || display_name, '[!-/:-@\[-`{-~]+', ' ', 'g')), 'A')
        || setweight(to_tsvector('english', regexp_replace(bio, '[!-/:-@\[-`{-~]+', ' ', 'g')), 'C')
$$;
-- +goose StatementEnd

CREATE INDEX workshops_search_idx ON workshops USING GIN (workshop_search_doc(name, description));
CREATE INDEX assets_search_idx ON assets USING GIN (asset_search_doc(name, brand, model, serial, notes)) WHERE kind <> 'part';
CREATE INDEX asset_log_entries_search_idx ON asset_log_entries USING GIN (html_search_doc(body));
CREATE INDEX comments_search_idx ON comments USING GIN (text_search_doc(body)) WHERE deleted_at IS NULL AND hidden_at IS NULL;
CREATE INDEX posts_search_idx ON posts USING GIN (html_search_doc(caption));
CREATE INDEX profiles_search_idx ON profiles USING GIN (profile_search_doc(handle, display_name, bio));

-- +goose Down
DROP INDEX workshops_search_idx;
DROP INDEX assets_search_idx;
DROP INDEX asset_log_entries_search_idx;
DROP INDEX comments_search_idx;
DROP INDEX posts_search_idx;
DROP INDEX profiles_search_idx;
DROP FUNCTION html_search_doc(TEXT);
DROP FUNCTION text_search_doc(TEXT);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION workshop_search_doc(name TEXT, description TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT setweight(to_tsvector('english', name), 'A')
        || setweight(to_tsvector('english', description), 'B')
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION asset_search_doc(name TEXT, brand TEXT, model TEXT, serial TEXT, notes TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT setweight(to_tsvector('english', name), 'A')
        || setweight(to_tsvector('english', brand || ' ' || model || ' ' || serial), 'B')
        || setweight(to_tsvector('english', notes), 'C')
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION profile_search_doc(handle TEXT, display_name TEXT, bio TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT setweight(to_tsvector('simple', coalesce(handle, '') || ' ' || display_name), 'A')
        || setweight(to_tsvector('english', bio), 'C')
$$;
-- +goose StatementEnd

CREATE INDEX workshops_search_idx ON workshops USING GIN (workshop_search_doc(name, description));
CREATE INDEX assets_search_idx ON assets USING GIN (asset_search_doc(name, brand, model, serial, notes)) WHERE kind <> 'part';
CREATE INDEX asset_log_entries_search_idx ON asset_log_entries USING GIN (to_tsvector('english', body));
CREATE INDEX comments_search_idx ON comments USING GIN (to_tsvector('english', body)) WHERE deleted_at IS NULL AND hidden_at IS NULL;
CREATE INDEX posts_search_idx ON posts USING GIN (to_tsvector('english', caption));
CREATE INDEX profiles_search_idx ON profiles USING GIN (profile_search_doc(handle, display_name, bio));
