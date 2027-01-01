"""
a09f auth service.

Scope is deliberately narrow:
  - identity (signup, email OTP, Google) via django-allauth in headless "app" mode
  - issuing RS256 JWTs that the Go API verifies with the public key
  - Django Admin as the moderation back-office

Everything else (feed, log books, assets, groups...) lives in the Go API.
"""

import os
from pathlib import Path

from django.core.exceptions import ImproperlyConfigured

BASE_DIR = Path(__file__).resolve().parent.parent
REPO_DIR = BASE_DIR.parent.parent


def env(name: str, default: str | None = None) -> str:
    value = os.environ.get(name, default)
    if value is None:
        raise RuntimeError(f"Missing required environment variable: {name}")
    return value


def env_bool(name: str, default: bool = False) -> bool:
    return env(name, str(default)).lower() in {"1", "true", "yes", "on"}


def env_list(name: str, default: str = "") -> list[str]:
    return [v.strip() for v in env(name, default).split(",") if v.strip()]


DEBUG = env_bool("DJANGO_DEBUG", False)
SECRET_KEY = env("DJANGO_SECRET_KEY", "dev-insecure-change-me" if DEBUG else None)
ALLOWED_HOSTS = env_list("DJANGO_ALLOWED_HOSTS", "localhost,127.0.0.1")
CSRF_TRUSTED_ORIGINS = env_list("DJANGO_CSRF_TRUSTED_ORIGINS", "")

# Public URL of the SvelteKit frontend (used in emails).
FRONTEND_URL = env("FRONTEND_URL", "http://localhost:5173").rstrip("/")

# Shared secret: only the SvelteKit server may call /_allauth/*.
INTERNAL_SECRET = env("INTERNAL_SECRET", "dev-internal-secret" if DEBUG else None)

INSTALLED_APPS = [
    "django.contrib.admin",
    "django.contrib.auth",
    "django.contrib.contenttypes",
    "django.contrib.sessions",
    "django.contrib.messages",
    "django.contrib.postgres",  # array columns of the API's tables
    "django.contrib.staticfiles",
    "allauth",
    "allauth.account",
    "allauth.socialaccount",
    "allauth.socialaccount.providers.google",
    "allauth.headless",
    "allauth.usersessions",
    "django_otp",
    "django_otp.plugins.otp_totp",
    "accounts",
    "appdata",
]

MIDDLEWARE = [
    "django.middleware.security.SecurityMiddleware",
    # The admin's CSS and JS (collected into the image), served by gunicorn
    # itself: there is no web server in front of it, only the tunnel.
    "whitenoise.middleware.WhiteNoiseMiddleware",
    "accounts.middleware.InternalOnlyMiddleware",
    # A failed email (signup code, login code, reset): a clear 503, not a 500.
    "accounts.middleware.MailFailureMiddleware",
    "django.contrib.sessions.middleware.SessionMiddleware",
    "django.middleware.common.CommonMiddleware",
    "django.middleware.csrf.CsrfViewMiddleware",
    "django.contrib.auth.middleware.AuthenticationMiddleware",
    "django_otp.middleware.OTPMiddleware",
    "django.contrib.messages.middleware.MessageMiddleware",
    "django.middleware.clickjacking.XFrameOptionsMiddleware",
    "allauth.account.middleware.AccountMiddleware",
]

ROOT_URLCONF = "config.urls"
WSGI_APPLICATION = "config.wsgi.application"

TEMPLATES = [
    {
        "BACKEND": "django.template.backends.django.DjangoTemplates",
        "DIRS": [BASE_DIR / "templates"],
        "APP_DIRS": True,
        "OPTIONS": {
            "context_processors": [
                "django.template.context_processors.request",
                "django.contrib.auth.context_processors.auth",
                "django.contrib.messages.context_processors.messages",
            ],
        },
    },
]

# PostgreSQL: Django owns the `auth` schema only. The Go API owns `app`.
# The development server answers each connection in a thread of its own, so a
# connection kept open is never used again, only held: none are kept there.
CONN_MAX_AGE = 0 if DEBUG else 60

