-- +goose Up
-- Jobs inside a repair or project ("Power supply", "Brakes"): what there is to
-- do, in order, with their tasks. An entry, a part needed, a cost can belong
-- to one. An item without jobs is as before: one piece of work.
--
-- With them: the hours an entry took, every cost (not only parts from the
-- stock), and budgets. Jobs, tasks and hours are read by whoever sees the item
-- (hours unless the workshop hides them); costs and budgets by members only.

CREATE TABLE item_jobs (
    id         BIGSERIAL PRIMARY KEY,
    asset_id   BIGINT NOT NULL,
    field      TEXT NOT NULL,
    name       TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    note       TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 2000),
    -- not_needed: left out of "3 of 7 jobs done".
    status     TEXT NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'in_progress', 'waiting', 'done', 'not_needed')),
    position   INT NOT NULL DEFAULT 0,
    budget     BIGINT CHECK (budget BETWEEN 1 AND 100000000000000), -- hundredths, like every amount
    currency   TEXT CHECK (currency ~ '^[A-Z]{3}$'),
    created_by BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    done_at    TIMESTAMPTZ,
    CONSTRAINT job_budget_has_currency CHECK ((budget IS NULL) = (currency IS NULL)),
    CONSTRAINT job_done_at CHECK ((status = 'done') = (done_at IS NOT NULL)),
    CONSTRAINT item_jobs_id_asset_key UNIQUE (id, asset_id), -- what hangs on a job is of the same item
    CONSTRAINT item_jobs_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE INDEX item_jobs_asset_idx ON item_jobs (asset_id, position, id);
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON item_jobs FOR EACH ROW EXECUTE FUNCTION field_from_item();

CREATE TABLE item_job_tasks (
    id       BIGSERIAL PRIMARY KEY,
    job_id   BIGINT NOT NULL REFERENCES item_jobs (id) ON DELETE CASCADE,
    text     TEXT NOT NULL CHECK (char_length(text) BETWEEN 1 AND 200),
    position INT NOT NULL DEFAULT 0,
    done_at  TIMESTAMPTZ,
    done_by  BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL
);
CREATE INDEX item_job_tasks_job_idx ON item_job_tasks (job_id, position, id);

-- ---- entries ------------------------------------------------------------------------------
ALTER TABLE asset_log_entries
    ADD COLUMN job_id       BIGINT,
    ADD COLUMN finished_job BOOLEAN NOT NULL DEFAULT false, -- the job was done with this entry
    ADD COLUMN minutes      INT CHECK (minutes BETWEEN 1 AND 60000),
    ADD CONSTRAINT asset_log_entries_job_fkey FOREIGN KEY (job_id, asset_id) REFERENCES item_jobs (id, asset_id) ON DELETE SET NULL (job_id);
CREATE INDEX asset_log_entries_job_idx ON asset_log_entries (job_id, worked_at DESC, id DESC) WHERE job_id IS NOT NULL;
ALTER TABLE log_drafts
    ADD COLUMN job_id       BIGINT,
    ADD COLUMN finished_job BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN minutes      INT CHECK (minutes BETWEEN 1 AND 60000),
    ADD CONSTRAINT log_drafts_job_fkey FOREIGN KEY (job_id, asset_id) REFERENCES item_jobs (id, asset_id) ON DELETE SET NULL (job_id);

ALTER TABLE workshops ADD COLUMN show_hours BOOLEAN NOT NULL DEFAULT true;

-- ---- parts needed and used, per job ----------------------------------------------------------
-- A part needed in two jobs is two lines.
ALTER TABLE asset_bom DROP CONSTRAINT asset_bom_asset_id_part_id_key,
    ADD COLUMN job_id BIGINT,
    ADD CONSTRAINT asset_bom_once UNIQUE NULLS NOT DISTINCT (asset_id, part_id, job_id),
    ADD CONSTRAINT asset_bom_job_fkey FOREIGN KEY (job_id, asset_id) REFERENCES item_jobs (id, asset_id) ON DELETE SET NULL (job_id);
-- Parts taken from the stock for an item without an entry (from its list of
-- parts needed); with one, the job is the entry's.
ALTER TABLE stock_movements
    ADD COLUMN job_id BIGINT,
    ADD CONSTRAINT job_of_the_entry CHECK (job_id IS NULL OR log_entry_id IS NULL),
    ADD CONSTRAINT stock_movements_job_fkey FOREIGN KEY (job_id, device_id) REFERENCES item_jobs (id, asset_id) ON DELETE SET NULL (job_id);
