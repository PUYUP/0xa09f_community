"""
Mirrors of the Go API's tables (services/api/db/migrations).
`managed = False`: Django never creates or alters them. The checks in
checks.py compare these fields with the live schema and the a09f_admin
grants, so a Go migration that changes a table shows up as a failed check.
"""

from django.contrib.postgres.fields import ArrayField
from django.db import models

# What staff may change in Django Admin: only columns with no side effects in
# the Go API. The database grants a09f_admin UPDATE on exactly these columns
# (goose migration 00007); everything else is refused there too.
EDITABLE = {
    "workshops": ("name", "description", "visibility"),
    "profiles": ("display_name", "handle", "bio"),
}
# Set on every edit, so the Go API and the site see when it changed.
TOUCHED = "updated_at"

ROLES = [("owner", "Owner"), ("admin", "Admin"), ("member", "Member"), ("viewer", "Viewer")]
VISIBILITY = [("private", "Private"), ("members", "a09f members"), ("public", "Public")]
INVITATION_STATUS = [
    ("pending", "Pending"),
    ("accepted", "Accepted"),
    ("declined", "Declined"),
    ("revoked", "Cancelled"),
]


class Profile(models.Model):
    user_id = models.BigIntegerField(primary_key=True, help_text="Same id as the account in Users.")
    handle = models.TextField(unique=True)
    display_name = models.TextField(blank=True)
    bio = models.TextField(blank=True)
    email = models.TextField(blank=True)
    created_at = models.DateTimeField()
    updated_at = models.DateTimeField()
    last_seen_at = models.DateTimeField()
    handle_changed_at = models.DateTimeField(null=True, blank=True)  # a chosen handle: once in 30 days
    avatar_key = models.TextField(null=True, blank=True)  # profile photo in storage (256 px PNG; -sm is 128 px)

    class Meta:
        managed = False
        db_table = "profiles"
        ordering = ["-created_at"]

    def __str__(self):
        return f"{self.display_name} (@{self.handle})" if self.display_name else f"@{self.handle}"


class Workshop(models.Model):
    id = models.BigAutoField(primary_key=True)
    slug = models.TextField(unique=True)
    name = models.TextField()
    description = models.TextField(blank=True)
    visibility = models.TextField(choices=VISIBILITY)
    created_by = models.ForeignKey(Profile, models.DO_NOTHING, db_column="created_by", related_name="+")
    created_at = models.DateTimeField()
    updated_at = models.DateTimeField()
    logo_key = models.TextField(null=True, blank=True)
    slug_changed_at = models.DateTimeField(null=True, blank=True)  # its handle: once in 30 days
    currency = models.TextField(null=True, blank=True)  # of its parts' prices (IDR); null until chosen
    last_invoice = models.IntegerField(default=0)  # the last invoice number given out
    last_estimate = models.IntegerField(default=0)  # ...and the last estimate number
    fields = ArrayField(models.TextField())  # what it works on: electronics, vehicle
    show_parts = models.BooleanField(default=True)  # visitors see the parts it fits (never its stock or prices)
    show_hours = models.BooleanField(default=True)  # visitors see how long the work took (never what it cost)
    demo = models.BooleanField(default=False)  # a made-up story: says so, in no model page, not for search engines

    class Meta:
        managed = False
        db_table = "workshops"
        ordering = ["-created_at"]

    def __str__(self):
        return self.name


class WorkshopMember(models.Model):
    pk = models.CompositePrimaryKey("workshop_id", "user_id")
    workshop = models.ForeignKey(Workshop, models.DO_NOTHING, related_name="members")
    user = models.ForeignKey(Profile, models.DO_NOTHING, related_name="memberships")
    role = models.TextField(choices=ROLES)
    invited_by = models.ForeignKey(Profile, models.DO_NOTHING, null=True, db_column="invited_by", related_name="+")
    joined_at = models.DateTimeField()

    class Meta:
        managed = False
        db_table = "workshop_members"


class WorkshopInvitation(models.Model):
    id = models.BigAutoField(primary_key=True)
    workshop = models.ForeignKey(Workshop, models.DO_NOTHING, related_name="invitations")
    email = models.TextField()
    role = models.TextField(choices=ROLES)
    invited_by = models.ForeignKey(Profile, models.DO_NOTHING, db_column="invited_by", related_name="+")
    status = models.TextField(choices=INVITATION_STATUS)
    created_at = models.DateTimeField()
    expires_at = models.DateTimeField()
    responded_at = models.DateTimeField(null=True)

    class Meta:
        managed = False
        db_table = "workshop_invitations"
        ordering = ["-created_at"]

    def __str__(self):
        return f"{self.email} → {self.workshop_id}"


