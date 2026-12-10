from pathlib import Path

from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric import rsa
from django.conf import settings
from django.core.management.base import BaseCommand, CommandError


class Command(BaseCommand):
    help = (
        "Generate the RS256 key pair. The private key stays with this service; "
        "the public key is given to the Go API."
    )

    def add_arguments(self, parser):
        parser.add_argument("--force", action="store_true", help="Overwrite existing keys")

    def handle(self, *args, force=False, **options):
        private_path: Path = settings.JWT_PRIVATE_KEY_FILE
        public_path = private_path.with_name("jwt_public.pem")
        if private_path.exists() and not force:
            raise CommandError(f"{private_path} already exists (use --force to replace it)")

        key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
        private_pem = key.private_bytes(
            serialization.Encoding.PEM,
            serialization.PrivateFormat.PKCS8,
            serialization.NoEncryption(),
        )
        public_pem = key.public_key().public_bytes(
            serialization.Encoding.PEM,
            serialization.PublicFormat.SubjectPublicKeyInfo,
        )
        private_path.parent.mkdir(parents=True, exist_ok=True)
        private_path.write_bytes(private_pem)
        private_path.chmod(0o600)
        public_path.write_bytes(public_pem)
        self.stdout.write(self.style.SUCCESS(f"Wrote {private_path} and {public_path}"))
