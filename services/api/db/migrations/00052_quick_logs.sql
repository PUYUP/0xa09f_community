-- Quick logs: a logbook entry started before choosing what it is about.
-- A draft now belongs to a workshop and, once assigned, to one of its items:
-- written and photographed at the bench, filed under its repair or project
-- later (by its author or anyone in the workshop who may write).
--
-- A draft with no item (asset_id NULL) is a quick log of workshop_id. Like
-- all content it outlives a deleted workshop (SET NULL, see rules_test.go):
-- it stays its author's, to discard.

-- +goose Up
ALTER TABLE log_drafts ADD COLUMN workshop_id BIGINT REFERENCES workshops(id) ON DELETE SET NULL;
UPDATE log_drafts d SET workshop_id = a.workshop_id FROM assets a WHERE a.id = d.asset_id;
ALTER TABLE log_drafts ALTER COLUMN asset_id DROP NOT NULL;
CREATE INDEX log_drafts_unassigned_idx ON log_drafts (workshop_id, updated_at DESC) WHERE asset_id IS NULL;
CREATE INDEX log_drafts_workshop_author_idx ON log_drafts (workshop_id, author_id);

-- +goose Down
DELETE FROM log_drafts WHERE asset_id IS NULL;
DROP INDEX log_drafts_workshop_author_idx;
DROP INDEX log_drafts_unassigned_idx;
ALTER TABLE log_drafts ALTER COLUMN asset_id SET NOT NULL;
ALTER TABLE log_drafts DROP COLUMN workshop_id;