CREATE INDEX stock_movements_job_idx ON stock_movements (job_id) WHERE job_id IS NOT NULL;

-- How much of each line of parts needed already went in: what was used in the
-- line's own job, then what was used elsewhere in the item without a line of
-- its own there, filling the lines in order (those without a job first).
-- +goose StatementBegin
CREATE FUNCTION bom_use(items BIGINT[]) RETURNS TABLE (line_id BIGINT, used NUMERIC) LANGUAGE sql STABLE AS $$
    WITH line AS (
        SELECT b.id, b.asset_id, b.part_id, b.job_id, b.quantity FROM asset_bom b WHERE b.asset_id = ANY(items)
    ), went AS (
        SELECT m.device_id AS item, m.asset_id AS part, coalesce(e.job_id, m.job_id) AS job, sum(-m.delta) AS n
        FROM stock_movements m LEFT JOIN asset_log_entries e ON e.id = m.log_entry_id
        WHERE m.device_id = ANY(items) GROUP BY 1, 2, 3
    ), loose AS (
        SELECT w.item, w.part, sum(w.n) AS n FROM went w
        WHERE NOT EXISTS (SELECT 1 FROM line l WHERE l.asset_id = w.item AND l.part_id = w.part AND l.job_id IS NOT DISTINCT FROM w.job)
        GROUP BY 1, 2
    ), own AS (
        SELECT l.id, l.asset_id, l.part_id, l.job_id, coalesce(w.n, 0) AS n, greatest(l.quantity - coalesce(w.n, 0), 0) AS short
        FROM line l LEFT JOIN went w ON w.item = l.asset_id AND w.part = l.part_id AND w.job IS NOT DISTINCT FROM l.job_id
    ), spread AS (
        SELECT o.id, o.n, o.short, coalesce(x.n, 0) AS loose,
               coalesce(sum(o.short) OVER (PARTITION BY o.asset_id, o.part_id ORDER BY o.job_id NULLS FIRST ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING), 0) AS sooner,
               sum(o.short) OVER (PARTITION BY o.asset_id, o.part_id) AS all_short,
               row_number() OVER (PARTITION BY o.asset_id, o.part_id ORDER BY o.job_id NULLS FIRST) AS nth
        FROM own o LEFT JOIN loose x ON x.item = o.asset_id AND x.part = o.part_id
    )
    SELECT s.id, s.n + least(s.short, greatest(s.loose - s.sooner, 0)) + CASE WHEN s.nth = 1 THEN greatest(s.loose - s.all_short, 0) ELSE 0 END
    FROM spread s
$$;
-- +goose StatementEnd

-- A job that is removed: its entries and costs stay with the item, and its
-- parts needed join the item's own.
-- +goose StatementBegin
CREATE FUNCTION job_gone() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE asset_bom b SET quantity = least(b.quantity + j.quantity, 100000),
        note = CASE WHEN j.note = '' OR position(j.note IN b.note) > 0 THEN b.note WHEN b.note = '' THEN j.note ELSE left(b.note || ', ' || j.note, 200) END
    FROM asset_bom j WHERE j.job_id = OLD.id AND b.asset_id = j.asset_id AND b.part_id = j.part_id AND b.job_id IS NULL;
    DELETE FROM asset_bom j WHERE j.job_id = OLD.id
        AND EXISTS (SELECT 1 FROM asset_bom b WHERE b.asset_id = j.asset_id AND b.part_id = j.part_id AND b.job_id IS NULL);
    UPDATE asset_log_entries SET job_id = NULL, finished_job = false WHERE job_id = OLD.id;
    UPDATE log_drafts SET job_id = NULL, finished_job = false WHERE job_id = OLD.id;
    UPDATE stock_movements SET job_id = NULL WHERE job_id = OLD.id; -- also those whose item is gone
    RETURN OLD;
END $$;
-- +goose StatementEnd
ALTER FUNCTION job_gone() SET search_path FROM CURRENT;
CREATE TRIGGER job_gone BEFORE DELETE ON item_jobs FOR EACH ROW EXECUTE FUNCTION job_gone();

