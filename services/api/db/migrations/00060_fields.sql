-- +goose Up
-- Two fields of work, kept apart: electronics and vehicles (classic cars and
-- motorcycles). Every item is marked with the one it belongs to, and
-- everything that hangs on an item carries the same mark:
--
--   * a repair or project is one or the other, never both;
--   * a tool or part is one of them, or 'both' (a multimeter, an M6 bolt);
--   * what hangs on an item (its entries, help, parts needed, ...) takes the
--     item's mark by itself (field_from_item) and cannot differ from it: the
--     foreign key is (asset_id, field);
--   * a part or tool of one field is never used on an item of the other
--     (fields_go_together).
--
-- rules_test.go fails when a new table hangs on an item without the mark.
-- There is no default: whoever adds an item says what it is for. Everything
-- recorded until now is electronics.

ALTER TABLE assets ADD COLUMN field TEXT NOT NULL DEFAULT 'electronics';
ALTER TABLE assets ALTER COLUMN field DROP DEFAULT;
ALTER TABLE assets
    ADD CONSTRAINT field_by_kind CHECK (field IN ('electronics', 'vehicle') OR (field = 'both' AND kind IN ('tool', 'part'))),
    -- A breadboard is for circuits.
    ADD CONSTRAINT breadboard_is_electronics CHECK (status IS DISTINCT FROM 'breadboard' OR field = 'electronics'),
    ADD CONSTRAINT assets_id_field_key UNIQUE (id, field);

-- What a workshop works on: an electronics workshop sees nothing of vehicles.
ALTER TABLE workshops ADD COLUMN fields TEXT[] NOT NULL DEFAULT '{electronics}'
    CONSTRAINT workshops_fields_check CHECK (fields IN ('{electronics}', '{vehicle}', '{electronics,vehicle}'));

-- ---- what hangs on an item carries its mark --------------------------------------------

-- +goose StatementBegin
CREATE FUNCTION field_from_item() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.asset_id IS NOT NULL THEN
        SELECT a.field INTO NEW.field FROM assets a WHERE a.id = NEW.asset_id;
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
ALTER FUNCTION field_from_item() SET search_path FROM CURRENT;

ALTER TABLE asset_log_entries ADD COLUMN field TEXT NOT NULL DEFAULT 'electronics';
ALTER TABLE asset_log_entries ALTER COLUMN field DROP DEFAULT;
ALTER TABLE asset_log_entries DROP CONSTRAINT asset_log_entries_asset_id_fkey,
    ADD CONSTRAINT asset_log_entries_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE,
    ADD CONSTRAINT breadboard_is_electronics CHECK (status IS DISTINCT FROM 'breadboard' OR field = 'electronics');

ALTER TABLE asset_units ADD COLUMN field TEXT NOT NULL DEFAULT 'electronics';
ALTER TABLE asset_units ALTER COLUMN field DROP DEFAULT;
ALTER TABLE asset_units DROP CONSTRAINT asset_units_asset_id_fkey,
    ADD CONSTRAINT asset_units_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE asset_bom ADD COLUMN field TEXT NOT NULL DEFAULT 'electronics';
ALTER TABLE asset_bom ALTER COLUMN field DROP DEFAULT;
ALTER TABLE asset_bom DROP CONSTRAINT asset_bom_asset_id_fkey,
    ADD CONSTRAINT asset_bom_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE asset_log_needed ADD COLUMN field TEXT NOT NULL DEFAULT 'electronics';
ALTER TABLE asset_log_needed ALTER COLUMN field DROP DEFAULT;
ALTER TABLE asset_log_needed DROP CONSTRAINT asset_log_needed_asset_id_fkey,
    ADD CONSTRAINT asset_log_needed_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE asset_log_tools ADD COLUMN field TEXT NOT NULL DEFAULT 'electronics';
ALTER TABLE asset_log_tools ALTER COLUMN field DROP DEFAULT;
ALTER TABLE asset_log_tools DROP CONSTRAINT asset_log_tools_asset_id_fkey,
    ADD CONSTRAINT asset_log_tools_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE help_requests ADD COLUMN field TEXT NOT NULL DEFAULT 'electronics';
ALTER TABLE help_requests ALTER COLUMN field DROP DEFAULT;
ALTER TABLE help_requests DROP CONSTRAINT help_requests_asset_id_fkey,
    ADD CONSTRAINT help_requests_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE stock_movements ADD COLUMN field TEXT NOT NULL DEFAULT 'electronics';
ALTER TABLE stock_movements ALTER COLUMN field DROP DEFAULT;
ALTER TABLE stock_movements DROP CONSTRAINT stock_movements_asset_id_fkey,
    ADD CONSTRAINT stock_movements_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE;

