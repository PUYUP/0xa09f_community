-- +goose Up
-- Who besides the Go API may touch schema app:
--   a09f_admin (Django Admin): reads everything, and may UPDATE only the
--     columns that have no side effects in Go (services/auth/appdata). It can
--     never INSERT or DELETE. `manage.py check --database app` (a09f.E104)
--     verifies these grants match what the admin lets staff edit.
--   a09f_auth (Django, internet-facing): nothing. It owns schema auth only.
-- Guarded, so it also runs where a role does not exist (tests, fresh setups).
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'a09f_auth') THEN
    REVOKE ALL ON ALL TABLES IN SCHEMA app FROM a09f_auth;
    REVOKE ALL ON ALL SEQUENCES IN SCHEMA app FROM a09f_auth;
    ALTER DEFAULT PRIVILEGES IN SCHEMA app REVOKE ALL ON TABLES FROM a09f_auth;
    REVOKE ALL ON SCHEMA app FROM a09f_auth;
  END IF;
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'a09f_admin') THEN
    GRANT UPDATE (name, description, visibility, updated_at) ON workshops TO a09f_admin;
    GRANT UPDATE (display_name, handle, bio, updated_at) ON profiles TO a09f_admin;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'a09f_admin') THEN
    REVOKE UPDATE (name, description, visibility, updated_at) ON workshops FROM a09f_admin;
    REVOKE UPDATE (display_name, handle, bio, updated_at) ON profiles FROM a09f_admin;
  END IF;
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'a09f_auth') THEN
    GRANT USAGE ON SCHEMA app TO a09f_auth;
    GRANT SELECT, UPDATE, DELETE ON ALL TABLES IN SCHEMA app TO a09f_auth;
    ALTER DEFAULT PRIVILEGES IN SCHEMA app GRANT SELECT, UPDATE, DELETE ON TABLES TO a09f_auth;
  END IF;
END
$$;
-- +goose StatementEnd
