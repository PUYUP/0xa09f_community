-- +goose Up
-- One place to write: the logbook form's Notes is the draft (saved as it
-- is typed). Working notes written line by line before this become lines of
-- their draft's text, each with its time (UTC: the writer's zone was not
-- kept), before what the draft already said. Notes with a photo stay: they
-- are the draft's photos (their text, their caption).
UPDATE log_drafts d SET body = left(
    (SELECT string_agg(to_char(n.created_at AT TIME ZONE 'UTC', 'HH24:MI') || ' ' || n.body, E'\n' ORDER BY n.created_at, n.id)
     FROM log_draft_notes n WHERE n.draft_id = d.id AND n.photo_key IS NULL AND n.body <> '')
    || CASE WHEN d.body <> '' THEN E'\n\n' || d.body ELSE '' END, 5000),
    updated_at = now()
WHERE EXISTS (SELECT 1 FROM log_draft_notes n WHERE n.draft_id = d.id AND n.photo_key IS NULL AND n.body <> '');
DELETE FROM log_draft_notes WHERE photo_key IS NULL;

-- +goose Down
-- The lines stay in the drafts' text (nothing to undo).
SELECT 1;
