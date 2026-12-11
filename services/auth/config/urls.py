from django.contrib import admin
from django.http import JsonResponse
from django.urls import include, path

from accounts.admin_security import A09fAdminSite

# Password + authenticator code, with failed attempts limited (admin_security.py).
admin.site.__class__ = A09fAdminSite


def healthz(_request):
    return JsonResponse({"status": "ok"})


urlpatterns = [
    path("healthz", healthz),
    path("admin/", admin.site.urls),
    # Required by allauth even in headless-only mode (provider callbacks).
    path("accounts/", include("allauth.urls")),
    path("_allauth/", include("allauth.headless.urls")),
]
