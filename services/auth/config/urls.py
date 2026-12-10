from django.contrib import admin
from django.http import JsonResponse
from django.urls import include, path

admin.site.site_header = "a09f admin"
admin.site.site_title = "a09f admin"


def healthz(_request):
    return JsonResponse({"status": "ok"})


urlpatterns = [
    path("healthz", healthz),
    path("admin/", admin.site.urls),
    # Required by allauth even in headless-only mode (provider callbacks).
    path("accounts/", include("allauth.urls")),
    path("_allauth/", include("allauth.headless.urls")),
]
