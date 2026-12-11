#!/bin/sh
# Runs once, on first start of an empty Postgres volume.
#
#   schema auth  -> owned by a09f_auth (Django: users, allauth, sessions, admin)
#   schema app   -> owned by a09f_api  (Go: feed, activity, log books, assets...)
#
# Each service touches its own schema only. Django Admin reads the Go API's
# tables through a separate, restricted role (02-admin-role.sh).
set -eu

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<SQL
CREATE ROLE a09f_auth LOGIN PASSWORD '${A09F_AUTH_DB_PASSWORD}';
CREATE ROLE a09f_api  LOGIN PASSWORD '${A09F_API_DB_PASSWORD}';

REVOKE CREATE ON SCHEMA public FROM PUBLIC;

CREATE SCHEMA auth AUTHORIZATION a09f_auth;
CREATE SCHEMA app  AUTHORIZATION a09f_api;

ALTER ROLE a09f_auth SET search_path = auth;
ALTER ROLE a09f_api  SET search_path = app;

SQL
