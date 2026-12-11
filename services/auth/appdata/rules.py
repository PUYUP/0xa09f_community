"""
The same rules the Go API applies when people edit these fields themselves
(services/api/internal/httpapi/workshops.go and profiles.go), so staff edits
cannot store anything the site would refuse.
"""

import re
import unicodedata

from django.core.exceptions import ValidationError

HANDLE = re.compile(r"^[a-z0-9_]{3,30}$")

# Copy of reservedHandles in services/api/internal/httpapi/profiles.go.
# scripts/check_reserved_handles.py (make check) fails if they differ.
RESERVED_HANDLES = frozenset(
    """
    a09f admin administrator root system staff team official support help
    moderator mod security abuse noreply api www mail email settings
    login logout signup workshops notifications terms privacy me you
    null undefined
    """.split()
)


def clean_workshop_name(value: str) -> str:
    value = value.strip()
    if not value:
        raise ValidationError("Please give the workshop a name.")
    if len(value) > 80:
        raise ValidationError("The name can be at most 80 characters.")
    return value


def clean_workshop_description(value: str) -> str:
    value = value.strip()
    if len(value) > 2000:
        raise ValidationError("The description can be at most 2000 characters.")
    return value


def clean_display_name(value: str) -> str:
    value = " ".join(value.split())
    if len(value) > 50:
        raise ValidationError("The name can be at most 50 characters.")
    if any(unicodedata.category(c) == "Cc" for c in value):
        raise ValidationError("The name contains characters that cannot be shown.")
    return value


def clean_handle(value: str) -> str:
    value = value.strip().removeprefix("@").lower()
    if not value:
        raise ValidationError("Everyone needs a handle.")
    if not HANDLE.match(value):
        raise ValidationError("A handle is 3 to 30 characters: lowercase letters, numbers and underscores.")
    if value in RESERVED_HANDLES:
        raise ValidationError("That handle is reserved.")
    return value


def clean_bio(value: str) -> str:
    value = value.strip()
    if len(value) > 300:
        raise ValidationError("The bio can be at most 300 characters.")
    return value
