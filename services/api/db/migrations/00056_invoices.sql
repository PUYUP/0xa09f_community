-- Invoices: what a customer pays for a repair, the work and the parts, at the
-- workshop's own prices (not what the parts cost it). Members only; the
-- customer gets the PDF.
--
-- The customer, the device and the lines are copied onto the invoice: what was
-- billed does not change when the repair is edited or deleted. An invoice is
-- the workshop's own bookkeeping, like receipts: it goes with the workshop.

-- +goose Up
-- The last invoice number given out. Numbers are never used twice, also after
-- an invoice is deleted.
ALTER TABLE workshops ADD COLUMN last_invoice INT NOT NULL DEFAULT 0;

CREATE TABLE invoices (
    id               BIGSERIAL PRIMARY KEY,
    workshop_id      BIGINT NOT NULL REFERENCES workshops (id) ON DELETE CASCADE,
    asset_id         BIGINT REFERENCES assets (id) ON DELETE SET NULL,  -- the repair
    number           INT NOT NULL CHECK (number > 0),
    issued_on        DATE NOT NULL,
    paid_on          DATE,                                              -- NULL: not paid yet
    customer_name    TEXT NOT NULL CHECK (char_length(customer_name) BETWEEN 1 AND 120),
    customer_address TEXT NOT NULL DEFAULT '' CHECK (char_length(customer_address) <= 500),
    customer_contact TEXT NOT NULL DEFAULT '' CHECK (char_length(customer_contact) <= 200),
    item             TEXT NOT NULL DEFAULT '' CHECK (char_length(item) <= 300), -- the device, in words
    currency         TEXT NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    discount         BIGINT NOT NULL DEFAULT 0 CHECK (discount >= 0),   -- hundredths, like every amount
    note             TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 2000),
    created_by       BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (workshop_id, number)
);
CREATE INDEX invoices_asset_idx ON invoices (asset_id) WHERE asset_id IS NOT NULL;

CREATE TABLE invoice_lines (
    id          BIGSERIAL PRIMARY KEY,
    invoice_id  BIGINT NOT NULL REFERENCES invoices (id) ON DELETE CASCADE,
    kind        TEXT NOT NULL CHECK (kind IN ('work', 'part')),
    description TEXT NOT NULL CHECK (char_length(description) BETWEEN 1 AND 200),
    quantity    INT NOT NULL CHECK (quantity BETWEEN 1 AND 10000),
    unit_price  BIGINT NOT NULL CHECK (unit_price BETWEEN 0 AND 100000000000000)
);
CREATE INDEX invoice_lines_invoice_idx ON invoice_lines (invoice_id, id);

-- +goose Down
DROP TABLE invoice_lines;
DROP TABLE invoices;
ALTER TABLE workshops DROP COLUMN last_invoice;
