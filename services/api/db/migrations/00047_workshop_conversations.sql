-- +goose Up
-- Asking about a service talks to the workshop, not one person: the asker on
-- one side, the workshop's owner and admins (whoever they are now) on the
-- other. One such conversation per asker and workshop.
--   kind 'person':   user_low / user_high, as before;
--   kind 'workshop': asker_id and workshop_id (NULL once the workshop is
--                    deleted: the asker keeps the conversation).
ALTER TABLE conversations
    ADD COLUMN kind TEXT NOT NULL DEFAULT 'person' CHECK (kind IN ('person', 'workshop')),
    ADD COLUMN workshop_id BIGINT REFERENCES workshops (id) ON DELETE SET NULL,
    ADD COLUMN asker_id BIGINT REFERENCES profiles (user_id) ON DELETE CASCADE,
    ALTER COLUMN user_low DROP NOT NULL,
    ALTER COLUMN user_high DROP NOT NULL,
    ADD CONSTRAINT conversations_kind_fields CHECK (
        (kind = 'person' AND user_low IS NOT NULL AND user_high IS NOT NULL AND asker_id IS NULL AND workshop_id IS NULL)
        OR (kind = 'workshop' AND asker_id IS NOT NULL AND user_low IS NULL AND user_high IS NULL)
    );
CREATE UNIQUE INDEX conversations_one_per_asker ON conversations (workshop_id, asker_id) WHERE kind = 'workshop';
CREATE INDEX conversations_asker_idx ON conversations (asker_id) WHERE kind = 'workshop';

-- A conversation hidden by one person stays hidden until a newer message.
ALTER TABLE conversation_members ADD COLUMN hidden_until_id BIGINT NOT NULL DEFAULT 0;

-- The conversations someone may read: their own two-person ones, the ones
-- they started with a workshop, and those of workshops they are admin or
-- owner of. A set, as visible_workshops (00041_can_see.sql) explains.
-- +goose StatementBegin
CREATE FUNCTION visible_conversations(viewer BIGINT) RETURNS TABLE (id BIGINT) LANGUAGE sql STABLE AS $$
    SELECT m.conversation_id FROM conversation_members m JOIN conversations c ON c.id = m.conversation_id
    WHERE m.user_id = viewer AND c.kind = 'person'
    UNION
    SELECT c.id FROM conversations c WHERE c.kind = 'workshop' AND c.asker_id = viewer
    UNION
    SELECT c.id FROM conversations c
    JOIN workshop_members w ON w.workshop_id = c.workshop_id AND w.user_id = viewer AND w.role IN ('owner', 'admin')
    WHERE c.kind = 'workshop'
$$;
-- +goose StatementEnd

-- People who no longer want messages from a workshop, and workshops that no
-- longer take questions from a person (by_workshop). Bookkeeping of the
-- workshop: it goes with it (allowed in rules_test.go).
CREATE TABLE workshop_message_blocks (
    workshop_id BIGINT NOT NULL REFERENCES workshops (id) ON DELETE CASCADE,
    user_id     BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    by_workshop BOOLEAN NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (workshop_id, user_id, by_workshop)
);

-- A message reported to the a09f team (read in Django Admin).
CREATE TABLE message_reports (
    id          BIGSERIAL PRIMARY KEY,
    message_id  BIGINT NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    reporter_id BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    reason      TEXT NOT NULL DEFAULT '' CHECK (char_length(reason) <= 500),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    resolved_at TIMESTAMPTZ,
    UNIQUE (message_id, reporter_id)
);

-- +goose Down
DROP TABLE message_reports;
DROP TABLE workshop_message_blocks;
DROP FUNCTION visible_conversations(BIGINT);
ALTER TABLE conversation_members DROP COLUMN hidden_until_id;
DELETE FROM conversations WHERE kind = 'workshop';
ALTER TABLE conversations DROP CONSTRAINT conversations_kind_fields,
    ALTER COLUMN user_low SET NOT NULL, ALTER COLUMN user_high SET NOT NULL,
    DROP COLUMN asker_id, DROP COLUMN workshop_id, DROP COLUMN kind;
