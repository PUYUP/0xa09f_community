-- +goose Up
-- Model pages that say what usually goes wrong, and brands to browse them by.

-- A link to a manual on a public website may be shown to visitors, and on the
-- page of the item's model. Files never are: a manual is often someone else's
-- copyright.
ALTER TABLE media
    ADD COLUMN public BOOLEAN NOT NULL DEFAULT false,
    ADD CONSTRAINT public_links_only CHECK (NOT public OR (role = 'document' AND url IS NOT NULL));

-- How a brand or model is spelled across workshops is put to the vote: with
-- mode(), the most used spelling wins, and on a tie the better looking one
-- ("Philips", not "PHILIPS" or "philips"; "CD610", not "cd610"). The first
-- character is taken off again: substr(mode() WITHIN GROUP (ORDER BY brand_vote(brand)), 2).
CREATE FUNCTION brand_vote(b TEXT) RETURNS TEXT LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE WHEN b <> upper(b) AND b <> lower(b) THEN '0' ELSE '1' END || b
$$;
CREATE FUNCTION model_vote(m TEXT) RETURNS TEXT LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE WHEN m <> lower(m) THEN '0' ELSE '1' END || m
$$;

-- +goose Down
DROP FUNCTION model_vote(TEXT);
DROP FUNCTION brand_vote(TEXT);
ALTER TABLE media DROP CONSTRAINT public_links_only, DROP COLUMN public;
