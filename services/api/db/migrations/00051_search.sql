-- +goose Up
-- Search across a09f (/search): items, logbook entries, comments and
-- replies, posts, workshops and people. Full text, every word a prefix (see
-- internal/httpapi/search.go); each table gets a GIN index on the same
-- expression the search uses. Logbook entries are HTML: the parser skips
-- tags. A device's owner (name, address, contact) is never searchable.

-- +goose StatementBegin
CREATE FUNCTION asset_search_doc(name TEXT, brand TEXT, model TEXT, serial TEXT, notes TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT setweight(to_tsvector('english', name), 'A')
        || setweight(to_tsvector('english', brand || ' ' || model || ' ' || serial), 'B')
        || setweight(to_tsvector('english', notes), 'C')
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION profile_search_doc(handle TEXT, display_name TEXT, bio TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT setweight(to_tsvector('simple', coalesce(handle, '') || ' ' || display_name), 'A')
        || setweight(to_tsvector('english', bio), 'C')
$$;
-- +goose StatementEnd

CREATE INDEX assets_search_idx ON assets USING GIN (asset_search_doc(name, brand, model, serial, notes)) WHERE kind <> 'part';
CREATE INDEX asset_log_entries_search_idx ON asset_log_entries USING GIN (to_tsvector('english', body));
CREATE INDEX comments_search_idx ON comments USING GIN (to_tsvector('english', body)) WHERE deleted_at IS NULL AND hidden_at IS NULL;
CREATE INDEX posts_search_idx ON posts USING GIN (to_tsvector('english', caption));
CREATE INDEX profiles_search_idx ON profiles USING GIN (profile_search_doc(handle, display_name, bio));

-- +goose Down
DROP INDEX profiles_search_idx;
DROP INDEX posts_search_idx;
DROP INDEX comments_search_idx;
DROP INDEX asset_log_entries_search_idx;
DROP INDEX assets_search_idx;
DROP FUNCTION profile_search_doc(TEXT, TEXT, TEXT);
DROP FUNCTION asset_search_doc(TEXT, TEXT, TEXT, TEXT, TEXT);
