"""
Django Admin sign-in hardening:
  - a TOTP code is required on top of the password (django-otp's
    OTPAdminSite), so a leaked staff password alone is not enough;
  - failed attempts are limited per account and per address, using the shared
    cache, so passwords cannot be guessed at speed.
allauth's rate limits do not cover the admin login form, hence this.
"""

from functools import wraps

from django.conf import settings
from django.core.cache import cache
from django.http import HttpResponse
from django_otp.admin import OTPAdminSite

WINDOW = 15 * 60  # seconds


def client_address(request) -> str:
    # Behind the Cloudflare tunnel the real address is in CF-Connecting-IP;
    # the auth port is published on 127.0.0.1 only, so it cannot be forged
    # from outside.
    return request.META.get("HTTP_CF_CONNECTING_IP") or request.META.get("REMOTE_ADDR", "")


def _keys(request):
    account = request.POST.get("username", "").strip().lower()
    return f"admin-login:account:{account}", f"admin-login:address:{client_address(request)}"


def _too_many(request) -> bool:
    account_key, address_key = _keys(request)
    return (cache.get(account_key, 0) >= settings.ADMIN_LOGIN_FAILURES_PER_ACCOUNT
            or cache.get(address_key, 0) >= settings.ADMIN_LOGIN_FAILURES_PER_ADDRESS)


def _count_failure(request):
    for key in _keys(request):
        cache.add(key, 0, WINDOW)
        try:
            cache.incr(key)
        except ValueError:  # expired between add and incr
            cache.set(key, 1, WINDOW)


# Not failures: the right password, with the authenticator code asked for
# next (sign-in has two steps), or a code challenge being sent.
NOT_FAILURES = {"token_required", "challenge_message"}


def _failed(response) -> bool:
    """A wrong password or a wrong code, as opposed to the next step of sign-in."""
    form = (getattr(response, "context_data", None) or {}).get("form")
    if form is None or not form.errors:
        return False
    codes = {e.code for errors in form.errors.as_data().values() for e in errors}
    return bool(codes - NOT_FAILURES)


def limit_failed_logins(login_view):
    @wraps(login_view)
    def view(request, *args, **kwargs):
        if request.method != "POST":
            return login_view(request, *args, **kwargs)
        if _too_many(request):
            return HttpResponse(
                "Too many failed sign-in attempts. Please wait 15 minutes and try again.",
                status=429,
                content_type="text/plain; charset=utf-8",
            )
        response = login_view(request, *args, **kwargs)
        if response.status_code == 200 and _failed(response):
            _count_failure(request)
        elif response.status_code in (301, 302):  # signed in
            cache.delete(_keys(request)[0])
        return response

    return view


class A09fAdminSite(OTPAdminSite):
    site_header = "a09f admin"
    site_title = "a09f admin"

    def login(self, request, extra_context=None):
        return limit_failed_logins(super().login)(request, extra_context)
