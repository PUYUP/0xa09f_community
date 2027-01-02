-- +goose Up

-- A workshop whose story is made up, to show what a09f keeps. It says so, its
-- values are in no model page (those add up real work), and search engines do
-- not list it. Set by who runs a09f: scripts/seed_demo_garage.py, or Admin.
ALTER TABLE workshops ADD COLUMN demo BOOLEAN NOT NULL DEFAULT false;

-- The items whose page search engines may list: in a public workshop, for
-- anyone to see, and with something to read on it. A name alone is a page that
-- helps nobody, and many of those hold back the good ones. The pages' robots
-- tags and the sitemaps both ask this view.
CREATE VIEW findable_items AS
SELECT a.id, a.kind, a.updated_at, w.slug AS workshop_slug
FROM assets a JOIN workshops w ON w.id = a.workshop_id
WHERE w.visibility = 'public' AND NOT w.demo AND NOT a.people_only AND a.kind <> 'part'
  AND (char_length(a.notes || a.symptom || a.cause || a.fix) >= 80
       OR EXISTS (SELECT 1 FROM media m WHERE m.content_id = a.content_id AND m.role = 'photo')
       OR EXISTS (SELECT 1 FROM reading_sheets r WHERE r.asset_id = a.id)
       OR EXISTS (SELECT 1 FROM asset_log_entries e WHERE e.asset_id = a.id
                  AND (char_length(regexp_replace(e.body, '<[^>]*>', '', 'g')) >= 80
                       OR EXISTS (SELECT 1 FROM media m WHERE m.content_id = e.content_id AND m.role = 'photo'))));

-- +goose Down
DROP VIEW findable_items;
ALTER TABLE workshops DROP COLUMN demo;
