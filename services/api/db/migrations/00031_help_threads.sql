-- +goose Up
-- A help request is a thread in the item's discussion: its first comment
-- says what is stuck, the answers are its replies, and the reply marked as
-- the one that helped solves it. Up to 3 open at once per item (the API
-- checks it): separate problems, separate threads.
ALTER TABLE help_requests ADD COLUMN comment_id BIGINT REFERENCES comments (id) ON DELETE SET NULL;
CREATE UNIQUE INDEX help_requests_comment_uniq ON help_requests (comment_id) WHERE comment_id IS NOT NULL;
DROP INDEX help_requests_open;
CREATE INDEX help_requests_open_idx ON help_requests (asset_id) WHERE closed_at IS NULL;

-- Requests from before: their thread, written by who asked, when asked.
-- (The comment's own Feed row is not added: "asked for help" stands for it.)
ALTER TABLE comments DISABLE TRIGGER activity_on_comment;
WITH made AS (
    INSERT INTO comments (asset_id, author_id, body, created_at)
    SELECT h.asset_id, h.asked_by, h.note, h.asked_at FROM help_requests h WHERE h.comment_id IS NULL
    ORDER BY h.id
    RETURNING id, asset_id, created_at, body
)
UPDATE help_requests h SET comment_id = m.id
FROM made m WHERE h.comment_id IS NULL AND m.asset_id = h.asset_id AND m.created_at = h.asked_at AND m.body = h.note;
ALTER TABLE comments ENABLE TRIGGER activity_on_comment;

-- +goose Down
DROP INDEX help_requests_open_idx;
CREATE UNIQUE INDEX help_requests_open ON help_requests (asset_id) WHERE closed_at IS NULL;
DROP INDEX help_requests_comment_uniq;
ALTER TABLE help_requests DROP COLUMN comment_id;
