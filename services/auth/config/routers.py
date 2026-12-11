"""
The `appdata` models are the Go API's tables (schema `app`), reached through
the `app` database alias with the a09f_admin role (read all, update a few
safe columns). Django never migrates that schema: goose migrations own it.
"""

APP_LABEL = "appdata"
APP_DB = "app"


class AppDataRouter:
    def db_for_read(self, model, **hints):
        return APP_DB if model._meta.app_label == APP_LABEL else None

    def db_for_write(self, model, **hints):
        return APP_DB if model._meta.app_label == APP_LABEL else None

    def allow_relation(self, obj1, obj2, **hints):
        same = (obj1._meta.app_label == APP_LABEL) == (obj2._meta.app_label == APP_LABEL)
        return True if same else None

    def allow_migrate(self, db, app_label, model_name=None, **hints):
        if db == APP_DB:
            return False  # never touch the Go API's schema
        if app_label == APP_LABEL:
            # Unmanaged models: their migration creates nothing, but running it
            # on `default` gives them content types and view permissions.
            return db == "default"
        return None
