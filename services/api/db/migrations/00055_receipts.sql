-- Receipts: one purchase of several parts, with the shop, the day, shipping
-- and the paper itself (photos, PDFs). Members only.
--
-- Its lines are the stock movements that put the parts in stock: a price is
-- kept in one place, and everything worked out from purchases (last and
-- average price, what a job cost) counts them like any other.
--
-- A receipt is the workshop's own bookkeeping: it goes with the workshop.
-- The parts stay, and keep what they cost.

-- +goose Up
CREATE TABLE receipts (
    id           BIGSERIAL PRIMARY KEY,
    workshop_id  BIGINT NOT NULL REFERENCES workshops (id) ON DELETE CASCADE,
    shop         TEXT NOT NULL DEFAULT '' CHECK (char_length(shop) <= 120),
    bought_on    DATE NOT NULL,
    currency     TEXT CHECK (currency ~ '^[A-Z]{3}$'),              -- NULL: no price on it
    shipping     BIGINT CHECK (shipping BETWEEN 0 AND 100000000000000), -- and other costs; hundredths
    note         TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 2000),
    -- Parts deleted since took their lines with them: how many, and what they
    -- cost, so the total stays what was paid.
    gone_parts   INT NOT NULL DEFAULT 0,
    gone_cost    BIGINT NOT NULL DEFAULT 0,
    created_by   BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT receipt_prices_have_currency CHECK (currency IS NOT NULL OR (shipping IS NULL AND gone_cost = 0))
);
CREATE INDEX receipts_workshop_idx ON receipts (workshop_id, bought_on DESC, id DESC);

ALTER TABLE stock_movements
    ADD COLUMN receipt_id BIGINT REFERENCES receipts (id) ON DELETE SET NULL,
    ADD CONSTRAINT receipt_adds_parts CHECK (receipt_id IS NULL OR delta > 0);
-- One line per part.
CREATE UNIQUE INDEX stock_movements_receipt_idx ON stock_movements (receipt_id, asset_id) WHERE receipt_id IS NOT NULL;

-- Its photos (key and thumb_key) and PDFs (key only); caption: the file's name.
ALTER TABLE media ADD COLUMN receipt_id BIGINT REFERENCES receipts (id) ON DELETE CASCADE;
ALTER TABLE media DROP CONSTRAINT media_role_check;
ALTER TABLE media ADD CONSTRAINT media_role_check CHECK (role IN ('photo', 'document', 'logo', 'avatar', 'receipt'));
ALTER TABLE media ADD CONSTRAINT media_receipt CHECK ((role = 'receipt') = (receipt_id IS NOT NULL) AND (role <> 'receipt' OR key IS NOT NULL));
CREATE INDEX media_receipt_idx ON media (receipt_id, id) WHERE receipt_id IS NOT NULL;

-- +goose StatementBegin
CREATE FUNCTION receipt_part_gone() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE receipts r SET gone_parts = r.gone_parts + g.parts, gone_cost = r.gone_cost + g.cost
    FROM (SELECT m.receipt_id, count(*)::int AS parts, coalesce(sum(m.cost), 0)::bigint AS cost
          FROM stock_movements m WHERE m.asset_id = OLD.id AND m.receipt_id IS NOT NULL GROUP BY m.receipt_id) g
    WHERE r.id = g.receipt_id;
    RETURN OLD;
END $$;
-- +goose StatementEnd
ALTER FUNCTION receipt_part_gone() SET search_path FROM CURRENT;
CREATE TRIGGER receipt_part_gone BEFORE DELETE ON assets
    FOR EACH ROW WHEN (OLD.kind = 'part') EXECUTE FUNCTION receipt_part_gone();

-- +goose Down
DROP TRIGGER receipt_part_gone ON assets;
DROP FUNCTION receipt_part_gone();
DELETE FROM media WHERE role = 'receipt';
ALTER TABLE media DROP CONSTRAINT media_receipt;
ALTER TABLE media DROP CONSTRAINT media_role_check;
ALTER TABLE media ADD CONSTRAINT media_role_check CHECK (role IN ('photo', 'document', 'logo', 'avatar'));
ALTER TABLE media DROP COLUMN receipt_id;
ALTER TABLE stock_movements DROP CONSTRAINT receipt_adds_parts, DROP COLUMN receipt_id;
DROP TABLE receipts;
