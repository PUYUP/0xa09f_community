-- +goose Up
-- One row per user, created on first authenticated request.
-- user_id is the Django auth user id (auth.users.id). No cross-schema foreign
-- key on purpose: the two services own their schemas independently.
CREATE TABLE profiles (
    user_id       BIGINT PRIMARY KEY,
    handle        TEXT UNIQUE,
    display_name  TEXT NOT NULL DEFAULT '',
    bio           TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT handle_format CHECK (handle IS NULL OR handle ~ '^[a-z0-9_]{3,30}$')
);

-- +goose Down
DROP TABLE profiles;
