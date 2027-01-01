-- +goose Up
-- What was measured and what was checked on an item, kept in order instead of
-- lost in the text of an entry.
--
-- A sheet of readings has a line per thing measured (by tube, channel, test
-- point, cylinder), with its limits and two values: before the work and after.
-- A checklist is gone through once; finishing it writes what it found into the
-- logbook and closes it. Both are read by whoever sees the item.

CREATE TABLE reading_sheets (
    id         BIGSERIAL PRIMARY KEY,
    asset_id   BIGINT NOT NULL,
    field      TEXT NOT NULL,
    job_id     BIGINT,
    tool_id    BIGINT REFERENCES assets (id) ON DELETE SET NULL, -- what it was measured with
    name       TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    note       TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 2000),
    before_on  DATE,
    after_on   DATE,
    version    INT NOT NULL DEFAULT 1, -- a sheet is saved as a whole: two people at once are told
    created_by BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT reading_sheets_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE,
    CONSTRAINT reading_sheets_job_fkey FOREIGN KEY (job_id, asset_id) REFERENCES item_jobs (id, asset_id) ON DELETE SET NULL (job_id)
);
CREATE INDEX reading_sheets_asset_idx ON reading_sheets (asset_id, id);
CREATE INDEX reading_sheets_tool_idx ON reading_sheets (tool_id) WHERE tool_id IS NOT NULL;
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON reading_sheets FOR EACH ROW EXECUTE FUNCTION field_from_item();
CREATE TRIGGER fields_go_together BEFORE INSERT OR UPDATE OF asset_id, tool_id ON reading_sheets FOR EACH ROW
    WHEN (NEW.tool_id IS NOT NULL) EXECUTE FUNCTION fields_go_together('asset_id', 'tool_id');

-- Values are kept as written ("OL", "12.4", "no signal"); those that are plain
-- numbers also as numbers, to compare with the limits and across items.
CREATE TABLE reading_rows (
    id           BIGSERIAL PRIMARY KEY,
    sheet_id     BIGINT NOT NULL REFERENCES reading_sheets (id) ON DELETE CASCADE,
    position     INT NOT NULL,
    place        TEXT NOT NULL DEFAULT '' CHECK (char_length(place) <= 60),
    label        TEXT NOT NULL CHECK (char_length(label) BETWEEN 1 AND 120),
    unit         TEXT NOT NULL DEFAULT '' CHECK (char_length(unit) <= 20),
    min          DOUBLE PRECISION,
    max          DOUBLE PRECISION,
    expected     TEXT NOT NULL DEFAULT '' CHECK (char_length(expected) <= 120),
    before       TEXT NOT NULL DEFAULT '' CHECK (char_length(before) <= 40),
    after        TEXT NOT NULL DEFAULT '' CHECK (char_length(after) <= 40),
    before_value DOUBLE PRECISION GENERATED ALWAYS AS (CASE WHEN before ~ '^[+-]?[0-9]{1,12}([.,][0-9]{1,9})?$' THEN replace(before, ',', '.')::double precision END) STORED,
    after_value  DOUBLE PRECISION GENERATED ALWAYS AS (CASE WHEN after ~ '^[+-]?[0-9]{1,12}([.,][0-9]{1,9})?$' THEN replace(after, ',', '.')::double precision END) STORED,
    reference    TEXT NOT NULL DEFAULT '' CHECK (char_length(reference) <= 200), -- where the limits come from
    note         TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 300),
    CONSTRAINT reading_limits CHECK (min IS NULL OR max IS NULL OR min <= max)
);
CREATE INDEX reading_rows_sheet_idx ON reading_rows (sheet_id, position, id);

CREATE TABLE checklists (
    id           BIGSERIAL PRIMARY KEY,
    asset_id     BIGINT NOT NULL,
    field        TEXT NOT NULL,
    job_id       BIGINT,
    name         TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    note         TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 2000),
    version      INT NOT NULL DEFAULT 1,
    finished_at  TIMESTAMPTZ,
    finished_by  BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    log_entry_id BIGINT REFERENCES asset_log_entries (id) ON DELETE SET NULL, -- what it found, in the logbook
    created_by   BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT checklists_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE,
    CONSTRAINT checklists_job_fkey FOREIGN KEY (job_id, asset_id) REFERENCES item_jobs (id, asset_id) ON DELETE SET NULL (job_id)
);
CREATE INDEX checklists_asset_idx ON checklists (asset_id, id);
CREATE INDEX checklists_log_entry_idx ON checklists (log_entry_id) WHERE log_entry_id IS NOT NULL;
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON checklists FOR EACH ROW EXECUTE FUNCTION field_from_item();

