-- +goose Up
-- Comments, the way Threads shows them: on a logbook entry, or in the
-- discussion of a repair or project (entry_id NULL). Two levels: a comment,
-- and replies under it (parent_id is always the top-level comment; a reply
-- to a reply names the person with @). Whoever can see the item and is
-- signed in may comment (a private workshop: its people).
CREATE TABLE comments (
    id          BIGSERIAL PRIMARY KEY,
    asset_id    BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    entry_id    BIGINT REFERENCES asset_log_entries (id) ON DELETE CASCADE,
    parent_id   BIGINT REFERENCES comments (id) ON DELETE CASCADE,
    author_id   BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    body        TEXT NOT NULL DEFAULT '' CHECK (char_length(body) <= 5000),
    -- "Helped": marked by the entry's author (or the item's) or a workshop admin.
    helped_at   TIMESTAMPTZ,
    helped_by   BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    -- One pinned comment per thread, by a workshop admin.
    pinned_at   TIMESTAMPTZ,
    -- Hidden by a workshop admin; deleted by its author (the text goes, the
    -- replies stay under "comment removed").
    hidden_at   TIMESTAMPTZ,
    hidden_by   BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    deleted_at  TIMESTAMPTZ,
    edited_at   TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT says_something CHECK (body <> '' OR deleted_at IS NOT NULL)
);
CREATE INDEX comments_entry_idx ON comments (entry_id, created_at) WHERE entry_id IS NOT NULL;
CREATE INDEX comments_discussion_idx ON comments (asset_id, created_at) WHERE entry_id IS NULL;
CREATE INDEX comments_parent_idx ON comments (parent_id) WHERE parent_id IS NOT NULL;
CREATE INDEX comments_author_idx ON comments (author_id, created_at);

CREATE TABLE comment_likes (
    comment_id BIGINT NOT NULL REFERENCES comments (id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (comment_id, user_id)
);

CREATE TABLE entry_likes (
    entry_id   BIGINT NOT NULL REFERENCES asset_log_entries (id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (entry_id, user_id)
);

-- Reports to the a09f staff (Django Admin).
CREATE TABLE comment_reports (
    id          BIGSERIAL PRIMARY KEY,
    comment_id  BIGINT NOT NULL REFERENCES comments (id) ON DELETE CASCADE,
    reporter_id BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    reason      TEXT NOT NULL DEFAULT '' CHECK (char_length(reason) <= 500),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    resolved_at TIMESTAMPTZ,
    UNIQUE (comment_id, reporter_id)
);

-- +goose Down
DROP TABLE comment_reports;
DROP TABLE entry_likes;
DROP TABLE comment_likes;
DROP TABLE comments;
