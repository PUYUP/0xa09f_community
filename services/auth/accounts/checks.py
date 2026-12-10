from django.conf import settings
from django.core.checks import Warning, register


@register()
def google_client_id(app_configs, **kwargs):
    """
    The web app shows "Continue with Google" when ITS GOOGLE_CLIENT_ID is set,
    but this service verifies Google's id_token against ITS OWN client id.
    If only the web app has it, every Google sign-in fails with
    "Invalid token." Warn at start-up instead.
    """
    apps = settings.SOCIALACCOUNT_PROVIDERS.get("google", {}).get("APPS", [])
    if apps and apps[0].get("client_id"):
        return []
    return [
        Warning(
            "GOOGLE_CLIENT_ID is empty for the auth service.",
            hint="Set the same Google client id in the root .env as in apps/web/.env "
            "(and in production in both places), or Google sign-in will fail.",
            id="a09f.W001",
        )
    ]
