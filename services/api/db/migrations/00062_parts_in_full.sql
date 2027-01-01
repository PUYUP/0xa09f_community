-- +goose Up
-- Parts in full: quantities that are not whole numbers (3.5 L of oil, 1.5 m of
-- wire), what a part is and where it lies, and what was taken out and what was
-- fitted, which visitors may see.

-- ---- quantities in thousandths --------------------------------------------------------
ALTER TABLE assets ALTER COLUMN quantity TYPE NUMERIC(12, 3);
ALTER TABLE stock_movements ALTER COLUMN delta TYPE NUMERIC(12, 3);
ALTER TABLE asset_bom DROP CONSTRAINT asset_bom_quantity_check, ALTER COLUMN quantity TYPE NUMERIC(12, 3),
    ADD CONSTRAINT asset_bom_quantity_check CHECK (quantity > 0 AND quantity <= 100000);
ALTER TABLE asset_log_needed DROP CONSTRAINT asset_log_needed_quantity_check, ALTER COLUMN quantity TYPE NUMERIC(12, 3),
    ADD CONSTRAINT asset_log_needed_quantity_check CHECK (quantity > 0 AND quantity <= 100000);
ALTER TABLE invoice_lines DROP CONSTRAINT invoice_lines_quantity_check, ALTER COLUMN quantity TYPE NUMERIC(12, 3),
    ADD CONSTRAINT invoice_lines_quantity_check CHECK (quantity > 0 AND quantity <= 10000),
    -- What the quantity counts: 2.5 h of work, 3.5 L of oil ('': just a number).
    ADD COLUMN unit TEXT NOT NULL DEFAULT '' CHECK (char_length(unit) <= 10);

DROP FUNCTION stock_use_cost(BIGINT, TIMESTAMPTZ, BIGINT, INT);
-- As in 00054, for quantities that are not whole numbers.
-- +goose StatementBegin
CREATE FUNCTION stock_use_cost(part BIGINT, used_at TIMESTAMPTZ, movement BIGINT, pieces NUMERIC)
RETURNS TABLE (cost BIGINT, currency TEXT) LANGUAGE sql STABLE AS $$
    WITH bought AS (
        SELECT b.id, b.created_at, b.delta, b.cost, b.currency, (b.created_at, b.id) < (used_at, movement) AS before
        FROM stock_movements b WHERE b.asset_id = part AND b.cost IS NOT NULL
    ), ref AS (
        (SELECT * FROM bought WHERE before ORDER BY created_at DESC, id DESC LIMIT 1)
        UNION ALL
        (SELECT * FROM bought WHERE NOT before ORDER BY created_at, id LIMIT 1)
        ORDER BY before DESC LIMIT 1
    )
    SELECT round(pieces * sum(b.cost) / sum(b.delta))::bigint, r.currency
    FROM ref r JOIN bought b ON b.currency = r.currency AND b.before = r.before AND (r.before OR b.id = r.id)
    GROUP BY r.currency
$$;
-- +goose StatementEnd

-- ---- what a part is -------------------------------------------------------------------
-- unit: what its stock counts. Codes as in internal/qty.
CREATE FUNCTION part_unit(u TEXT) RETURNS BOOLEAN LANGUAGE sql IMMUTABLE AS $$
    SELECT u IN ('pcs', 'set', 'pair', 'roll', 'sheet', 'box', 'tube', 'can', 'mm', 'cm', 'm', 'in', 'ft', 'm2', 'ft2',
                 'mL', 'L', 'floz', 'qt', 'gal', 'g', 'kg', 'oz', 'lb')
$$;
-- origin: where a part comes from, for what it says about a restoration.
CREATE FUNCTION part_origin(o TEXT) RETURNS BOOLEAN LANGUAGE sql IMMUTABLE AS $$
    SELECT o IN ('new', 'nos', 'reproduction', 'used', 'donor', 'refurbished')
$$;
ALTER TABLE assets
    ADD COLUMN unit TEXT NOT NULL DEFAULT 'pcs' CHECK (part_unit(unit)),
    ADD COLUMN part_number TEXT NOT NULL DEFAULT '' CHECK (char_length(part_number) <= 80),
    ADD COLUMN spec        TEXT NOT NULL DEFAULT '' CHECK (char_length(spec) <= 300),        -- 47 uF 450 V 105 C
    ADD COLUMN equivalents TEXT NOT NULL DEFAULT '' CHECK (char_length(equivalents) <= 300), -- other numbers that fit
    ADD COLUMN location    TEXT NOT NULL DEFAULT '' CHECK (char_length(location) <= 120),    -- drawer B3
    ADD COLUMN min_stock   NUMERIC(12, 3) CHECK (min_stock > 0 AND min_stock <= 1000000),    -- fewer: on the shopping list
    ADD COLUMN origin      TEXT CHECK (part_origin(origin)),
    ADD CONSTRAINT part_details_only_for_parts CHECK (kind = 'part' OR
        (unit = 'pcs' AND part_number = '' AND spec = '' AND equivalents = '' AND location = '' AND min_stock IS NULL AND origin IS NULL));

