#!/bin/sh
# Runs once, on first start of an empty Postgres volume.
#
#   schema auth  -> owned by a09f_auth (Django: users, allauth, sessions, admin)
#   schema app   -> owned by a09f_api  (Go: feed, activity, log books, assets...)
#
# Django Admin is the moderation back-office, so a09f_auth may read and
# update app tables; the Go API never touches the auth schema.
set -eu

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<SQL
CREATE ROLE a09f_auth LOGIN PASSWORD '${A09F_AUTH_DB_PASSWORD}';
CREATE ROLE a09f_api  LOGIN PASSWORD '${A09F_API_DB_PASSWORD}';

REVOKE CREATE ON SCHEMA public FROM PUBLIC;

CREATE SCHEMA auth AUTHORIZATION a09f_auth;
CREATE SCHEMA app  AUTHORIZATION a09f_api;

ALTER ROLE a09f_auth SET search_path = auth;
ALTER ROLE a09f_api  SET search_path = app;

-- Moderation access from Django Admin to tables the Go API creates later.
GRANT USAGE ON SCHEMA app TO a09f_auth;
ALTER DEFAULT PRIVILEGES FOR ROLE a09f_api IN SCHEMA app
  GRANT SELECT, UPDATE, DELETE ON TABLES TO a09f_auth;
SQL
