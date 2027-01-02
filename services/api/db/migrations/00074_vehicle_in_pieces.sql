-- +goose Up
-- A vehicle in pieces: what came off it and in which bag it is, what is out at
-- a specialist, and how original each part is. Vehicles only.
--
-- Bags and what is out are for the workshop's people (where things are kept,
-- who works on them, what is missing); how original a part is, is read by
-- whoever sees the vehicle.

CREATE TABLE removed_parts (
    id             BIGSERIAL PRIMARY KEY,
    asset_id       BIGINT NOT NULL,
    field          TEXT NOT NULL CONSTRAINT removed_parts_of_a_vehicle CHECK (field = 'vehicle'),
    number         INT NOT NULL CHECK (number BETWEEN 1 AND 99999),                       -- on the bag
    name           TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    origin         TEXT NOT NULL DEFAULT '' CHECK (char_length(origin) <= 200),           -- where on the vehicle it was
    side           TEXT NOT NULL DEFAULT '' CHECK (side IN ('', 'left', 'right', 'front', 'rear', 'front_left', 'front_right', 'rear_left', 'rear_right')),
    fastener_count INT CHECK (fastener_count BETWEEN 1 AND 99999),                        -- bolts, nuts, clips in it
    fasteners      TEXT NOT NULL DEFAULT '' CHECK (char_length(fasteners) <= 500),        -- their size, length, grade, torque
    stored_at      TEXT NOT NULL DEFAULT '' CHECK (char_length(stored_at) <= 120),
    verdict        TEXT NOT NULL DEFAULT '' CHECK (verdict IN ('', 'reuse', 'refurbish', 'replace', 'missing')), -- '': not decided
    kept           BOOLEAN NOT NULL DEFAULT false,                                        -- an original that does not go back on, but is not thrown away
    note           TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 1000),
    job_id         BIGINT,
    removed_on     DATE NOT NULL,
    -- off; refitted: it, or what replaces it, is back on; left_off: it stays off, and why.
    state          TEXT NOT NULL DEFAULT 'off' CHECK (state IN ('off', 'refitted', 'left_off')),
    state_on       DATE,
    state_by       BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    state_why      TEXT NOT NULL DEFAULT '' CHECK (char_length(state_why) <= 300),
    created_by     BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT removed_parts_number_key UNIQUE (asset_id, number),
    CONSTRAINT removed_parts_id_asset_key UNIQUE (id, asset_id),                          -- what hangs on a bag is of the same vehicle
    CONSTRAINT removed_part_state_on CHECK ((state = 'off') = (state_on IS NULL)),
    CONSTRAINT left_off_says_why CHECK (state <> 'left_off' OR state_why <> ''),
    CONSTRAINT removed_parts_job_fkey FOREIGN KEY (job_id, asset_id) REFERENCES item_jobs (id, asset_id) ON DELETE SET NULL (job_id),
    CONSTRAINT removed_parts_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE INDEX removed_parts_job_idx ON removed_parts (job_id) WHERE job_id IS NOT NULL;
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON removed_parts FOR EACH ROW EXECUTE FUNCTION field_from_item();

-- Photos of a bag: taken before it came off, or of what is in it.
ALTER TABLE media
    ADD COLUMN removed_part_id BIGINT REFERENCES removed_parts (id) ON DELETE CASCADE,
    DROP CONSTRAINT media_role_check,
    ADD CONSTRAINT media_role_check CHECK (role IN ('photo', 'document', 'logo', 'avatar', 'receipt', 'bag')),
    ADD CONSTRAINT media_bag CHECK ((role = 'bag') = (removed_part_id IS NOT NULL) AND (role <> 'bag' OR (key IS NOT NULL AND thumb_key IS NOT NULL)));
CREATE INDEX media_removed_part_idx ON media (removed_part_id, id) WHERE removed_part_id IS NOT NULL;

