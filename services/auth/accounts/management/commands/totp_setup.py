"""
Give a staff member an authenticator for the Django Admin (TOTP 2FA).

    python manage.py totp_setup someone@example.com

Prints a QR code (and the otpauth:// link) to scan with an authenticator app
(Google Authenticator, 1Password, Authy...). Run again to replace the device.
"""

import io

import qrcode
from django.core.management.base import BaseCommand, CommandError
from django_otp.plugins.otp_totp.models import TOTPDevice

from accounts.models import User


class Command(BaseCommand):
    help = "Create (or replace) the admin authenticator of a staff member."

    def add_arguments(self, parser):
        parser.add_argument("email")

    def handle(self, email, **options):
        user = User.objects.filter(email__iexact=email).first()
        if user is None:
            raise CommandError(f"No account with the email {email}.")
        if not user.is_staff:
            raise CommandError(f"{email} is not staff; only staff can sign in to the admin.")
        TOTPDevice.objects.filter(user=user).delete()
        device = TOTPDevice.objects.create(user=user, name="Authenticator app", confirmed=True)
        out = io.StringIO()
        qr = qrcode.QRCode(border=1)
        qr.add_data(device.config_url)
        qr.print_ascii(out=out, invert=True)
        self.stdout.write(out.getvalue())
        self.stdout.write(f"Or enter this link in the app: {device.config_url}")
        self.stdout.write(self.style.SUCCESS(f"Authenticator ready for {email}. Sign in to /admin with the password and the 6-digit code."))
