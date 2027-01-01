-- Estimates: what a repair is going to cost, before it starts. The customer
-- says yes or no to it; one that was approved becomes an invoice without
-- typing it again. Like invoices they are copies, for the workshop's people
-- only, and go with the workshop.
--
-- An invoice can say until when the work is under warranty.

-- +goose Up
-- The last estimate number given out; never used twice, like last_invoice.
ALTER TABLE workshops ADD COLUMN last_estimate INT NOT NULL DEFAULT 0;

CREATE TABLE estimates (
    id               BIGSERIAL PRIMARY KEY,
    workshop_id      BIGINT NOT NULL REFERENCES workshops (id) ON DELETE CASCADE,
    asset_id         BIGINT,                                            -- the repair
    field            TEXT NOT NULL CHECK (field IN ('electronics', 'vehicle')),
    number           INT NOT NULL CHECK (number > 0),
    status           TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'sent', 'approved', 'refused')),
    issued_on        DATE NOT NULL,
    valid_until      DATE,                                              -- NULL: not said
    sent_on          DATE,
    answered_on      DATE,                                              -- approved or refused
    customer_name    TEXT NOT NULL CHECK (char_length(customer_name) BETWEEN 1 AND 120),
    customer_address TEXT NOT NULL DEFAULT '' CHECK (char_length(customer_address) <= 500),
    customer_contact TEXT NOT NULL DEFAULT '' CHECK (char_length(customer_contact) <= 200),
    item             TEXT NOT NULL DEFAULT '' CHECK (char_length(item) <= 300),
    currency         TEXT NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    discount         BIGINT NOT NULL DEFAULT 0 CHECK (discount >= 0),   -- hundredths
    note             TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 2000),
    created_by       BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (workshop_id, number),
    CONSTRAINT estimates_valid CHECK (valid_until IS NULL OR valid_until >= issued_on),
    CONSTRAINT estimates_answer CHECK ((status IN ('approved', 'refused')) = (answered_on IS NOT NULL)),
    CONSTRAINT estimates_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE SET NULL (asset_id)
);
CREATE INDEX estimates_asset_idx ON estimates (asset_id) WHERE asset_id IS NOT NULL;
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON estimates FOR EACH ROW EXECUTE FUNCTION field_from_item();

CREATE TABLE estimate_lines (
    id          BIGSERIAL PRIMARY KEY,
    estimate_id BIGINT NOT NULL REFERENCES estimates (id) ON DELETE CASCADE,
    kind        TEXT NOT NULL CHECK (kind IN ('work', 'part')),
    description TEXT NOT NULL CHECK (char_length(description) BETWEEN 1 AND 200),
    quantity    NUMERIC(12, 3) NOT NULL CHECK (quantity > 0 AND quantity <= 10000),
    unit        TEXT NOT NULL DEFAULT '' CHECK (char_length(unit) <= 10),
    unit_price  BIGINT NOT NULL CHECK (unit_price BETWEEN 0 AND 100000000000000)
);
CREATE INDEX estimate_lines_estimate_idx ON estimate_lines (estimate_id, id);

ALTER TABLE invoices
    ADD COLUMN estimate_id BIGINT REFERENCES estimates (id) ON DELETE SET NULL,  -- made from it
    ADD COLUMN warranty_until DATE,
    ADD COLUMN warranty_note TEXT NOT NULL DEFAULT '' CHECK (char_length(warranty_note) <= 500),
    ADD CONSTRAINT invoices_warranty CHECK (warranty_until IS NULL OR warranty_until >= issued_on);
CREATE INDEX invoices_estimate_idx ON invoices (estimate_id) WHERE estimate_id IS NOT NULL;

-- +goose Down
ALTER TABLE invoices DROP COLUMN estimate_id, DROP COLUMN warranty_until, DROP COLUMN warranty_note;
DROP TABLE estimate_lines;
DROP TABLE estimates;
ALTER TABLE workshops DROP COLUMN last_estimate;
