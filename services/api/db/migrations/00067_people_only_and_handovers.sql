-- +goose Up

-- ---- one item for the workshop's people only ---------------------------------------------
-- An item in a workshop others may look at can still be kept to the workshop's
-- own people (a customer's device, a surprise). What is on it goes with it: its
-- entries and comments carry the same mark, so every list that asks who may
-- look (visible_contents) leaves them out.
ALTER TABLE assets ADD COLUMN people_only BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE contents ADD COLUMN people_only BOOLEAN NOT NULL DEFAULT false;

-- Whether something with this mark in this workshop is shown to someone, who
-- may look at the workshop itself. For queries that read items by workshop.
-- (No SET on these functions: the planner can then put them in the query.)
-- +goose StatementBegin
CREATE FUNCTION shown_to(only_people BOOLEAN, workshop BIGINT, viewer BIGINT) RETURNS BOOLEAN LANGUAGE sql STABLE AS $$
    SELECT NOT only_people OR workshop IN (SELECT m.workshop_id FROM workshop_members m WHERE m.user_id = viewer)
$$;

CREATE OR REPLACE FUNCTION visible_contents(viewer BIGINT) RETURNS TABLE (id BIGINT) LANGUAGE sql STABLE AS $$
    SELECT ct.id FROM contents ct
    WHERE ct.public OR (ct.workshop_id IN (SELECT v.id FROM visible_workshops(viewer) v)
                        AND (NOT ct.people_only OR ct.workshop_id IN (SELECT m.workshop_id FROM workshop_members m WHERE m.user_id = viewer)))
$$;

CREATE OR REPLACE FUNCTION visible_contents(viewer BIGINT, wanted TEXT) RETURNS TABLE (id BIGINT) LANGUAGE sql STABLE AS $$
    SELECT ct.id FROM contents ct
    WHERE in_field(ct.field, wanted)
      AND (ct.public OR (ct.workshop_id IN (SELECT v.id FROM visible_workshops(viewer) v)
                         AND (NOT ct.people_only OR ct.workshop_id IN (SELECT m.workshop_id FROM workshop_members m WHERE m.user_id = viewer))))
$$;

CREATE OR REPLACE FUNCTION content_on_insert() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    ws BIGINT;
    part BOOLEAN;
    pub BOOLEAN;
    fld TEXT;
    ppl BOOLEAN;
BEGIN
    IF NEW.content_id IS NOT NULL THEN
        RETURN NEW;
    END IF;
    IF TG_TABLE_NAME = 'assets' THEN
        INSERT INTO contents (kind, workshop_id, author_id, live, created_at, field, people_only)
        VALUES ('item', NEW.workshop_id, NEW.created_by, NEW.kind <> 'part', NEW.created_at, NEW.field, NEW.people_only)
        RETURNING id INTO NEW.content_id;
    ELSIF TG_TABLE_NAME = 'asset_log_entries' THEN
        SELECT a.workshop_id, a.kind = 'part', a.field, a.people_only INTO ws, part, fld, ppl FROM assets a WHERE a.id = NEW.asset_id;
        INSERT INTO contents (kind, workshop_id, author_id, live, created_at, field, people_only)
        VALUES ('entry', ws, NEW.created_by, NOT coalesce(part, false), NEW.created_at, fld, coalesce(ppl, false))
        RETURNING id INTO NEW.content_id;
    ELSIF TG_TABLE_NAME = 'posts' THEN
        SELECT w.fields[1] INTO fld FROM workshops w WHERE w.id = NEW.workshop_id AND cardinality(w.fields) = 1;
        INSERT INTO contents (kind, workshop_id, author_id, public, created_at, field)
        VALUES ('post', NEW.workshop_id, NEW.author_id, NEW.workshop_id IS NULL, NEW.created_at, fld)
        RETURNING id INTO NEW.content_id;
    ELSE -- comments: where their thread lives
        SELECT t.workshop_id, t.public, t.field, t.people_only INTO ws, pub, fld, ppl FROM contents t WHERE t.id = NEW.on_content_id;
        INSERT INTO contents (kind, workshop_id, author_id, public, live, created_at, field, people_only)
        VALUES ('comment', ws, NEW.author_id, coalesce(pub, false), NEW.deleted_at IS NULL AND NEW.hidden_at IS NULL, NEW.created_at, fld, coalesce(ppl, false))
        RETURNING id INTO NEW.content_id;
    END IF;
    RETURN NEW;
END $$;

-- An item moved, marked differently, or kept to its people: all of it follows.
CREATE OR REPLACE FUNCTION content_on_asset_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE contents SET workshop_id = NEW.workshop_id, live = NEW.kind <> 'part', field = NEW.field, people_only = NEW.people_only WHERE id = NEW.content_id;
    UPDATE contents c SET workshop_id = NEW.workshop_id, live = NEW.kind <> 'part', field = NEW.field, people_only = NEW.people_only
    FROM asset_log_entries e WHERE e.asset_id = NEW.id AND c.id = e.content_id;
    -- comments on it and on its entries
    UPDATE contents c SET workshop_id = NEW.workshop_id, field = NEW.field, people_only = NEW.people_only
    FROM comments m JOIN threads t ON t.content_id = m.on_content_id
    WHERE t.asset_id = NEW.id AND c.id = m.content_id;
    -- whether an entry is found by its parts is for the workshop it is in now
    IF OLD.workshop_id IS DISTINCT FROM NEW.workshop_id THEN
        UPDATE asset_log_entries e SET parts_text = entry_parts_text(e.id)
        WHERE e.asset_id = NEW.id AND EXISTS (SELECT 1 FROM asset_log_parts l WHERE l.entry_id = e.id);
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd
ALTER FUNCTION content_on_insert() SET search_path FROM CURRENT;
ALTER FUNCTION content_on_asset_update() SET search_path FROM CURRENT;
DROP TRIGGER content_on_asset_update ON assets;
CREATE TRIGGER content_on_asset_update AFTER UPDATE OF workshop_id, kind, field, people_only ON assets FOR EACH ROW
    WHEN (OLD.workshop_id IS DISTINCT FROM NEW.workshop_id OR OLD.kind <> NEW.kind OR OLD.field <> NEW.field OR OLD.people_only <> NEW.people_only)
    EXECUTE FUNCTION content_on_asset_update();

-- ---- the tools in an entry stay in it ----------------------------------------------------
-- By name when the tool is no longer the workshop's: deleted, or the item (or
-- the tool) went to another workshop. So far deleting a tool took it out of
-- every entry it was used in.
ALTER TABLE asset_log_tools
    ALTER COLUMN tool_id DROP NOT NULL,
    ADD COLUMN name TEXT NOT NULL DEFAULT '' CHECK (char_length(name) <= 120),
    DROP CONSTRAINT asset_log_tools_tool_id_fkey,
    ADD CONSTRAINT asset_log_tools_tool_id_fkey FOREIGN KEY (tool_id) REFERENCES assets (id) ON DELETE SET NULL,
    ADD CONSTRAINT log_tool_says_something CHECK (tool_id IS NOT NULL OR name <> '');
