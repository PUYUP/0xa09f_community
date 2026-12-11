"""
Runs with `python manage.py check --database app` (part of `make check`):
  a09f.E101-E103  the appdata models match the Go API's live schema
  a09f.E104       a09f_admin may UPDATE exactly the columns staff can edit
                  (models.EDITABLE + updated_at), and never INSERT or DELETE
  a09f.E105       Django's own role (a09f_auth) has no access to schema app
"""

from django.apps import apps
from django.core.checks import Error, Tags, Warning, register
from django.db import connections

from config.routers import APP_DB, APP_LABEL

from .models import EDITABLE, TOUCHED


@register(Tags.database)
def appdata_matches_schema(app_configs=None, databases=None, **kwargs):
    if not databases or APP_DB not in databases:
        return []
    problems = []
    with connections[APP_DB].cursor() as cur:
        for model in apps.get_app_config(APP_LABEL).get_models():
            table = model._meta.db_table
            cur.execute(
                "SELECT column_name, is_nullable = 'YES' FROM information_schema.columns "
                "WHERE table_schema = 'app' AND table_name = %s",
                [table],
            )
            live = dict(cur.fetchall())
            if not live:
                problems.append(Error(f"Table app.{table} does not exist or a09f_admin cannot read it.", obj=model, id="a09f.E101"))
                continue
            fields = {f.column: f for f in model._meta.concrete_fields if f.column}
            for column, field in fields.items():
                if column not in live:
                    problems.append(Error(f"{model.__name__}.{field.name}: column {column} is not in app.{table}.", obj=model, id="a09f.E102"))
                elif field.null != live[column]:
                    problems.append(
                        Error(
                            f"{model.__name__}.{field.name}: null={field.null} but the column is "
                            f"{'nullable' if live[column] else 'NOT NULL'}.",
                            obj=model,
                            id="a09f.E103",
                        )
                    )
            for column in sorted(set(live) - set(fields)):
                problems.append(
                    Warning(
                        f"app.{table}.{column} is not in {model.__name__}: add it so Django Admin shows it.",
                        obj=model,
                        id="a09f.W101",
                    )
                )
    return problems


@register(Tags.database)
def admin_grants_match_editable(app_configs=None, databases=None, **kwargs):
    if not databases or APP_DB not in databases:
        return []
    problems = []
    with connections[APP_DB].cursor() as cur:
        for model in apps.get_app_config(APP_LABEL).get_models():
            table = model._meta.db_table
            cur.execute(
                "SELECT has_table_privilege(%s, 'INSERT'), has_table_privilege(%s, 'DELETE')",
                [f"app.{table}", f"app.{table}"],
            )
            can_insert, can_delete = cur.fetchone()
            if can_insert or can_delete:
                problems.append(Error(f"a09f_admin may INSERT or DELETE in app.{table}; it must not.", obj=model, id="a09f.E104"))
            cur.execute(
                "SELECT column_name FROM information_schema.columns "
                "WHERE table_schema = 'app' AND table_name = %s AND has_column_privilege(%s, column_name, 'UPDATE')",
                [table, f"app.{table}"],
            )
            granted = {row[0] for row in cur.fetchall()}
            wanted = set(EDITABLE.get(table, ())) | ({TOUCHED} if table in EDITABLE else set())
            if granted != wanted:
                problems.append(
                    Error(
                        f"a09f_admin may UPDATE {sorted(granted) or 'nothing'} in app.{table}, but staff may edit "
                        f"{sorted(wanted) or 'nothing'}. Align goose migration grants with appdata.models.EDITABLE.",
                        obj=model,
                        id="a09f.E104",
                    )
                )
    with connections["default"].cursor() as cur:
        cur.execute("SELECT has_schema_privilege('app', 'USAGE')")
        if cur.fetchone()[0]:
            problems.append(Error("Django's role (a09f_auth) can use schema app; it must only touch schema auth.", id="a09f.E105"))
    return problems
