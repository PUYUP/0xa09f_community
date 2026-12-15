-- +goose Up
-- What a workshop offers to others (calibration, repair, ...). Seen by whoever
-- may see the workshop; changed by its admins and owner. Asking about one
-- starts a private message to the workshop's owner (00046_messages.sql).
--
-- The workshop's own listing, not community content: it goes with the
-- workshop (allowed in db/migrations/rules_test.go).
CREATE TABLE workshop_services (
    id          BIGSERIAL PRIMARY KEY,
    workshop_id BIGINT NOT NULL REFERENCES workshops (id) ON DELETE CASCADE,
    category    TEXT NOT NULL CHECK (category IN ('calibration', 'repair', 'restoration', 'testing', 'modification', 'other')),
    name        TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    description TEXT NOT NULL DEFAULT '' CHECK (char_length(description) <= 2000),
    -- Free text, e.g. "From $40" or "Ask for a quote". Empty: not shown.
    price       TEXT NOT NULL DEFAULT '' CHECK (char_length(price) <= 80),
    position    INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX workshop_services_workshop_idx ON workshop_services (workshop_id, position, id);

-- +goose Down
DROP TABLE workshop_services;