-- A quick log not assigned to an item yet has no mark; it gets the item's.
ALTER TABLE log_drafts ADD COLUMN field TEXT;
UPDATE log_drafts SET field = 'electronics' WHERE asset_id IS NOT NULL;
ALTER TABLE log_drafts DROP CONSTRAINT log_drafts_asset_id_fkey,
    ADD CONSTRAINT log_drafts_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE,
    ADD CONSTRAINT log_drafts_marked CHECK (asset_id IS NULL OR field IS NOT NULL);

-- An invoice stays when its repair is deleted, and keeps the mark.
ALTER TABLE invoices ADD COLUMN field TEXT NOT NULL DEFAULT 'electronics' CHECK (field IN ('electronics', 'vehicle'));
ALTER TABLE invoices ALTER COLUMN field DROP DEFAULT;
ALTER TABLE invoices DROP CONSTRAINT invoices_asset_id_fkey,
    ADD CONSTRAINT invoices_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE SET NULL (asset_id);

CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON asset_log_entries FOR EACH ROW EXECUTE FUNCTION field_from_item();
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON asset_units FOR EACH ROW EXECUTE FUNCTION field_from_item();
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON asset_bom FOR EACH ROW EXECUTE FUNCTION field_from_item();
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON asset_log_needed FOR EACH ROW EXECUTE FUNCTION field_from_item();
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON asset_log_tools FOR EACH ROW EXECUTE FUNCTION field_from_item();
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON help_requests FOR EACH ROW EXECUTE FUNCTION field_from_item();
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON stock_movements FOR EACH ROW EXECUTE FUNCTION field_from_item();
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON log_drafts FOR EACH ROW EXECUTE FUNCTION field_from_item();
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON invoices FOR EACH ROW EXECUTE FUNCTION field_from_item();

-- ---- parts and tools are used in their own field ----------------------------------------

-- The same field, or one of the two is for both.
CREATE FUNCTION fields_match(a TEXT, b TEXT) RETURNS BOOLEAN LANGUAGE sql IMMUTABLE AS $$ SELECT a = b OR a = 'both' OR b = 'both' $$;

