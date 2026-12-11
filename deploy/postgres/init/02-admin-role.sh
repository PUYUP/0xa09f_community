#!/bin/sh
# The Django Admin back-office reads the Go API's tables through its own
# role, a09f_admin: SELECT on everything, UPDATE on a few columns that are
# safe to edit (granted by goose migration 00007, repeated below for a role
# created after that migration ran), never INSERT or DELETE.
#
# Runs on first start of an empty volume; safe to run again on an existing
# one with `make admin-role` (it only creates what is missing).
set -eu

psql -v ON_ERROR_STOP=1 -v pw="${A09F_ADMIN_DB_PASSWORD}" --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<'SQL'
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'a09f_admin') THEN
    CREATE ROLE a09f_admin;
  END IF;
END
$$;
ALTER ROLE a09f_admin LOGIN PASSWORD :'pw';
ALTER ROLE a09f_admin SET search_path = app;
ALTER ROLE a09f_admin RESET default_transaction_read_only;

GRANT USAGE ON SCHEMA app TO a09f_admin;
GRANT SELECT ON ALL TABLES IN SCHEMA app TO a09f_admin;
-- Tables the Go API creates later.
ALTER DEFAULT PRIVILEGES FOR ROLE a09f_api IN SCHEMA app GRANT SELECT ON TABLES TO a09f_admin;

-- Same as goose migration 00007 (keep in sync; Django check a09f.E104 verifies).
DO $$
BEGIN
  IF to_regclass('app.workshops') IS NOT NULL THEN
    GRANT UPDATE (name, description, visibility, updated_at) ON app.workshops TO a09f_admin;
  END IF;
  IF to_regclass('app.profiles') IS NOT NULL THEN
    GRANT UPDATE (display_name, handle, bio, updated_at) ON app.profiles TO a09f_admin;
  END IF;
END
$$;
SQL
