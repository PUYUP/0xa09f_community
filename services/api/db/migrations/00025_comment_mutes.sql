-- +goose Up
-- Muting a conversation: a logbook entry's comments, or an item's discussion
-- (entry_id 0). No more comment notifications from it; @mentions still come.
CREATE TABLE comment_mutes (
    user_id    BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    asset_id   BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    entry_id   BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, asset_id, entry_id)
);

-- At most one email per conversation and person every 15 minutes: what comes
-- in between is counted (pending) and sent as one "N new comments" email.
CREATE TABLE email_throttle (
    recipient_id BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    thread_key   TEXT   NOT NULL, -- 'e:<entry id>' or 'a:<asset id>'
    sent_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    pending      INT    NOT NULL DEFAULT 0,
    PRIMARY KEY (recipient_id, thread_key)
);

-- +goose Down
DROP TABLE email_throttle;
DROP TABLE comment_mutes;