DATABASES = {
    "default": {
        "ENGINE": "django.db.backends.postgresql",
        "HOST": env("DB_HOST", "localhost"),
        "PORT": env("DB_PORT", "5433"),
        "NAME": env("DB_NAME", "a09f"),
        "USER": env("DB_USER", "a09f_auth"),
        "PASSWORD": env("DB_PASSWORD", "a09f_auth" if DEBUG else None),
        "OPTIONS": {"options": "-c search_path=auth"},
        "CONN_MAX_AGE": CONN_MAX_AGE,
        # Each request in one transaction: a sign-up whose code email fails
        # leaves no half-made account behind (see MailFailureMiddleware).
        "ATOMIC_REQUESTS": True,
    },
    # The Go API's tables, for Django Admin (appdata), through the a09f_admin
    # role: reads everything, may update only the columns that are safe to
    # edit. See config/routers.py and services/api/db/migrations/00007.
    "app": {
        "ENGINE": "django.db.backends.postgresql",
        "HOST": env("DB_HOST", "localhost"),
        "PORT": env("DB_PORT", "5433"),
        "NAME": env("DB_NAME", "a09f"),
        "USER": env("ADMIN_DB_USER", "a09f_admin"),
        "PASSWORD": env("ADMIN_DB_PASSWORD", "a09f_admin" if DEBUG else None),
        "OPTIONS": {"options": "-c search_path=app"},
        "CONN_MAX_AGE": CONN_MAX_AGE,
    },
}
DATABASE_ROUTERS = ["config.routers.AppDataRouter"]

# Shared by all gunicorn workers, so login rate limits (allauth's and the
# admin's) count every attempt, not one worker's share. Table created by
# accounts/migrations/0002_cache_table.py.
CACHES = {
    "default": {
        "BACKEND": "config.cache.SharedCache",
        "LOCATION": "django_cache",
        # Django's own limit is 300, past which rate limits still counting
        # would be thrown away.
        "OPTIONS": {"MAX_ENTRIES": 10_000},
    }
}

# Django Admin: a time-based code (TOTP) is required on top of the password
# (accounts/admin_security.py). Add a staff member's authenticator with
# `manage.py totp_setup <email>`.
OTP_TOTP_ISSUER = "a09f admin"
# Failed admin logins allowed per 15 minutes, per account and per address.
ADMIN_LOGIN_FAILURES_PER_ACCOUNT = 5
ADMIN_LOGIN_FAILURES_PER_ADDRESS = 20

AUTH_USER_MODEL = "accounts.User"
DEFAULT_AUTO_FIELD = "django.db.models.BigAutoField"

AUTHENTICATION_BACKENDS = [
    "django.contrib.auth.backends.ModelBackend",
    "allauth.account.auth_backends.AuthenticationBackend",
]

# Friendly rules: 8+ characters with a letter and a number. Symbols optional.
# Common passwords ("password1") and ones resembling the email are refused.
AUTH_PASSWORD_VALIDATORS = [
    {"NAME": "django.contrib.auth.password_validation.UserAttributeSimilarityValidator"},
    {
        "NAME": "django.contrib.auth.password_validation.MinimumLengthValidator",
        "OPTIONS": {"min_length": 8},
    },
    {"NAME": "django.contrib.auth.password_validation.CommonPasswordValidator"},
    {"NAME": "accounts.validators.LettersAndNumbersValidator"},
]

LANGUAGE_CODE = "en-us"
TIME_ZONE = "UTC"  # store UTC; render in each member's own time zone
USE_I18N = True
USE_TZ = True

STATIC_URL = "static/"
STATIC_ROOT = BASE_DIR / "staticfiles"  # collected in the image build, served by WhiteNoise

