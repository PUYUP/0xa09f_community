import hmac

from django.conf import settings
from django.http import JsonResponse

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
