from django.apps import AppConfig


class AppDataConfig(AppConfig):
    name = "appdata"
    verbose_name = "Platform data"

    def ready(self):
        from . import checks  # noqa: F401  (registers the schema check)