CREATE TABLE checklist_items (
    id           BIGSERIAL PRIMARY KEY,
    checklist_id BIGINT NOT NULL REFERENCES checklists (id) ON DELETE CASCADE,
    position     INT NOT NULL,
    section      TEXT NOT NULL DEFAULT '' CHECK (char_length(section) <= 60),
    text         TEXT NOT NULL CHECK (char_length(text) BETWEEN 1 AND 200),
    result       TEXT NOT NULL DEFAULT '' CHECK (result IN ('', 'pass', 'fail', 'na')), -- '': not checked yet
    value        TEXT NOT NULL DEFAULT '' CHECK (char_length(value) <= 60),
    note         TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 300)
);
CREATE INDEX checklist_items_list_idx ON checklist_items (checklist_id, position, id);

-- A tool a sheet was measured with counts as used with that item.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION item_field_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM (
            SELECT CASE WHEN b.asset_id = NEW.id THEN b.part_id ELSE b.asset_id END AS other FROM asset_bom b WHERE NEW.id IN (b.asset_id, b.part_id)
            UNION ALL
            SELECT CASE WHEN n.asset_id = NEW.id THEN n.part_id ELSE n.asset_id END FROM asset_log_needed n WHERE NEW.id IN (n.asset_id, n.part_id)
            UNION ALL
            SELECT CASE WHEN t.asset_id = NEW.id THEN t.tool_id ELSE t.asset_id END FROM asset_log_tools t WHERE NEW.id IN (t.asset_id, t.tool_id)
            UNION ALL
            SELECT CASE WHEN l.asset_id = NEW.id THEN l.part_id ELSE l.asset_id END FROM asset_log_parts l WHERE NEW.id IN (l.asset_id, l.part_id)
            UNION ALL
            SELECT CASE WHEN r.asset_id = NEW.id THEN r.tool_id ELSE r.asset_id END FROM reading_sheets r WHERE r.tool_id IS NOT NULL AND NEW.id IN (r.asset_id, r.tool_id)
            UNION ALL
            SELECT CASE WHEN m.device_id = NEW.id THEN m.asset_id ELSE m.device_id END FROM stock_movements m WHERE m.device_id = NEW.id OR (m.asset_id = NEW.id AND m.device_id IS NOT NULL)
        ) u JOIN assets o ON o.id = u.other
        WHERE NOT fields_match(o.field, NEW.field)
    ) THEN
        RAISE EXCEPTION 'used with items that are not marked %', NEW.field
            USING ERRCODE = 'check_violation', CONSTRAINT = 'fields_go_together';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
ALTER FUNCTION item_field_change() SET search_path FROM CURRENT;

-- +goose Down
DROP TABLE checklist_items;
DROP TABLE checklists;
DROP TABLE reading_rows;
DROP TABLE reading_sheets;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION item_field_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM (
            SELECT CASE WHEN b.asset_id = NEW.id THEN b.part_id ELSE b.asset_id END AS other FROM asset_bom b WHERE NEW.id IN (b.asset_id, b.part_id)
            UNION ALL
            SELECT CASE WHEN n.asset_id = NEW.id THEN n.part_id ELSE n.asset_id END FROM asset_log_needed n WHERE NEW.id IN (n.asset_id, n.part_id)
            UNION ALL
            SELECT CASE WHEN t.asset_id = NEW.id THEN t.tool_id ELSE t.asset_id END FROM asset_log_tools t WHERE NEW.id IN (t.asset_id, t.tool_id)
            UNION ALL
            SELECT CASE WHEN l.asset_id = NEW.id THEN l.part_id ELSE l.asset_id END FROM asset_log_parts l WHERE NEW.id IN (l.asset_id, l.part_id)
            UNION ALL
            SELECT CASE WHEN m.device_id = NEW.id THEN m.asset_id ELSE m.device_id END FROM stock_movements m WHERE m.device_id = NEW.id OR (m.asset_id = NEW.id AND m.device_id IS NOT NULL)
        ) u JOIN assets o ON o.id = u.other
        WHERE NOT fields_match(o.field, NEW.field)
    ) THEN
        RAISE EXCEPTION 'used with items that are not marked %', NEW.field
            USING ERRCODE = 'check_violation', CONSTRAINT = 'fields_go_together';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
ALTER FUNCTION item_field_change() SET search_path FROM CURRENT;
