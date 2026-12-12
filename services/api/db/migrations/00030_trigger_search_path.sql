-- +goose Up
-- The Feed's triggers find their tables in the app's schema whoever writes
-- (a session without it on its search_path, e.g. psql or the admin, would
-- otherwise fail to insert an entry, comment, item or help request).
ALTER FUNCTION activity_on_asset() SET search_path FROM CURRENT;
ALTER FUNCTION activity_on_entry() SET search_path FROM CURRENT;
ALTER FUNCTION activity_on_comment() SET search_path FROM CURRENT;
ALTER FUNCTION activity_on_help_request() SET search_path FROM CURRENT;

-- +goose Down
ALTER FUNCTION activity_on_asset() RESET search_path;
ALTER FUNCTION activity_on_entry() RESET search_path;
ALTER FUNCTION activity_on_comment() RESET search_path;
ALTER FUNCTION activity_on_help_request() RESET search_path;