-- ---- what was taken out and what was fitted -------------------------------------------
-- One line per place: "C12, C13", "front left". A part from the stock
-- (part_id; the stock itself moves through stock_movements, one movement per
-- part and entry), or one that never was in it (only its name).
CREATE TABLE asset_log_parts (
    id          BIGSERIAL PRIMARY KEY,
    entry_id    BIGINT NOT NULL REFERENCES asset_log_entries (id) ON DELETE CASCADE,
    asset_id    BIGINT NOT NULL,                                      -- the item
    field       TEXT NOT NULL,
    part_id     BIGINT REFERENCES assets (id) ON DELETE SET NULL,     -- from the stock
    name        TEXT NOT NULL DEFAULT '' CHECK (char_length(name) <= 120),
    part_number TEXT NOT NULL DEFAULT '' CHECK (char_length(part_number) <= 80),
    quantity    NUMERIC(12, 3) NOT NULL CHECK (quantity > 0 AND quantity <= 10000),
    unit        TEXT NOT NULL DEFAULT 'pcs' CHECK (part_unit(unit)),
    place       TEXT NOT NULL DEFAULT '' CHECK (char_length(place) <= 200),
    removed     TEXT NOT NULL DEFAULT '' CHECK (char_length(removed) <= 200),
    origin      TEXT CHECK (part_origin(origin)),
    CONSTRAINT log_part_says_something CHECK (name <> '' OR removed <> ''),
    CONSTRAINT asset_log_parts_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE INDEX asset_log_parts_entry_idx ON asset_log_parts (entry_id, id);
CREATE INDEX asset_log_parts_asset_idx ON asset_log_parts (asset_id, field);
CREATE INDEX asset_log_parts_part_idx ON asset_log_parts (part_id) WHERE part_id IS NOT NULL;
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON asset_log_parts FOR EACH ROW EXECUTE FUNCTION field_from_item();
CREATE TRIGGER fields_go_together BEFORE INSERT OR UPDATE OF asset_id, part_id ON asset_log_parts FOR EACH ROW
    WHEN (NEW.part_id IS NOT NULL) EXECUTE FUNCTION fields_go_together('asset_id', 'part_id');

-- As in 00060, with the parts fitted.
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

-- A part deleted from the stock keeps its last name where it was fitted.
-- +goose StatementBegin
CREATE FUNCTION fitted_part_gone() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE asset_log_parts SET name = OLD.name, part_number = OLD.part_number WHERE part_id = OLD.id;
    RETURN OLD;
END $$;
-- +goose StatementEnd
ALTER FUNCTION fitted_part_gone() SET search_path FROM CURRENT;
CREATE TRIGGER fitted_part_gone BEFORE DELETE ON assets FOR EACH ROW WHEN (OLD.kind = 'part') EXECUTE FUNCTION fitted_part_gone();

-- ---- what visitors see ------------------------------------------------------------------
-- Name, number, quantity, place, what came out: never the stock, prices or
-- shops. Until now parts were for the workshop's people only, so workshops
-- that exist keep them hidden until an owner shows them.
ALTER TABLE workshops ADD COLUMN show_parts BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE workshops ALTER COLUMN show_parts SET DEFAULT true;

-- An entry is found by the parts in it, where visitors may see them.
ALTER TABLE asset_log_entries ADD COLUMN parts_text TEXT NOT NULL DEFAULT '';
-- +goose StatementBegin
CREATE FUNCTION entry_parts_text(entry BIGINT) RETURNS TEXT LANGUAGE sql STABLE AS $$
    SELECT coalesce(string_agg(concat_ws(' ', nullif(l.place, ''), nullif(l.removed, ''), nullif(l.name, ''), nullif(l.part_number, '')), E'\n' ORDER BY l.id), '')
    FROM asset_log_parts l JOIN assets i ON i.id = l.asset_id JOIN workshops w ON w.id = i.workshop_id
    WHERE l.entry_id = entry AND w.show_parts
$$;
CREATE FUNCTION log_parts_searched() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE asset_log_entries SET parts_text = entry_parts_text(id)
    WHERE id IN (coalesce(NEW.entry_id, OLD.entry_id), coalesce(OLD.entry_id, NEW.entry_id)) AND parts_text <> entry_parts_text(id);
    RETURN NULL;
END $$;
CREATE FUNCTION workshop_parts_shown() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE asset_log_entries e SET parts_text = entry_parts_text(e.id)
    FROM assets i WHERE i.id = e.asset_id AND i.workshop_id = NEW.id AND EXISTS (SELECT 1 FROM asset_log_parts l WHERE l.entry_id = e.id);
    RETURN NULL;
END $$;
-- +goose StatementEnd
ALTER FUNCTION entry_parts_text(BIGINT) SET search_path FROM CURRENT;
ALTER FUNCTION log_parts_searched() SET search_path FROM CURRENT;
ALTER FUNCTION workshop_parts_shown() SET search_path FROM CURRENT;
CREATE TRIGGER log_parts_searched AFTER INSERT OR UPDATE OR DELETE ON asset_log_parts FOR EACH ROW EXECUTE FUNCTION log_parts_searched();
CREATE TRIGGER workshop_parts_shown AFTER UPDATE OF show_parts ON workshops FOR EACH ROW WHEN (OLD.show_parts <> NEW.show_parts) EXECUTE FUNCTION workshop_parts_shown();

DROP INDEX asset_log_entries_search_idx;
CREATE INDEX asset_log_entries_search_idx ON asset_log_entries USING GIN (html_search_doc(title || E'\n' || body || E'\n' || parts_text));

-- The parts entries took from the stock until now: one line each, no place.
INSERT INTO asset_log_parts (entry_id, asset_id, part_id, name, quantity, unit)
SELECT m.log_entry_id, e.asset_id, m.asset_id, p.name, least(sum(-m.delta), 10000), 'pcs'
FROM stock_movements m JOIN asset_log_entries e ON e.id = m.log_entry_id JOIN assets p ON p.id = m.asset_id
GROUP BY m.log_entry_id, e.asset_id, m.asset_id, p.name HAVING sum(-m.delta) > 0
ORDER BY m.log_entry_id, min(m.id);

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION '00062 cannot be rolled back: restore a backup'; END $$;
-- +goose StatementEnd
