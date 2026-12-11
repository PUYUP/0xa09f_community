from django.contrib import admin
from django.contrib.auth.admin import UserAdmin as BaseUserAdmin
from django.urls import reverse
from django.utils.html import format_html

from appdata.models import Profile

from .models import User


@admin.register(User)
class UserAdmin(BaseUserAdmin):
    ordering = ("-date_joined",)
    list_display = ("email", "first_name", "last_name", "is_active", "is_staff", "date_joined")
    search_fields = ("email", "first_name", "last_name")
    fieldsets = (
        (None, {"fields": ("email", "password")}),
        ("Profile", {"fields": ("first_name", "last_name", "platform_profile")}),
        ("Access", {"fields": ("is_active", "is_staff", "is_superuser", "groups", "user_permissions")}),
        ("Dates", {"fields": ("last_login", "date_joined")}),
    )
    add_fieldsets = ((None, {"classes": ("wide",), "fields": ("email", "password1", "password2")}),)
    readonly_fields = ("platform_profile",)

    @admin.display(description="a09f profile")
    def platform_profile(self, obj):
        # Same id in both schemas; no foreign key across them on purpose.
        profile = Profile.objects.filter(user_id=obj.pk).first()
        if profile is None:
            return "Not created yet (made on their first visit to the site)"
        return format_html('<a href="{}">{}</a>', reverse("admin:appdata_profile_change", args=[profile.pk]), str(profile))
