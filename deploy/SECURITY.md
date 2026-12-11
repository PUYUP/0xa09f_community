# Production security checklist

What has to be set up outside the code before a09f goes live, and how the
protections in the code fit together. Audit basis: OWASP ASVS 4.0 (L2) and
OWASP Top 10 2021.

## 1. Required secrets (the services refuse to start without them)

With `DJANGO_DEBUG` / `API_DEBUG` off, each service checks for development
values (which are public in this repository) and stops if it finds one.

| Variable | Where | Rule |
|---|---|---|
| `DJANGO_SECRET_KEY` | auth | 40+ characters, not `dev-insecure-change-me` |
| `INTERNAL_SECRET` | auth **and** web Worker (same value) | 32+ characters, not `dev-internal-secret` |
| `DB_PASSWORD` | auth (`a09f_auth`) | not `a09f_auth` |
| `ADMIN_DB_PASSWORD` | auth (`a09f_admin`, Django Admin) | not `a09f_admin` |
| `DATABASE_URL` | api (`a09f_api`) | password not `a09f_api` |
| `S3_ACCESS_KEY` / `S3_SECRET_KEY` | api | not the SeaweedFS dev keys |
| `SITE_URL` | web Worker | `https://` + your domain (canonical links, sitemap) |

Generate secrets with `python3 -c "import secrets; print(secrets.token_urlsafe(48))"`.
Set Worker secrets with `wrangler secret put INTERNAL_SECRET`.

## 2. Django Admin: put Cloudflare Access in front of it

The admin can read every email and edit profiles and workshops. In the code it
already requires a password **and** an authenticator code, and limits failed
sign-ins (5 per account and 20 per address per 15 minutes). Also make sure it
can't be reached from the internet at all:

1. Cloudflare dashboard → Zero Trust → Access → Applications → Add →
   Self-hosted.
2. Application domain: the auth hostname, path `admin/` (e.g.
   `auth.example.com/admin/*`).
3. Policy: Allow → Emails → the staff addresses (or your identity provider
   group). Session duration: 8 hours or less.
4. Check: opening `/admin/` in a private window shows the Cloudflare Access
   login first. `/_allauth/*` and `/healthz` must stay outside this policy
   (the SvelteKit server calls them with `X-A09f-Internal`).

## 3. Staff two-factor sign-in (TOTP)

Every staff member needs an authenticator before they can sign in to the admin:

```
docker compose run --rm auth python manage.py totp_setup someone@example.com
```

It prints a QR code to scan with an authenticator app (Google Authenticator,
1Password, Authy...). Running it again replaces the device (lost phone).
Sign-in then takes two steps: password, then the 6-digit code.

## 4. Database roles

Run once on the production database, as the Postgres superuser, before the
first API deploy (and again after restoring a backup):

```
make admin-role        # or: sh deploy/postgres/init/02-admin-role.sh
```

- `a09f_auth` (Django, internet-facing): only schema `auth`.
- `a09f_api` (Go API): owns schema `app`.
- `a09f_admin` (Django Admin): reads `app`, may update only the columns in
  `appdata.models.EDITABLE`; `make check` verifies the grants match.

## 5. Network

- `deploy/compose.yml` is for development and publishes every port on
  `127.0.0.1` only. Don't publish Postgres, Mailpit or the object store on
  a public interface; in production the Cloudflare tunnel reaches auth and
  api over the Docker network.
- HTTPS everywhere: the auth service redirects to HTTPS and sends HSTS
  (`SECURE_HSTS_SECONDS`, default one year, this host only); the web app
  sends HSTS, a nonce-based Content-Security-Policy, `X-Frame-Options: DENY`
  and the other headers in `apps/web/src/hooks.server.ts`.

## 6. Object storage (Cloudflare R2)

- Temporary uploads under `tmp/` (presigned uploads not yet confirmed) are
  deleted by the API after 24 hours. An R2 lifecycle rule for `tmp/` (1 day)
  is a good second line of defence.
- If the bucket has public access (custom domain or r2.dev), consider a WAF
  rule that blocks `/tmp/*` on the media hostname so unconfirmed uploads are
  never served.
- CORS on the bucket: allow `PUT` from the site's origin only.

## 7. Rate limits

- In the code: allauth sign-in, sign-up and reset limits (per address and per
  email), the admin sign-in limits above, and 20 workshop invitations per
  person per hour. They use the shared database cache, so they hold across
  all workers.
- At Cloudflare: add a rate-limiting rule for `/workshops/discover` and
  `/sitemap.xml` (e.g. 60 requests per minute per address) as a cheap guard
  against scraping and search floods.

## 8. Tokens

Access tokens live 5 minutes (`JWT_ACCESS_TTL`); the Go API checks them
without calling the auth service, so a logged-out or deactivated account keeps
API access for at most that long. Refresh tokens live in an httpOnly cookie,
die on logout or deactivation, and are never seen by the browser.

## 9. Dependency vulnerability scans

Run before every release (they download the scanners, so run them yourself or
allow them in CI):

```
cd services/api  && go run golang.org/x/vuln/cmd/govulncheck@latest ./...
cd services/auth && uvx pip-audit
cd apps/web      && npm audit --omit=dev
```

## 10. Before each release

`make check` (includes the schema, grants and reserved-handle checks) and
`make smoke` (includes `smoke_security.py`) must pass.
