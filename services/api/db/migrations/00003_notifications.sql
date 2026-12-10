-- +goose Up

-- Modelled on BuddyPress (bp-notifications): a row only points at what
-- happened; the sentence is rendered when it is displayed, by the renderer
-- registered for its kind (internal/notify/registry.go).
CREATE TABLE notifications (
    id                BIGSERIAL PRIMARY KEY,
    recipient_id      BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    -- BuddyPress component_name + component_action, e.g. 'workshop.invited'
    kind              TEXT   NOT NULL,
    -- who did it (BuddyPress overloads secondary_item_id for this)
    actor_id          BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    -- 0 rather than NULL, as in BuddyPress, so the duplicate index works
    item_id           BIGINT NOT NULL DEFAULT 0,
    secondary_item_id BIGINT NOT NULL DEFAULT 0,
    -- small snapshot (workshop name, role...) so the text still reads well
    -- after the item is renamed or deleted; BuddyPress uses notification meta
    data              JSONB  NOT NULL DEFAULT '{}',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    read_at           TIMESTAMPTZ -- NULL = new (BuddyPress is_new = 1)
);

-- BuddyPress refuses a duplicate of an unread notification with the same
-- user, item, secondary item, component and action (allow_duplicate=false).
-- Enforced here by the database instead of a check-then-insert.
CREATE UNIQUE INDEX notifications_unread_unique
    ON notifications (recipient_id, kind, item_id, secondary_item_id) WHERE read_at IS NULL;
CREATE INDEX notifications_recipient_created ON notifications (recipient_id, created_at DESC);
-- the bell's unread count
CREATE INDEX notifications_unread ON notifications (recipient_id) WHERE read_at IS NULL;
CREATE INDEX notifications_item ON notifications (kind, item_id, secondary_item_id);

-- Only rows that differ from a kind's defaults are stored.
CREATE TABLE notification_preferences (
    user_id BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    kind    TEXT   NOT NULL,
    channel TEXT   NOT NULL CHECK (channel IN ('email')),
    enabled BOOLEAN NOT NULL,
    PRIMARY KEY (user_id, kind, channel)
);

-- +goose Down
DROP TABLE notification_preferences;
DROP TABLE notifications;
