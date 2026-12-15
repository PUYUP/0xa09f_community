-- +goose Up
-- Private messages between two people. One conversation per pair: writing
-- again to the same person continues it.
CREATE TABLE conversations (
    id              BIGSERIAL PRIMARY KEY,
    -- The pair, lowest user id first, so (a, b) and (b, a) are the same row.
    user_low        BIGINT NOT NULL,
    user_high       BIGINT NOT NULL,
    -- Who wrote first (new conversations a day are limited per person).
    started_by      BIGINT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_message_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (user_low < user_high),
    UNIQUE (user_low, user_high)
);
CREATE INDEX conversations_started_by_idx ON conversations (started_by, created_at);

-- Each person's side of it: what they have read. Their side goes with their
-- account; the other person keeps theirs.
CREATE TABLE conversation_members (
    conversation_id BIGINT NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    user_id         BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    -- The newest message they have seen (0: none).
    last_read_id    BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (conversation_id, user_id)
);
CREATE INDEX conversation_members_user_idx ON conversation_members (user_id);

CREATE TABLE messages (
    id              BIGSERIAL PRIMARY KEY,
    conversation_id BIGINT NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    sender_id       BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    body            TEXT NOT NULL CHECK (char_length(body) BETWEEN 1 AND 4000),
    -- Sent with "Ask about this" on a workshop's service: shown above it.
    service_id      BIGINT REFERENCES workshop_services (id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX messages_conversation_idx ON messages (conversation_id, id DESC);

-- A person who no longer wants messages from someone. The blocked person is
-- not told; their messages are refused.
CREATE TABLE message_blocks (
    blocker_id BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    blocked_id BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (blocker_id, blocked_id)
);

-- +goose Down
DROP TABLE message_blocks;
DROP TABLE messages;
DROP TABLE conversation_members;
DROP TABLE conversations;
