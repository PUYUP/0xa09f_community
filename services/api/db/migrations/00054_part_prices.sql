-- What parts cost. A purchase (parts added to the stock) can say what was
-- paid for all of them together, as on the receipt, and where. Members only,
-- like parts.
--
-- Amounts are whole hundredths of the currency's unit, for every currency
-- (IDR 20,000 is 2000000), so sums are exact. Each price keeps its own
-- currency: nothing is converted, and changing the workshop's currency
-- leaves what was recorded alone.

-- +goose Up
-- The currency new prices are in. NULL until the first price is recorded
-- (which says it) or it is chosen in the workshop's settings.
ALTER TABLE workshops ADD COLUMN currency TEXT CHECK (currency ~ '^[A-Z]{3}$');

ALTER TABLE stock_movements
    ADD COLUMN cost     BIGINT CHECK (cost BETWEEN 0 AND 100000000000000),
    ADD COLUMN currency TEXT CHECK (currency ~ '^[A-Z]{3}$'),
    ADD COLUMN shop     TEXT NOT NULL DEFAULT '' CHECK (char_length(shop) <= 120),
    ADD CONSTRAINT cost_has_currency CHECK ((cost IS NULL) = (currency IS NULL)),
    ADD CONSTRAINT bought_when_added CHECK (delta > 0 OR (cost IS NULL AND shop = ''));
CREATE INDEX stock_movements_bought_idx ON stock_movements (asset_id, created_at, id) WHERE cost IS NOT NULL;

-- What `pieces` of a part cost when they were used (at, movement: the use):
-- the average of what had been paid for the part by then, in the currency it
-- was last bought in. Later purchases do not change it. Used before any price
-- was recorded: the first one recorded after. No price at all: no row.
-- Worked out rather than stored, so correcting a price corrects the jobs.
-- +goose StatementBegin
CREATE FUNCTION stock_use_cost(part BIGINT, used_at TIMESTAMPTZ, movement BIGINT, pieces INT)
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

-- +goose Down
DROP FUNCTION stock_use_cost(BIGINT, TIMESTAMPTZ, BIGINT, INT);
DROP INDEX stock_movements_bought_idx;
ALTER TABLE stock_movements
    DROP CONSTRAINT bought_when_added, DROP CONSTRAINT cost_has_currency,
    DROP COLUMN shop, DROP COLUMN currency, DROP COLUMN cost;
ALTER TABLE workshops DROP COLUMN currency;
