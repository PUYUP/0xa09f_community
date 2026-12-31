-- +goose Up
-- AC/DC is now also indexed as ACDC, like 1N-4007 as 1N4007. Only between
-- letters: 14W must not find 1/4W. The other search functions call this one,
-- so the indexes are built again.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION search_words(body TEXT) RETURNS TEXT
LANGUAGE sql IMMUTABLE PARALLEL SAFE
RETURN regexp_replace(body, '[!-/:-@\[-`{-~]+', ' ', 'g')
    || coalesce((SELECT ' ' || string_agg(translate(r.code[1], '-/', ''), ' ')
                 FROM regexp_matches(body, '([A-Za-z0-9]*[A-Za-z][A-Za-z0-9]*(?:-[A-Za-z0-9]+)+|\m[A-Za-z]+(?:/[A-Za-z]+)+\M)', 'g') AS r(code)), '');
-- +goose StatementEnd

REINDEX INDEX workshops_search_idx;
REINDEX INDEX assets_search_idx;
REINDEX INDEX asset_log_entries_search_idx;
REINDEX INDEX comments_search_idx;
REINDEX INDEX posts_search_idx;
REINDEX INDEX profiles_search_idx;

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION search_words(body TEXT) RETURNS TEXT
LANGUAGE sql IMMUTABLE PARALLEL SAFE
RETURN regexp_replace(body, '[!-/:-@\[-`{-~]+', ' ', 'g')
    || coalesce((SELECT ' ' || string_agg(replace(r.code[1], '-', ''), ' ')
                 FROM regexp_matches(body, '([A-Za-z0-9]*[A-Za-z][A-Za-z0-9]*(?:-[A-Za-z0-9]+)+)', 'g') AS r(code)), '');
-- +goose StatementEnd

REINDEX INDEX workshops_search_idx;
REINDEX INDEX assets_search_idx;
REINDEX INDEX asset_log_entries_search_idx;
REINDEX INDEX comments_search_idx;
REINDEX INDEX posts_search_idx;
REINDEX INDEX profiles_search_idx;
