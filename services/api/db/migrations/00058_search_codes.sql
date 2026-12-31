-- +goose Up
-- Codes are written with and without their hyphen: 1N-4007 is now also
-- indexed as 1N4007 (searchQuery() does the same with what is typed). Only
-- hyphens after a letter: 33V must not find 3.3V, nor 512V find 5-12V.
-- Workshops are found by their handle too, and snippets are split into the
-- words the search uses, so the 123 in TR-123 is marked.
-- RETURN binds the functions these call when they are created, so they work
-- with the empty search_path an index is built with.

DROP INDEX workshops_search_idx;
DROP INDEX assets_search_idx;
DROP INDEX asset_log_entries_search_idx;
DROP INDEX comments_search_idx;
DROP INDEX posts_search_idx;
DROP INDEX profiles_search_idx;
DROP FUNCTION workshop_search_doc(TEXT, TEXT);
DROP FUNCTION asset_search_doc(TEXT, TEXT, TEXT, TEXT, TEXT);
DROP FUNCTION profile_search_doc(TEXT, TEXT, TEXT);
DROP FUNCTION html_search_doc(TEXT);
DROP FUNCTION text_search_doc(TEXT);

-- +goose StatementBegin
CREATE FUNCTION search_words(body TEXT) RETURNS TEXT
LANGUAGE sql IMMUTABLE PARALLEL SAFE
RETURN regexp_replace(body, '[!-/:-@\[-`{-~]+', ' ', 'g')
    || coalesce((SELECT ' ' || string_agg(replace(r.code[1], '-', ''), ' ')
                 FROM regexp_matches(body, '([A-Za-z0-9]*[A-Za-z][A-Za-z0-9]*(?:-[A-Za-z0-9]+)+)', 'g') AS r(code)), '');
-- +goose StatementEnd

-- Plain text: notes, comments.
-- +goose StatementBegin
CREATE FUNCTION text_search_doc(body TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE
RETURN to_tsvector('english', search_words(body));
-- +goose StatementEnd

-- HTML: logbook entries, captions. Tags and entities (&amp;) are not words.
-- +goose StatementBegin
CREATE FUNCTION html_search_doc(body TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE
RETURN to_tsvector('english', search_words(regexp_replace(body, '</?[A-Za-z][^>]*>|&#?[A-Za-z0-9]+;', ' ', 'g')));
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION workshop_search_doc(name TEXT, slug TEXT, description TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE
RETURN setweight(to_tsvector('english', search_words(name || ' ' || slug)), 'A')
    || setweight(to_tsvector('english', search_words(description)), 'B');
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION asset_search_doc(name TEXT, brand TEXT, model TEXT, serial TEXT, notes TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE
RETURN setweight(to_tsvector('english', search_words(name)), 'A')
    || setweight(to_tsvector('english', search_words(brand || ' ' || model || ' ' || serial)), 'B')
    || setweight(to_tsvector('english', search_words(notes)), 'C');
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION profile_search_doc(handle TEXT, display_name TEXT, bio TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE
RETURN setweight(to_tsvector('simple', search_words(coalesce(handle, '') || ' ' || display_name)), 'A')
    || setweight(to_tsvector('english', search_words(bio)), 'C');
-- +goose StatementEnd

-- The part of a text that matches, marked with ⟦ and ⟧. A zero-width space
-- after punctuation makes ts_headline() see the same words as search_words();
-- it is taken out again. HTML loses its tags first.
-- +goose StatementBegin
CREATE FUNCTION search_snippet(body TEXT, q tsquery, max_words INT, min_words INT) RETURNS TEXT
LANGUAGE sql STABLE PARALLEL SAFE
RETURN replace(ts_headline('english',
        regexp_replace(regexp_replace(body, '</?[A-Za-z][^>]*>', ' ', 'g'), '([-+/._@])(?=[[:alnum:]])', E'\\1\u200B', 'g'), q,
        format('StartSel=⟦, StopSel=⟧, MaxWords=%s, MinWords=%s, MaxFragments=1', max_words, min_words)), E'\u200B', '');
-- +goose StatementEnd

CREATE INDEX workshops_search_idx ON workshops USING GIN (workshop_search_doc(name, slug, description));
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
DROP FUNCTION search_snippet(TEXT, tsquery, INT, INT);
DROP FUNCTION workshop_search_doc(TEXT, TEXT, TEXT);
DROP FUNCTION asset_search_doc(TEXT, TEXT, TEXT, TEXT, TEXT);
DROP FUNCTION profile_search_doc(TEXT, TEXT, TEXT);
DROP FUNCTION html_search_doc(TEXT);
DROP FUNCTION text_search_doc(TEXT);
DROP FUNCTION search_words(TEXT);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION text_search_doc(body TEXT) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT to_tsvector('english', regexp_replace(body, '[!-/:-@\[-`{-~]+', ' ', 'g'))
$$;
-- +goose StatementEnd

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