# --- Email ------------------------------------------------------------------
# Dev: Mailpit catches everything (http://localhost:8025).
EMAIL_HOST = env("EMAIL_HOST", "localhost")
EMAIL_PORT = int(env("EMAIL_PORT", "1025"))
EMAIL_HOST_USER = env("EMAIL_HOST_USER", "")
EMAIL_HOST_PASSWORD = env("EMAIL_HOST_PASSWORD", "")
EMAIL_USE_TLS = env_bool("EMAIL_USE_TLS", False)
DEFAULT_FROM_EMAIL = env("DEFAULT_FROM_EMAIL", "a09f <no-reply@a09f.local>")

# --- allauth: email + password, email codes, Google ---------------------------
# Signup:  email -> verification code -> set a password (web: /signup/password)
# Login:   email + password, or a one-time code by email, or Google
# Forgot:  code by email -> new password (logs the member in)
SITE_NAME = env("SITE_NAME", "a09f")
ACCOUNT_ADAPTER = "accounts.adapter.A09fAccountAdapter"
ACCOUNT_USER_MODEL_USERNAME_FIELD = None
ACCOUNT_LOGIN_METHODS = {"email"}
ACCOUNT_SIGNUP_FIELDS = ["email*"]  # password is set right after verification
ACCOUNT_UNIQUE_EMAIL = True
ACCOUNT_EMAIL_VERIFICATION = "mandatory"
ACCOUNT_EMAIL_VERIFICATION_BY_CODE_ENABLED = True  # OTP on signup
ACCOUNT_LOGIN_BY_CODE_ENABLED = True  # OTP on login
ACCOUNT_LOGIN_BY_CODE_REQUIRED = False
ACCOUNT_PASSWORD_RESET_BY_CODE_ENABLED = True
ACCOUNT_LOGIN_ON_PASSWORD_RESET = True
# Setting the first password needs a "recent" login. 5 minutes (the default)
# is too short for someone reading the rules slowly after verifying.
ACCOUNT_REAUTHENTICATION_TIMEOUT = 30 * 60
ACCOUNT_PREVENT_ENUMERATION = True
ACCOUNT_RATE_LIMITS = {
    "login": "30/m/ip",  # allauth applies this one per IP only
    "login_failed": "10/m/ip,5/5m/key",  # password guessing: 5 misses per email per 5 min
    "signup": "20/m/ip",
    "confirm_email": "1/3m/key",
    "reset_password": "20/m/ip,5/5m/key",
    "change_password": "10/m/user",
}
if DEBUG:
    # Locally every request comes from 127.0.0.1, and `make smoke` signs up and
    # logs in dozens of test members a minute. Lift only the per-IP limits; the
    # per-email ("key") and per-user limits stay as in production.
    ACCOUNT_RATE_LIMITS.update({
        "login": "1000/m/ip",
        "login_failed": "1000/m/ip,5/5m/key",
        "signup": "1000/m/ip",
        "reset_password": "1000/m/ip,5/5m/key",
    })
ACCOUNT_EMAIL_SUBJECT_PREFIX = "[a09f] "

SOCIALACCOUNT_EMAIL_AUTHENTICATION = True  # Google login with an existing email
SOCIALACCOUNT_EMAIL_AUTHENTICATION_AUTO_CONNECT = True
SOCIALACCOUNT_EMAIL_VERIFICATION = "none"  # Google already verified it
SOCIALACCOUNT_PROVIDERS = {
    "google": {
        "APPS": [
            {
                "client_id": env("GOOGLE_CLIENT_ID", ""),
                "secret": env("GOOGLE_CLIENT_SECRET", ""),
                "key": "",
            }
        ],
        "SCOPE": ["profile", "email"],
        "VERIFIED_EMAIL": True,
    }
}

