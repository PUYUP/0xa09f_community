from typing import Any

# allauth's PEM loader (core.internal.jwkkit) reaches for
# cryptography.hazmat.primitives.serialization without importing the
# submodule, so token issuance fails with AttributeError unless something else
# imported it first. Import it explicitly; harmless once allauth fixes it.
import cryptography.hazmat.primitives.serialization  # noqa: F401
from django.conf import settings
from django.contrib.auth.base_user import AbstractBaseUser

from allauth.headless.tokens.strategies.jwt.strategy import JWTTokenStrategy


class A09fJWTTokenStrategy(JWTTokenStrategy):
    """
    allauth's built-in JWT strategy plus the claims the Go API checks.

    Reserved claims (sub, sid, jti, iat, exp, token_use) are set by allauth.
    Keep this payload small: it travels with every API request.
    """

    def get_claims(self, user: AbstractBaseUser) -> dict[str, Any]:
        return {
            "iss": settings.JWT_ISSUER,
            "aud": settings.JWT_AUDIENCE,
            "email": user.email,
            "staff": bool(user.is_staff),
        }
