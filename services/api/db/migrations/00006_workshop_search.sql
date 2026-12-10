-- +goose Up
-- Full-text search over workshops: the name weighs more than the description.
-- English stemming ("radios" finds "radio"); queries add prefix matching
-- ("tub" finds "tube"), see internal/httpapi/search.go.
-- One function for both the index and the queries, so the index is used.
-- +goose StatementBegin
CREATE FUNCTION workshop_search_doc(name TEXT, description TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT setweight(to_tsvector('english', name), 'A')
        || setweight(to_tsvector('english', description), 'B')
$$;
-- +goose StatementEnd
CREATE INDEX workshops_search_idx ON workshops USING GIN (workshop_search_doc(name, description));

-- +goose Down
DROP INDEX workshops_search_idx;
DROP FUNCTION workshop_search_doc(TEXT, TEXT);
