-- +goose Up
-- Workshops get a handle their people choose (a09f.com/w/<handle>); people
-- already have one (a09f.com/u/<handle>). Either may change at most once in
-- 30 days. A handle given up keeps pointing at its workshop or person (old
-- links, printed QR labels, emails redirect) and nobody else can take it.
ALTER TABLE workshops ADD COLUMN slug_changed_at TIMESTAMPTZ;
ALTER TABLE profiles ADD COLUMN handle_changed_at TIMESTAMPTZ;

CREATE TABLE workshop_slug_history (
    slug        TEXT PRIMARY KEY,
    workshop_id BIGINT NOT NULL REFERENCES workshops (id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX workshop_slug_history_workshop_idx ON workshop_slug_history (workshop_id);

CREATE TABLE profile_handle_history (
    handle     TEXT PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX profile_handle_history_user_idx ON profile_handle_history (user_id);

-- +goose Down
DROP TABLE profile_handle_history;
DROP TABLE workshop_slug_history;
ALTER TABLE profiles DROP COLUMN handle_changed_at;
ALTER TABLE workshops DROP COLUMN slug_changed_at;
