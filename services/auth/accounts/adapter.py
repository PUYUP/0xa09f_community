from dataclasses import dataclass
from urllib.parse import urlparse

from django.conf import settings

from allauth.account.adapter import DefaultAccountAdapter


@dataclass(frozen=True)
class FrontendSite:
    """Stands in for django.contrib.sites in email templates."""

    name: str
    domain: str

    def __str__(self) -> str:
        return self.name


class A09fAccountAdapter(DefaultAccountAdapter):
    """
    allauth would name the site after the request host, which is the internal
    address the SvelteKit server calls (e.g. 127.0.0.1:8180 or a tunnel host).
    Members must see "a09f" and the public frontend domain instead.
    """

    def send_mail(self, template_prefix: str, email: str, context: dict) -> None:
        site = FrontendSite(
            name=settings.SITE_NAME,
            domain=urlparse(settings.FRONTEND_URL).netloc,
        )
        super().send_mail(template_prefix, email, {"current_site": site, **context})
