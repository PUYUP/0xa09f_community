"""The cache shared by all gunicorn workers, in Postgres."""

from django.core.cache.backends.db import DatabaseCache
from django.db import connections, transaction


class SharedCache(DatabaseCache):
    """Django's database cache, cleaned up without requests blocking each other.

    Django deletes old rows in the middle of whatever request writes to a full
    cache. Requests here are one transaction each, so two of them could each
    hold rows the other wanted: a deadlock, and an error 500 for one of them.
    The cleaning is therefore done once the request's own work is committed,
    and passes over rows that another one is busy with.
    """

    def _cull(self, db, cursor, now, num):
        transaction.on_commit(lambda: self._clean(db, now), using=db, robust=True)

    def _clean(self, db, now):
        connection = connections[db]
        table = connection.ops.quote_name(self._table)
        drop = f"DELETE FROM {table} WHERE cache_key IN (SELECT cache_key FROM {table} %s FOR UPDATE SKIP LOCKED)"
        with connection.cursor() as cursor:
            cursor.execute(drop % "WHERE expires < %s", [now])
            cursor.execute(f"SELECT count(*) FROM {table}")
            over = cursor.fetchone()[0] - self._max_entries
            if over > 0:  # still too many: those that would expire first
                cursor.execute(drop % "ORDER BY expires LIMIT %s", [over + self._max_entries // self._cull_frequency])