-- Parts that are with someone else for work: chrome, machining, upholstery.
CREATE TABLE sent_out (
    id          BIGSERIAL PRIMARY KEY,
    asset_id    BIGINT NOT NULL,
    field       TEXT NOT NULL CONSTRAINT sent_out_of_a_vehicle CHECK (field = 'vehicle'),
    shop        TEXT NOT NULL CHECK (char_length(shop) BETWEEN 1 AND 120),
    contact     TEXT NOT NULL DEFAULT '' CHECK (char_length(contact) <= 200),
    work        TEXT NOT NULL CHECK (char_length(work) BETWEEN 1 AND 500),
    note        TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 1000),
    sent_on     DATE NOT NULL,
    promised_on DATE,                                                     -- NULL: nothing was agreed
    job_id      BIGINT,
    cost_id     BIGINT UNIQUE REFERENCES item_costs (id) ON DELETE SET NULL, -- what it cost, among the vehicle's costs
    reminded_at TIMESTAMPTZ,                                              -- its people were told it should have been back
    created_by  BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT promised_after_sent CHECK (promised_on >= sent_on),
    CONSTRAINT sent_out_id_asset_key UNIQUE (id, asset_id),
    CONSTRAINT sent_out_job_fkey FOREIGN KEY (job_id, asset_id) REFERENCES item_jobs (id, asset_id) ON DELETE SET NULL (job_id),
    CONSTRAINT sent_out_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE INDEX sent_out_asset_idx ON sent_out (asset_id, sent_on DESC, id DESC);
CREATE INDEX sent_out_due_idx ON sent_out (promised_on) WHERE reminded_at IS NULL AND promised_on IS NOT NULL;
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON sent_out FOR EACH ROW EXECUTE FUNCTION field_from_item();

-- One line for each part that went, so that none is forgotten there: it is
-- open until every line says back, or that it will not come back and why.
CREATE TABLE sent_out_parts (
    id              BIGSERIAL PRIMARY KEY,
    sent_out_id     BIGINT NOT NULL,
    asset_id        BIGINT NOT NULL,                                      -- its vehicle
    removed_part_id BIGINT,                                               -- the bag it is, if it has one
    name            TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    quantity        INT NOT NULL DEFAULT 1 CHECK (quantity BETWEEN 1 AND 99999),
    state           TEXT NOT NULL DEFAULT 'out' CHECK (state IN ('out', 'back', 'gone')),
    state_on        DATE,
    state_why       TEXT NOT NULL DEFAULT '' CHECK (char_length(state_why) <= 300),
    CONSTRAINT sent_part_state_on CHECK ((state = 'out') = (state_on IS NULL)),
    CONSTRAINT gone_says_why CHECK (state <> 'gone' OR state_why <> ''),
    CONSTRAINT sent_out_parts_sent_fkey FOREIGN KEY (sent_out_id, asset_id) REFERENCES sent_out (id, asset_id) ON DELETE CASCADE,
    CONSTRAINT sent_out_parts_bag_fkey FOREIGN KEY (removed_part_id, asset_id) REFERENCES removed_parts (id, asset_id) ON DELETE SET NULL (removed_part_id)
);
CREATE INDEX sent_out_parts_sent_idx ON sent_out_parts (sent_out_id, id);
-- A bag is in one place at a time.
CREATE UNIQUE INDEX bag_is_out_once ON sent_out_parts (removed_part_id) WHERE state = 'out' AND removed_part_id IS NOT NULL;

-- How original each part is, in the words of FIVA's Charter of Turin: a new
-- part after the original is NB, one made without it FR, and what was added to
-- hold the structure CS. A replacement says which year it is from.
CREATE TABLE vehicle_originality (
    id              BIGSERIAL PRIMARY KEY,
    asset_id        BIGINT NOT NULL,
    field           TEXT NOT NULL CONSTRAINT originality_of_a_vehicle CHECK (field = 'vehicle'),
    component       TEXT NOT NULL CHECK (char_length(component) BETWEEN 1 AND 120),
    mark            TEXT NOT NULL CHECK (mark IN ('original', 'restored', 'nb', 'fr', 'cs', 'modified')),
    year            INT CHECK (year BETWEEN 1885 AND 2100),
    note            TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    removed_part_id BIGINT CONSTRAINT originality_bag_key UNIQUE,          -- said with its bag
    created_by      BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT originality_bag_fkey FOREIGN KEY (removed_part_id, asset_id) REFERENCES removed_parts (id, asset_id) ON DELETE SET NULL (removed_part_id),
    CONSTRAINT originality_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE INDEX vehicle_originality_asset_idx ON vehicle_originality (asset_id, id);
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON vehicle_originality FOR EACH ROW EXECUTE FUNCTION field_from_item();

-- +goose Down
DROP TABLE vehicle_originality;
DROP TABLE sent_out_parts;
DROP TABLE sent_out;
DELETE FROM media WHERE role = 'bag';
ALTER TABLE media
    DROP CONSTRAINT media_bag,
    DROP CONSTRAINT media_role_check,
    ADD CONSTRAINT media_role_check CHECK (role IN ('photo', 'document', 'logo', 'avatar', 'receipt')),
    DROP COLUMN removed_part_id;
DROP TABLE removed_parts;