class Notification(models.Model):
    id = models.BigAutoField(primary_key=True)
    recipient = models.ForeignKey(Profile, models.DO_NOTHING, related_name="notifications")
    kind = models.TextField()
    actor = models.ForeignKey(Profile, models.DO_NOTHING, null=True, related_name="+")
    item_id = models.BigIntegerField()
    secondary_item_id = models.BigIntegerField()
    data = models.JSONField()
    created_at = models.DateTimeField()
    read_at = models.DateTimeField(null=True)

    class Meta:
        managed = False
        db_table = "notifications"
        ordering = ["-created_at"]

    def __str__(self):
        return f"{self.kind} for {self.recipient_id}"


class NotificationPreference(models.Model):
    pk = models.CompositePrimaryKey("user_id", "kind", "channel")
    user = models.ForeignKey(Profile, models.DO_NOTHING, related_name="notification_preferences")
    kind = models.TextField()
    channel = models.TextField()
    enabled = models.BooleanField()

    class Meta:
        managed = False
        db_table = "notification_preferences"


class Comment(models.Model):
    """A comment in a thread: on_content_id is what it is on (an item's
    discussion, a logbook entry, a post)."""

    id = models.BigAutoField(primary_key=True)
    on_content_id = models.BigIntegerField()
    content_id = models.BigIntegerField()
    parent = models.ForeignKey("self", models.DO_NOTHING, null=True, blank=True, related_name="replies")
    author = models.ForeignKey(Profile, models.DO_NOTHING, null=True, related_name="comments")
    body = models.TextField()
    helped_at = models.DateTimeField(null=True, blank=True)
    helped_by = models.ForeignKey(Profile, models.DO_NOTHING, null=True, blank=True, related_name="+", db_column="helped_by")
    pinned_at = models.DateTimeField(null=True, blank=True)
    hidden_at = models.DateTimeField(null=True, blank=True)
    hidden_by = models.ForeignKey(Profile, models.DO_NOTHING, null=True, blank=True, related_name="+", db_column="hidden_by")
    deleted_at = models.DateTimeField(null=True, blank=True)
    edited_at = models.DateTimeField(null=True, blank=True)
    created_at = models.DateTimeField()

    class Meta:
        managed = False
        db_table = "comments"
        ordering = ["-created_at"]

    def __str__(self):
        return (self.body or "(removed)")[:60]


class Content(models.Model):
    """One piece of content (an item, a logbook entry, a comment): what tags,
    likes and reports point at. Rows are made and removed by the database."""

    id = models.BigAutoField(primary_key=True)
    kind = models.TextField()
    workshop = models.ForeignKey(Workshop, models.DO_NOTHING, null=True, related_name="+")
    author = models.ForeignKey(Profile, models.DO_NOTHING, null=True, related_name="+")
    live = models.BooleanField()
    created_at = models.DateTimeField()
    public = models.BooleanField()  # seen by everyone wherever it lives (a post on a profile)
    field = models.TextField(null=True)  # electronics, vehicle or both; null: neither in particular
    people_only = models.BooleanField()  # an item (and what is on it) only its workshop's people see

    class Meta:
        managed = False
        db_table = "contents"

    def __str__(self):
        if self.kind == "comment":
            c = Comment.objects.filter(content_id=self.id).first()
            if c:
                return f"Comment: {c}"
        return f"{self.kind.capitalize()} #{self.id}"


class Report(models.Model):
    """Content reported to the a09f team (comments today; any content can be)."""

    id = models.BigAutoField(primary_key=True)
    content = models.ForeignKey(Content, models.DO_NOTHING, related_name="reports")
    reporter = models.ForeignKey(Profile, models.DO_NOTHING, null=True, related_name="+")
    reason = models.TextField()
    created_at = models.DateTimeField()
    resolved_at = models.DateTimeField(null=True, blank=True)

    class Meta:
        managed = False
        db_table = "reports"
        ordering = ["-created_at"]

    def __str__(self):
        return f"Report on {self.content}"


class Message(models.Model):
    """A private message. Not listed in the admin on its own: staff read one
    only when it is reported (MessageReport)."""

    id = models.BigAutoField(primary_key=True)
    conversation_id = models.BigIntegerField()
    sender = models.ForeignKey(Profile, models.DO_NOTHING, related_name="+")
    body = models.TextField()
    service_id = models.BigIntegerField(null=True, blank=True)
    created_at = models.DateTimeField()

    class Meta:
        managed = False
        db_table = "messages"

    def __str__(self):
        return f"Message from {self.sender}"


class MessageReport(models.Model):
    """A private message reported to the a09f team by someone who received it."""

    id = models.BigAutoField(primary_key=True)
    message = models.ForeignKey(Message, models.DO_NOTHING, related_name="reports")
    reporter = models.ForeignKey(Profile, models.DO_NOTHING, null=True, related_name="+")
    reason = models.TextField()
    created_at = models.DateTimeField()
    resolved_at = models.DateTimeField(null=True, blank=True)

    class Meta:
        managed = False
        db_table = "message_reports"
        ordering = ["-created_at"]

    def __str__(self):
        return f"Report on {self.message}"
