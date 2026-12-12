import hmac
import logging
import smtplib
import socket

from django.conf import settings
from django.http import JsonResponse

log = logging.getLogger(__name__)

INTERNAL_PREFIXES = ("/_allauth/",)
HEADER = "X-A09f-Internal"


class InternalOnlyMiddleware:
    """
    The allauth API is called by the SvelteKit server (and later the Flutter
    app through it or a gateway), never directly by browsers. Requests to it
    must carry the shared secret. /admin and /healthz are not affected.
    """

    def __init__(self, get_response):
        self.get_response = get_response
        self.secret = settings.INTERNAL_SECRET.encode()

    def __call__(self, request):
        if request.path.startswith(INTERNAL_PREFIXES):
            supplied = request.headers.get(HEADER, "").encode()
            if not hmac.compare_digest(supplied, self.secret):
                return JsonResponse({"status": 403, "error": "forbidden"}, status=403)
        return self.get_response(request)


# Errors from sending an email: the mail service refused it, or could not be
# reached (network, timeout).
MAIL_ERRORS = (smtplib.SMTPException, ConnectionError, TimeoutError, socket.gaierror)


class MailFailureMiddleware:
    """
    Signing up, logging in by code and resetting a password all send an email.
    When the mail service fails, allauth's view raises; answer the SvelteKit
    server with an allauth-shaped error it can show ("try again in a few
    minutes") instead of a bare 500. With ATOMIC_REQUESTS on the default
    database, whatever the request had written (a new account) is rolled back
    before this runs, so trying again starts clean.
    """

    def __init__(self, get_response):
        self.get_response = get_response

    def __call__(self, request):
        return self.get_response(request)

    def process_exception(self, request, exception):
        if not request.path.startswith(INTERNAL_PREFIXES) or not isinstance(exception, MAIL_ERRORS):
            return None
        log.exception("sending an email failed on %s", request.path)
        return JsonResponse(
            {
                "status": 503,
                "errors": [
                    {
                        "code": "email_unavailable",
                        "message": "We could not send the email just now. Please try again in a few minutes.",
                    }
                ],
            },
            status=503,
        )
