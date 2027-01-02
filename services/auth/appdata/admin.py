"""
Django Admin for the Go API's data. Staff can see everything, and change
only what is safe: fields with no side effects in Go (models.EDITABLE),
checked with the same rules as the site (rules.py). Everything else is
refused, here and by the database (a09f_admin's grants). Changes with side
effects (transfer ownership, delete a workshop, cancel an invitation...)
are not possible here; when needed they will be admin actions that call the
Go API, so its rules stay in one place.
"""

from django import forms
from django.conf import settings
from django.contrib import admin
from django.db.models import Count, OuterRef, Subquery
from django.urls import reverse
from django.utils.formats import date_format
from django.utils.html import format_html, format_html_join
from django.utils import timezone
from django.utils.timezone import localtime

from . import rules
from .models import (
    EDITABLE,
    TOUCHED,
    Comment,
    MessageReport,
    Notification,
    NotificationPreference,
    Profile,
    Report,
    Workshop,
    WorkshopInvitation,
    WorkshopMember,
)


class ReadOnlyAdmin(admin.ModelAdmin):
    """View only: no add, change or delete (the database refuses them too)."""

    def has_add_permission(self, request):
        return False

    def has_change_permission(self, request, obj=None):
        return False

    def has_delete_permission(self, request, obj=None):
        return False


class SafeEditAdmin(ReadOnlyAdmin):
    """
    Only the columns in models.EDITABLE can be changed; the rest is shown
    read-only. Saving writes just the changed columns (plus updated_at): the
    database refuses any other column from a09f_admin.
    """

    def editable(self):
        return EDITABLE[self.model._meta.db_table]

    def has_change_permission(self, request, obj=None):
        return request.user.has_perm(f"{self.model._meta.app_label}.change_{self.model._meta.model_name}")

    def get_readonly_fields(self, request, obj=None):
        return [f for f in self.fields if f not in self.editable()]

    def save_model(self, request, obj, form, change):
        changed = [f for f in form.changed_data if f in self.editable()]
        if not changed:
            return
        setattr(obj, TOUCHED, timezone.now())
        obj.save(update_fields=[*changed, TOUCHED])


def profile_link(profile):
    if profile is None:
        return "—"
    return format_html('<a href="{}">{}</a>', reverse("admin:appdata_profile_change", args=[profile.pk]), str(profile))


def workshop_link(workshop):
    return format_html('<a href="{}">{}</a>', reverse("admin:appdata_workshop_change", args=[workshop.pk]), workshop.name)


def when(dt):
    """Dates inside the small tables, formatted like the rest of the admin."""
    return date_format(localtime(dt), "DATETIME_FORMAT") if dt else "—"


def table(headers, rows):
    """A small read-only table inside a change page."""
    if not rows:
        return "—"
    head = format_html_join("", "<th>{}</th>", ((h,) for h in headers))
    body = format_html_join("", "<tr>{}</tr>", ((format_html_join("", "<td>{}</td>", ((c,) for c in r)),) for r in rows))
    return format_html("<table><thead><tr>{}</tr></thead><tbody>{}</tbody></table>", head, body)


class ProfileForm(forms.ModelForm):
    class Meta:
        model = Profile
        fields = EDITABLE["profiles"]
        widgets = {"bio": forms.Textarea(attrs={"rows": 4, "maxlength": 300})}
        error_messages = {"handle": {"unique": "That handle is already taken."}}
        help_texts = {
            "handle": "3 to 30 lowercase letters, numbers or underscores. Changing it changes their profile address.",
            "display_name": "Up to 50 characters. Leave empty to show the @handle.",
        }

    def clean_display_name(self):
        return rules.clean_display_name(self.cleaned_data["display_name"])

    def clean_handle(self):
        return rules.clean_handle(self.cleaned_data["handle"])

    def clean_bio(self):
        return rules.clean_bio(self.cleaned_data["bio"])


@admin.register(Profile)
class ProfileAdmin(SafeEditAdmin):
    form = ProfileForm
    list_display = ("handle", "display_name", "email", "created_at", "last_seen_at")
    search_fields = ("handle", "display_name", "email")
    date_hierarchy = "created_at"
    fields = (
        "user_id", "account", "handle", "display_name", "bio", "email",
        "created_at", "updated_at", "last_seen_at", "public_page", "workshops", "notification_settings",
    )

    @admin.display(description="Account (sign-in)")
    def account(self, obj):
        return format_html('<a href="{}">Open the account</a>', reverse("admin:accounts_user_change", args=[obj.user_id]))

    @admin.display(description="Public page")
    def public_page(self, obj):
        url = f"{settings.FRONTEND_URL}/u/{obj.handle}"
        return format_html('<a href="{}" target="_blank" rel="noopener">{}</a>', url, url)

    @admin.display(description="Workshops")
    def workshops(self, obj):
        rows = obj.memberships.select_related("workshop").order_by("workshop__name")
        return table(["Workshop", "Role", "Joined"], [(workshop_link(m.workshop), m.get_role_display(), when(m.joined_at)) for m in rows])

    @admin.display(description="Email notifications changed from the default")
    def notification_settings(self, obj):
        rows = NotificationPreference.objects.filter(user_id=obj.user_id).order_by("kind")
        return table(["Kind", "Channel", "On"], [(p.kind, p.channel, "yes" if p.enabled else "no") for p in rows])


