-- +goose Up
-- Profiles count what a person did (reputation): their logbook entries and
-- the help requests their answers solved.
CREATE INDEX asset_log_entries_created_by_idx ON asset_log_entries (created_by, created_at DESC) WHERE created_by IS NOT NULL;
CREATE INDEX help_requests_helped_comment_idx ON help_requests (helped_comment_id) WHERE helped_comment_id IS NOT NULL;
CREATE INDEX comments_helped_author_idx ON comments (author_id) WHERE helped_at IS NOT NULL;

-- +goose Down
DROP INDEX comments_helped_author_idx;
DROP INDEX help_requests_helped_comment_idx;
DROP INDEX asset_log_entries_created_by_idx;
