#!/usr/bin/env bash
# Put a backup back into an empty database (a new server, or a test of one):
#
#   bash deploy/restore.sh backups/a09f-<time>.sql.gz
#
# Start only postgres first ($C up -d postgres): it makes the roles and the
# two empty schemas. Refuses a database that holds anything. The dump says
# nothing about owners, so everything is given back to the role whose schema
# it is in; without that the API and the auth service may not touch their own
# tables. Then the admin's rights, and the counts to compare.
set -euo pipefail

file="$(cd "$(dirname "${1:?Which backup? bash deploy/restore.sh backups/a09f-<time>.sql.gz}")" && pwd)/$(basename "$1")"
cd "$(dirname "$0")"
db="${RESTORE_DB:-a09f}"
if [ -n "${RESTORE_PSQL:-}" ]; then
	read -r -a psql <<<"$RESTORE_PSQL" # another way in, for a test
else
	psql=(docker compose -f compose.prod.yml --env-file .env.prod exec -T postgres psql -U postgres)
fi
run() { "${psql[@]}" -v ON_ERROR_STOP=1 -q -At -d "$db" "$@"; }

gzip -t "$file"
tables="$(run -c "SELECT count(*) FROM pg_tables WHERE schemaname IN ('auth', 'app')" </dev/null)"
if [ "$tables" != 0 ]; then
	echo "The database $db has $tables tables already. This only fills an empty one: nothing was changed." >&2
	exit 1
fi

# The schemas are in the dump too: those made with the roles are empty, and go first.
{
	echo 'DROP SCHEMA IF EXISTS auth, app CASCADE;'
	gunzip -c "$file"
	cat <<'SQL'
DO $$
DECLARE
	s record;
	o record;
BEGIN
	FOR s IN SELECT * FROM (VALUES ('auth', 'a09f_auth'), ('app', 'a09f_api')) v (name, role) LOOP
		EXECUTE format('ALTER SCHEMA %I OWNER TO %I', s.name, s.role);
		-- Tables and views; a sequence that belongs to a column goes with its table.
		FOR o IN SELECT c.relname, c.relkind FROM pg_class c WHERE c.relnamespace = s.name::regnamespace AND c.relkind IN ('r', 'p', 'v', 'm', 'f')
			OR (c.relnamespace = s.name::regnamespace AND c.relkind = 'S' AND NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.objid = c.oid AND d.classid = 'pg_class'::regclass AND d.deptype IN ('a', 'i'))) LOOP
			EXECUTE format('ALTER %s %I.%I OWNER TO %I', CASE o.relkind WHEN 'v' THEN 'VIEW' WHEN 'm' THEN 'MATERIALIZED VIEW' WHEN 'S' THEN 'SEQUENCE' WHEN 'f' THEN 'FOREIGN TABLE' ELSE 'TABLE' END, s.name, o.relname, s.role);
		END LOOP;
		FOR o IN SELECT p.oid::regprocedure AS name FROM pg_proc p WHERE p.pronamespace = s.name::regnamespace AND NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.objid = p.oid AND d.deptype = 'e') LOOP
			EXECUTE format('ALTER ROUTINE %s OWNER TO %I', o.name, s.role);
		END LOOP;
		FOR o IN SELECT t.oid::regtype AS name FROM pg_type t WHERE t.typnamespace = s.name::regnamespace AND t.typtype IN ('e', 'd') LOOP
			EXECUTE format('ALTER TYPE %s OWNER TO %I', o.name, s.role);
		END LOOP;
	END LOOP;
END
$$;
SQL
} | run -1 >/dev/null

if [ -z "${RESTORE_PSQL:-}" ]; then
	docker compose -f compose.prod.yml --env-file .env.prod exec -T postgres sh /docker-entrypoint-initdb.d/02-admin-role.sh >/dev/null
fi
echo "Restored $(basename "$file") into $db:"
run -F ' ' -c "SELECT 'workshops', count(*) FROM app.workshops UNION ALL SELECT 'items', count(*) FROM app.assets UNION ALL SELECT 'posts and entries', count(*) FROM app.contents UNION ALL SELECT 'accounts', count(*) FROM auth.users" </dev/null