DROP TRIGGER fields_go_together ON asset_log_tools;
CREATE TRIGGER fields_go_together BEFORE INSERT OR UPDATE OF asset_id, tool_id ON asset_log_tools FOR EACH ROW
    WHEN (NEW.tool_id IS NOT NULL) EXECUTE FUNCTION fields_go_together('asset_id', 'tool_id');
ALTER TABLE reading_sheets ADD COLUMN tool_name TEXT NOT NULL DEFAULT '' CHECK (char_length(tool_name) <= 120);
-- +goose StatementBegin
CREATE FUNCTION used_tool_gone() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE asset_log_tools SET name = OLD.name, tool_id = NULL WHERE tool_id = OLD.id;
    UPDATE reading_sheets SET tool_name = OLD.name, tool_id = NULL WHERE tool_id = OLD.id;
    RETURN OLD;
END $$;
-- +goose StatementEnd
ALTER FUNCTION used_tool_gone() SET search_path FROM CURRENT;
CREATE TRIGGER used_tool_gone BEFORE DELETE ON assets FOR EACH ROW WHEN (OLD.kind = 'tool') EXECUTE FUNCTION used_tool_gone();

-- ---- handing an item over, with its history ------------------------------------------------
-- An item goes to another workshop: one's own at once, someone else's when they
-- accept. Its photos, logbook, readings, checklists, jobs and discussion go
-- along; what is the old workshop's own (the customer, its stock, receipts,
-- estimates and invoices) stays there. See httpapi/handovers.go.
CREATE TABLE item_handovers (
    id               BIGSERIAL PRIMARY KEY,
    asset_id         BIGINT,                                             -- NULL: the item was deleted since
    field            TEXT NOT NULL CHECK (field IN ('electronics', 'vehicle', 'both')),
    item             TEXT NOT NULL CHECK (char_length(item) BETWEEN 1 AND 120), -- its name then
    kind             TEXT NOT NULL CHECK (kind IN ('device', 'project', 'tool')),
    from_workshop_id BIGINT REFERENCES workshops (id) ON DELETE SET NULL,
    offered_by       BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    -- who it is offered to: someone on a09f, or whoever has this email; neither: moved by its own people
    to_user_id       BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    to_email         TEXT NOT NULL DEFAULT '' CHECK (to_email = lower(to_email) AND char_length(to_email) <= 254),
    to_workshop_id   BIGINT REFERENCES workshops (id) ON DELETE SET NULL,  -- once accepted
    note             TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 1000),
    with_documents   BOOLEAN NOT NULL DEFAULT true,
    with_costs       BOOLEAN NOT NULL DEFAULT false,
    status           TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'declined', 'withdrawn', 'moved')),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at       TIMESTAMPTZ NOT NULL DEFAULT now() + interval '30 days',
    answered_at      TIMESTAMPTZ,
    answered_by      BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    CONSTRAINT handovers_answer CHECK ((status = 'pending') = (answered_at IS NULL)),
    CONSTRAINT item_handovers_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE SET NULL (asset_id)
);
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON item_handovers FOR EACH ROW EXECUTE FUNCTION field_from_item();
-- offered to one at a time
CREATE UNIQUE INDEX item_handovers_pending_uniq ON item_handovers (asset_id) WHERE status = 'pending';
CREATE INDEX item_handovers_from_idx ON item_handovers (from_workshop_id, id DESC) WHERE from_workshop_id IS NOT NULL;
CREATE INDEX item_handovers_to_user_idx ON item_handovers (to_user_id) WHERE status = 'pending';
CREATE INDEX item_handovers_to_email_idx ON item_handovers (to_email) WHERE status = 'pending' AND to_email <> '';

-- What was written before someone else handed it over is the history they gave:
-- it is not rewritten afterwards (asset_log.go).
ALTER TABLE assets ADD COLUMN handed_over_at TIMESTAMPTZ;

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION '00067 cannot be rolled back: restore a backup'; END $$;
-- +goose StatementEnd