owner_handle = Subquery(
    WorkshopMember.objects.filter(workshop_id=OuterRef("pk"), role="owner").values("user__handle")[:1]
)


class WorkshopForm(forms.ModelForm):
    class Meta:
        model = Workshop
        fields = EDITABLE["workshops"]
        widgets = {"description": forms.Textarea(attrs={"rows": 5, "maxlength": 2000})}

    def clean_name(self):
        return rules.clean_workshop_name(self.cleaned_data["name"])

    def clean_description(self):
        return rules.clean_workshop_description(self.cleaned_data["description"])


@admin.register(Workshop)
class WorkshopAdmin(SafeEditAdmin):
    form = WorkshopForm
    list_display = ("name", "slug", "visibility", "owner", "people", "created_at")
    list_filter = ("visibility",)
    search_fields = ("name", "slug", "description")
    date_hierarchy = "created_at"
    fields = (
        "name", "slug", "description", "visibility", "show_parts", "show_hours", "demo", "owner", "created_by", "logo_key",
        "created_at", "updated_at", "on_site", "member_list", "invitation_list",
    )

    def get_queryset(self, request):
        return super().get_queryset(request).annotate(owner_handle=owner_handle, people=Count("members"))

    @admin.display(description="Owner", ordering="owner_handle")
    def owner(self, obj):
        return f"@{obj.owner_handle}" if obj.owner_handle else "—"

    @admin.display(description="People", ordering="people")
    def people(self, obj):
        return obj.people

    @admin.display(description="On the site")
    def on_site(self, obj):
        url = f"{settings.FRONTEND_URL}/workshops/{obj.slug}"
        return format_html('<a href="{}" target="_blank" rel="noopener">{}</a>', url, url)

    @admin.display(description="Members")
    def member_list(self, obj):
        rows = obj.members.select_related("user").order_by("joined_at")
        return table(["Person", "Role", "Joined"], [(profile_link(m.user), m.get_role_display(), when(m.joined_at)) for m in rows])

    @admin.display(description="Invitations")
    def invitation_list(self, obj):
        rows = obj.invitations.select_related("invited_by")[:50]
        return table(
            ["Email", "Role", "Status", "Invited by", "Sent", "Valid until"],
            [(i.email, i.get_role_display(), i.get_status_display(), profile_link(i.invited_by), when(i.created_at), when(i.expires_at)) for i in rows],
        )


@admin.register(WorkshopInvitation)
class WorkshopInvitationAdmin(ReadOnlyAdmin):
    list_display = ("email", "workshop", "role", "status", "invited_by", "created_at", "expires_at")
    list_filter = ("status", "role")
    search_fields = ("email", "workshop__name", "invited_by__handle")
    list_select_related = ("workshop", "invited_by")
    date_hierarchy = "created_at"


class ReadFilter(admin.SimpleListFilter):
    title = "read"
    parameter_name = "read"

    def lookups(self, request, model_admin):
        return [("no", "Unread"), ("yes", "Read")]

    def queryset(self, request, queryset):
        if self.value() == "no":
            return queryset.filter(read_at__isnull=True)
        if self.value() == "yes":
            return queryset.filter(read_at__isnull=False)
        return queryset


@admin.register(Notification)
class NotificationAdmin(ReadOnlyAdmin):
    list_display = ("kind", "recipient", "actor", "created_at", "read_at")
    list_filter = ("kind", ReadFilter)
    search_fields = ("recipient__handle", "recipient__display_name", "actor__handle", "kind")
    list_select_related = ("recipient", "actor")
    date_hierarchy = "created_at"


@admin.register(Report)
class ReportAdmin(ReadOnlyAdmin):
    """Reports from members. Read here; the workshop's admins can hide a comment."""

    list_display = ("content_text", "reason", "reporter", "created_at", "resolved_at")
    list_filter = ("content__kind",)
    search_fields = ("reason", "reporter__handle")
    list_select_related = ("content", "reporter")
    date_hierarchy = "created_at"

    @admin.display(description="Content")
    def content_text(self, obj):
        return str(obj.content)


@admin.register(MessageReport)
class MessageReportAdmin(ReadOnlyAdmin):
    """Private messages reported by the people who received them. Only
    reported messages are readable here."""

    list_display = ("message_text", "sender", "reason", "reporter", "created_at", "resolved_at")
    search_fields = ("reason", "reporter__handle", "message__sender__handle")
    list_select_related = ("message", "message__sender", "reporter")
    date_hierarchy = "created_at"
    readonly_fields = ("message_text", "sender", "reason", "reporter", "created_at", "resolved_at")
    fields = readonly_fields

    @admin.display(description="Message")
    def message_text(self, obj):
        return obj.message.body

    @admin.display(description="Sender")
    def sender(self, obj):
        return obj.message.sender


@admin.register(Comment)
class CommentAdmin(ReadOnlyAdmin):
    list_display = ("__str__", "author", "on_content_id", "created_at", "hidden_at", "deleted_at")
    search_fields = ("body", "author__handle", "author__display_name")
    list_select_related = ("author",)
    date_hierarchy = "created_at"