# --- allauth headless + JWT ---------------------------------------------------
HEADLESS_ONLY = True
HEADLESS_CLIENTS = ("app",)  # SvelteKit server now, Flutter later: same flow
HEADLESS_TOKEN_STRATEGY = "accounts.tokens.A09fJWTTokenStrategy"
HEADLESS_JWT_ALGORITHM = "RS256"
JWT_PRIVATE_KEY_FILE = Path(
    env("JWT_PRIVATE_KEY_FILE", str(REPO_DIR / "secrets" / "jwt_private.pem"))
)
# Empty until `manage.py gen_jwt_keys` has run; token issuance fails loudly then.
HEADLESS_JWT_PRIVATE_KEY = (
    JWT_PRIVATE_KEY_FILE.read_text() if JWT_PRIVATE_KEY_FILE.exists() else ""
)
# Short-lived: the Go API checks tokens without calling back here, so a
# logged-out or deactivated account keeps API access until its token expires.
HEADLESS_JWT_ACCESS_TOKEN_EXPIRES_IN = int(env("JWT_ACCESS_TTL", "300"))  # 5 min
HEADLESS_JWT_REFRESH_TOKEN_EXPIRES_IN = int(env("JWT_REFRESH_TTL", str(60 * 60 * 24 * 30)))
# No rotation: with SSR, a browser can fire overlapping requests that all see an
# expired access token and refresh at once. With rotation only the first wins
# and the others log the member out at random. The refresh token lives only in
# an httpOnly cookie owned by the SvelteKit server, and dies on logout or when
# the session is revoked, so a stable refresh token is the safer trade-off.
HEADLESS_JWT_ROTATE_REFRESH_TOKEN = False
HEADLESS_JWT_STATEFUL_VALIDATION_ENABLED = False

JWT_ISSUER = env("JWT_ISSUER", "a09f-auth")
JWT_AUDIENCE = env("JWT_AUDIENCE", "a09f-api")

HEADLESS_FRONTEND_URLS = {
    "account_confirm_email": f"{FRONTEND_URL}/signup/verify?key={{key}}",
    "account_reset_password": f"{FRONTEND_URL}/reset-password",
    "account_reset_password_from_key": f"{FRONTEND_URL}/login?reset={{key}}",
    "account_signup": f"{FRONTEND_URL}/signup",
    "socialaccount_login_error": f"{FRONTEND_URL}/login?error=social",
}

# Sessions back the refresh tokens; keep them as long as refresh tokens live.
SESSION_COOKIE_AGE = HEADLESS_JWT_REFRESH_TOKEN_EXPIRES_IN

if not DEBUG:
    SECURE_PROXY_SSL_HEADER = ("HTTP_X_FORWARDED_PROTO", "https")
    SESSION_COOKIE_SECURE = True
    CSRF_COOKIE_SECURE = True
    # HTTPS only. /healthz is exempt: Docker checks it over plain HTTP inside
    # the network. HSTS covers this host only (no includeSubDomains/preload,
    # which are hard to undo); raise or lower with SECURE_HSTS_SECONDS.
    SECURE_SSL_REDIRECT = True
    SECURE_REDIRECT_EXEMPT = [r"^healthz$"]
    SECURE_HSTS_SECONDS = int(env("SECURE_HSTS_SECONDS", str(60 * 60 * 24 * 365)))
    SECURE_REFERRER_POLICY = "strict-origin-when-cross-origin"

    # The development values in .env.example and deploy/compose.yml are
    # public; refuse to run production with them (or with no real secret).
    _DEV_VALUES = {
        "DJANGO_SECRET_KEY": ("dev-insecure-change-me",),
        "INTERNAL_SECRET": ("dev-internal-secret",),
        "DB_PASSWORD": ("a09f_auth",),
        "ADMIN_DB_PASSWORD": ("a09f_admin",),
    }
    _MIN_LENGTH = {"DJANGO_SECRET_KEY": 40, "INTERNAL_SECRET": 32}
    for _name, _dev in _DEV_VALUES.items():
        _value = os.environ.get(_name, "")
        if _value in _dev or len(_value) < _MIN_LENGTH.get(_name, 12):
            raise ImproperlyConfigured(
                f"{_name} is a development value or too short. Set a strong secret for production "
                f"(at least {_MIN_LENGTH.get(_name, 12)} characters)."
            )

LOGGING = {
    "version": 1,
    "disable_existing_loggers": False,
    "handlers": {"console": {"class": "logging.StreamHandler"}},
    "root": {"handlers": ["console"], "level": "INFO"},
}