-- fields_go_together(the item's column, the part's or tool's column)
-- +goose StatementBegin
CREATE FUNCTION fields_go_together() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    item TEXT;
    used TEXT;
BEGIN
    SELECT a.field INTO item FROM assets a WHERE a.id = (to_jsonb(NEW) ->> TG_ARGV[0])::bigint;
    SELECT a.field INTO used FROM assets a WHERE a.id = (to_jsonb(NEW) ->> TG_ARGV[1])::bigint;
    IF NOT fields_match(item, used) THEN
        RAISE EXCEPTION 'marked % and used on an item marked %', used, item
            USING ERRCODE = 'check_violation', CONSTRAINT = 'fields_go_together';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
ALTER FUNCTION fields_go_together() SET search_path FROM CURRENT;
CREATE TRIGGER fields_go_together BEFORE INSERT OR UPDATE OF asset_id, part_id ON asset_bom FOR EACH ROW EXECUTE FUNCTION fields_go_together('asset_id', 'part_id');
CREATE TRIGGER fields_go_together BEFORE INSERT OR UPDATE OF asset_id, part_id ON asset_log_needed FOR EACH ROW EXECUTE FUNCTION fields_go_together('asset_id', 'part_id');
CREATE TRIGGER fields_go_together BEFORE INSERT OR UPDATE OF asset_id, tool_id ON asset_log_tools FOR EACH ROW EXECUTE FUNCTION fields_go_together('asset_id', 'tool_id');
CREATE TRIGGER fields_go_together BEFORE INSERT OR UPDATE OF device_id, asset_id ON stock_movements FOR EACH ROW
    WHEN (NEW.device_id IS NOT NULL) EXECUTE FUNCTION fields_go_together('device_id', 'asset_id');

-- Marking an item differently is refused while it is used with the other field.
-- +goose StatementBegin
CREATE FUNCTION item_field_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM (
            SELECT CASE WHEN b.asset_id = NEW.id THEN b.part_id ELSE b.asset_id END AS other FROM asset_bom b WHERE NEW.id IN (b.asset_id, b.part_id)
            UNION ALL
            SELECT CASE WHEN n.asset_id = NEW.id THEN n.part_id ELSE n.asset_id END FROM asset_log_needed n WHERE NEW.id IN (n.asset_id, n.part_id)
            UNION ALL
            SELECT CASE WHEN t.asset_id = NEW.id THEN t.tool_id ELSE t.asset_id END FROM asset_log_tools t WHERE NEW.id IN (t.asset_id, t.tool_id)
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
CREATE TRIGGER item_field_change BEFORE UPDATE OF field ON assets FOR EACH ROW WHEN (OLD.field <> NEW.field) EXECUTE FUNCTION item_field_change();

-- ---- content knows its field (for the Feed, Search and Tags) ----------------------------
-- NULL: of neither in particular (a post on a profile, or in a workshop that
-- does both); it shows whichever field is looked at.
ALTER TABLE contents ADD COLUMN field TEXT CHECK (field IN ('electronics', 'vehicle', 'both'));
UPDATE contents ct SET field = 'electronics' WHERE ct.kind IN ('item', 'entry') OR ct.workshop_id IS NOT NULL;
UPDATE contents ct SET field = 'electronics' FROM comments c JOIN threads t ON t.content_id = c.on_content_id
WHERE ct.id = c.content_id AND ct.field IS NULL AND t.asset_id IS NOT NULL;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION content_on_insert() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    ws BIGINT;
    part BOOLEAN;
    pub BOOLEAN;
    fld TEXT;
BEGIN
    IF NEW.content_id IS NOT NULL THEN
        RETURN NEW;
    END IF;
    IF TG_TABLE_NAME = 'assets' THEN
        INSERT INTO contents (kind, workshop_id, author_id, live, created_at, field)
        VALUES ('item', NEW.workshop_id, NEW.created_by, NEW.kind <> 'part', NEW.created_at, NEW.field)
        RETURNING id INTO NEW.content_id;
    ELSIF TG_TABLE_NAME = 'asset_log_entries' THEN
        SELECT a.workshop_id, a.kind = 'part', a.field INTO ws, part, fld FROM assets a WHERE a.id = NEW.asset_id;
        INSERT INTO contents (kind, workshop_id, author_id, live, created_at, field)
        VALUES ('entry', ws, NEW.created_by, NOT coalesce(part, false), NEW.created_at, fld)
        RETURNING id INTO NEW.content_id;
    ELSIF TG_TABLE_NAME = 'posts' THEN
        SELECT w.fields[1] INTO fld FROM workshops w WHERE w.id = NEW.workshop_id AND cardinality(w.fields) = 1;
        INSERT INTO contents (kind, workshop_id, author_id, public, created_at, field)
        VALUES ('post', NEW.workshop_id, NEW.author_id, NEW.workshop_id IS NULL, NEW.created_at, fld)
        RETURNING id INTO NEW.content_id;
    ELSE -- comments: where their thread lives
        SELECT t.workshop_id, t.public, t.field INTO ws, pub, fld FROM contents t WHERE t.id = NEW.on_content_id;
        INSERT INTO contents (kind, workshop_id, author_id, public, live, created_at, field)
        VALUES ('comment', ws, NEW.author_id, coalesce(pub, false), NEW.deleted_at IS NULL AND NEW.hidden_at IS NULL, NEW.created_at, fld)
        RETURNING id INTO NEW.content_id;
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION content_on_asset_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE contents SET workshop_id = NEW.workshop_id, live = NEW.kind <> 'part', field = NEW.field WHERE id = NEW.content_id;
    UPDATE contents c SET workshop_id = NEW.workshop_id, live = NEW.kind <> 'part', field = NEW.field
    FROM asset_log_entries e WHERE e.asset_id = NEW.id AND c.id = e.content_id;
    -- comments on it and on its entries
    UPDATE contents c SET workshop_id = NEW.workshop_id, field = NEW.field
    FROM comments m JOIN threads t ON t.content_id = m.on_content_id
    WHERE t.asset_id = NEW.id AND c.id = m.content_id;
    RETURN NULL;
END $$;
-- +goose StatementEnd
-- (replacing a function drops its settings)
ALTER FUNCTION content_on_insert() SET search_path FROM CURRENT;
ALTER FUNCTION content_on_asset_update() SET search_path FROM CURRENT;
DROP TRIGGER content_on_asset_update ON assets;
CREATE TRIGGER content_on_asset_update AFTER UPDATE OF workshop_id, kind, field ON assets
    FOR EACH ROW WHEN (OLD.workshop_id IS DISTINCT FROM NEW.workshop_id OR OLD.kind <> NEW.kind OR OLD.field <> NEW.field)
    EXECUTE FUNCTION content_on_asset_update();

-- What is of the field looked at ('' both fields): marked with it, for both,
-- or of neither in particular.
CREATE FUNCTION in_field(mark TEXT, wanted TEXT) RETURNS BOOLEAN LANGUAGE sql IMMUTABLE AS $$
    SELECT wanted = '' OR mark IS NULL OR mark = wanted OR mark = 'both'
$$;

-- Who may see what, in one field.
-- +goose StatementBegin
CREATE FUNCTION visible_contents(viewer BIGINT, wanted TEXT) RETURNS TABLE (id BIGINT) LANGUAGE sql STABLE AS $$
    SELECT ct.id FROM contents ct
    WHERE in_field(ct.field, wanted) AND (ct.public OR ct.workshop_id IN (SELECT v.id FROM visible_workshops(viewer) v))
$$;
-- +goose StatementEnd

-- ---- models: one page per field --------------------------------------------------------
DROP INDEX assets_model_idx;
CREATE INDEX assets_model_idx ON assets (brand_key, model_key, field)
    WHERE kind IN ('device', 'tool') AND brand_key <> '' AND model_key <> '';

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION '00060 cannot be rolled back: restore a backup'; END $$;
-- +goose StatementEnd
