-- +goose Up
-- How a repair ended, and when work was really done.

-- ---- outcome: "done" says the work is over, not that it worked ----------------------------
-- NULL on a repair that is done: not recorded (never guessed). Only
-- 'fixed' counts as a repair fixed (model pages, profiles, the summary email).
ALTER TABLE assets
    ADD COLUMN outcome TEXT CHECK (outcome IN ('fixed', 'partly_fixed', 'not_repairable', 'returned_unrepaired')),
    -- Why it was not (fully) fixed: no spare part, not worth it...
    ADD COLUMN outcome_reason TEXT NOT NULL DEFAULT '' CHECK (char_length(outcome_reason) <= 1000),
    -- The repair in three lines, for whoever has the same fault.
    ADD COLUMN symptom TEXT NOT NULL DEFAULT '' CHECK (char_length(symptom) <= 1000),
    ADD COLUMN cause   TEXT NOT NULL DEFAULT '' CHECK (char_length(cause) <= 1000),
    ADD COLUMN fix     TEXT NOT NULL DEFAULT '' CHECK (char_length(fix) <= 1000),
    ADD CONSTRAINT outcome_when_done CHECK (outcome IS NULL OR (kind = 'device' AND status = 'done')),
    ADD CONSTRAINT summary_only_for_devices CHECK (kind = 'device' OR (outcome_reason = '' AND symptom = '' AND cause = '' AND fix = ''));

-- A repair taken up again has not ended: its outcome goes (the three lines stay).
-- +goose StatementBegin
CREATE FUNCTION outcome_follows_status() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.status IS DISTINCT FROM 'done' THEN
        NEW.outcome := NULL;
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER outcome_follows_status BEFORE UPDATE OF status ON assets FOR EACH ROW EXECUTE FUNCTION outcome_follows_status();

-- The three lines are searched with the item's notes.
DROP INDEX assets_search_idx;
CREATE INDEX assets_search_idx ON assets USING GIN (asset_search_doc(name, brand, model, serial,
    notes || E'\n' || symptom || E'\n' || cause || E'\n' || fix)) WHERE kind <> 'part';

-- ---- logbook entries: when the work was done, a title, milestones -------------------------
-- worked_at is when the work was done (a restoration of 2019 written down
-- today); created_at stays when it was written. The logbook, the item's
-- status and the cost of the parts used follow worked_at.
ALTER TABLE asset_log_entries
    ADD COLUMN worked_at TIMESTAMPTZ,
    ADD COLUMN title TEXT NOT NULL DEFAULT '' CHECK (char_length(title) <= 120),
    ADD COLUMN milestone BOOLEAN NOT NULL DEFAULT false;
UPDATE asset_log_entries SET worked_at = created_at;
ALTER TABLE asset_log_entries ALTER COLUMN worked_at SET NOT NULL;
-- +goose StatementBegin
CREATE FUNCTION entry_worked_at() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.worked_at := coalesce(NEW.worked_at, NEW.created_at);
    RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER entry_worked_at BEFORE INSERT ON asset_log_entries FOR EACH ROW EXECUTE FUNCTION entry_worked_at();

DROP INDEX asset_log_entries_asset_idx;
CREATE INDEX asset_log_entries_asset_idx ON asset_log_entries (asset_id, worked_at DESC, id DESC);
DROP INDEX asset_log_entries_search_idx;
CREATE INDEX asset_log_entries_search_idx ON asset_log_entries USING GIN (html_search_doc(title || E'\n' || body));

-- The draft of an entry keeps them too.
ALTER TABLE log_drafts
    ADD COLUMN title TEXT NOT NULL DEFAULT '' CHECK (char_length(title) <= 120),
    ADD COLUMN worked_on DATE,
    ADD COLUMN milestone BOOLEAN NOT NULL DEFAULT false;

-- A long day at the bench is more than 5000 characters with its formatting.
ALTER TABLE asset_log_entries DROP CONSTRAINT asset_log_entries_body_check,
    ADD CONSTRAINT asset_log_entries_body_check CHECK (char_length(body) <= 20000);
ALTER TABLE log_drafts DROP CONSTRAINT log_drafts_body_check,
    ADD CONSTRAINT log_drafts_body_check CHECK (char_length(body) <= 20000);

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION '00061 cannot be rolled back: restore a backup'; END $$;
-- +goose StatementEnd
