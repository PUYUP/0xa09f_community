-- +goose Up
-- Who may see what, in one place. Every query that shows something to a
-- viewer (0: signed out) filters with these instead of spelling the rule out:
--   visible_workshops(viewer): public workshops, "a09f members" ones when
--                              signed in, and the viewer's own;
--   visible_contents(viewer):  content the viewer may see, by where it lives
--                              (posts on a profile, blocked people... are
--                              added here, once).
-- Used as  w.id IN (SELECT id FROM visible_workshops(@viewer))  and
--          c.id IN (SELECT id FROM visible_contents(@viewer)).
-- They return sets, not booleans: Postgres inlines SQL functions that return
-- tables into the query, and a set lets the planner work out the viewer's
-- workshops once (a boolean per row ran the rule row by row: up to hundreds
-- of times slower, measured). So: plain SQL, STABLE, no SET. Tables are
-- found on the search_path, as in every query. "Public only" (sitemaps,
-- search engines) is another rule and stays w.visibility = 'public'.

-- +goose StatementBegin
CREATE FUNCTION visible_workshops(viewer BIGINT) RETURNS TABLE (id BIGINT) LANGUAGE sql STABLE AS $$
    SELECT w.id FROM workshops w
    WHERE w.visibility = 'public'
       OR (viewer <> 0 AND w.visibility = 'members')
       OR w.id IN (SELECT m.workshop_id FROM workshop_members m WHERE m.user_id = viewer)
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION visible_contents(viewer BIGINT) RETURNS TABLE (id BIGINT) LANGUAGE sql STABLE AS $$
    SELECT ct.id FROM contents ct
    WHERE ct.workshop_id IN (SELECT v.id FROM visible_workshops(viewer) v)
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION visible_contents(BIGINT);
DROP FUNCTION visible_workshops(BIGINT);