-- ---- costs ----------------------------------------------------------------------------------
-- What an item cost besides parts from the stock (those are worked out from
-- what was paid for them, stock_use_cost).
CREATE TABLE item_costs (
    id          BIGSERIAL PRIMARY KEY,
    asset_id    BIGINT NOT NULL,
    field       TEXT NOT NULL,
    job_id      BIGINT,
    -- item: the item itself when it was bought; part: one that never was in
    -- the stock; money_back: a deposit returned, something sold (subtracted).
    kind        TEXT NOT NULL CHECK (kind IN ('item', 'part', 'material', 'outside_work', 'shipping', 'tool_hire', 'other', 'money_back')),
    description TEXT NOT NULL CHECK (char_length(description) BETWEEN 1 AND 200),
    vendor      TEXT NOT NULL DEFAULT '' CHECK (char_length(vendor) <= 120),
    paid_on     DATE NOT NULL,
    amount      BIGINT NOT NULL CHECK (amount BETWEEN 0 AND 100000000000000),
    currency    TEXT NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    created_by  BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT item_costs_job_fkey FOREIGN KEY (job_id, asset_id) REFERENCES item_jobs (id, asset_id) ON DELETE SET NULL (job_id),
    CONSTRAINT item_costs_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE INDEX item_costs_asset_idx ON item_costs (asset_id, paid_on DESC, id DESC);
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON item_costs FOR EACH ROW EXECUTE FUNCTION field_from_item();

-- The repair or project a receipt's parts were bought for: its shipping
-- counts there (its parts do when they are used).
ALTER TABLE receipts ADD COLUMN asset_id BIGINT, ADD COLUMN field TEXT,
    ADD CONSTRAINT receipts_marked CHECK (asset_id IS NULL OR field IS NOT NULL),
    ADD CONSTRAINT receipts_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE SET NULL (asset_id);
CREATE INDEX receipts_asset_idx ON receipts (asset_id) WHERE asset_id IS NOT NULL;
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON receipts FOR EACH ROW EXECUTE FUNCTION field_from_item();

ALTER TABLE assets
    ADD COLUMN budget          BIGINT CHECK (budget BETWEEN 1 AND 100000000000000),
    ADD COLUMN budget_currency TEXT CHECK (budget_currency ~ '^[A-Z]{3}$'),
    ADD CONSTRAINT budget_has_currency CHECK ((budget IS NULL) = (budget_currency IS NULL)),
    ADD CONSTRAINT budget_of_work CHECK (budget IS NULL OR kind IN ('device', 'project'));

-- ---- search -----------------------------------------------------------------------------------
-- An entry is found by its job's name too, and, where visitors may see them,
-- by the parts in it (00062).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION entry_parts_text(entry BIGINT) RETURNS TEXT LANGUAGE sql STABLE AS $$
    SELECT concat_ws(E'\n',
        (SELECT j.name FROM asset_log_entries e JOIN item_jobs j ON j.id = e.job_id WHERE e.id = entry),
        (SELECT string_agg(concat_ws(' ', nullif(l.place, ''), nullif(l.removed, ''), nullif(l.name, ''), nullif(l.part_number, '')), E'\n' ORDER BY l.id)
         FROM asset_log_parts l JOIN assets i ON i.id = l.asset_id JOIN workshops w ON w.id = i.workshop_id
         WHERE l.entry_id = entry AND w.show_parts))
$$;
CREATE FUNCTION entry_job_searched() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE asset_log_entries SET parts_text = entry_parts_text(id) WHERE id = NEW.id AND parts_text <> entry_parts_text(id);
    RETURN NULL;
END $$;
CREATE FUNCTION job_renamed() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE asset_log_entries SET parts_text = entry_parts_text(id) WHERE job_id = NEW.id;
    RETURN NULL;
END $$;
-- +goose StatementEnd
ALTER FUNCTION entry_parts_text(BIGINT) SET search_path FROM CURRENT;
ALTER FUNCTION entry_job_searched() SET search_path FROM CURRENT;
ALTER FUNCTION job_renamed() SET search_path FROM CURRENT;
CREATE TRIGGER entry_job_added AFTER INSERT ON asset_log_entries FOR EACH ROW WHEN (NEW.job_id IS NOT NULL) EXECUTE FUNCTION entry_job_searched();
CREATE TRIGGER entry_job_changed AFTER UPDATE OF job_id ON asset_log_entries FOR EACH ROW WHEN (OLD.job_id IS DISTINCT FROM NEW.job_id) EXECUTE FUNCTION entry_job_searched();
CREATE TRIGGER job_renamed AFTER UPDATE OF name ON item_jobs FOR EACH ROW WHEN (OLD.name <> NEW.name) EXECUTE FUNCTION job_renamed();

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION '00063 cannot be rolled back: restore a backup'; END $$;
-- +goose StatementEnd
