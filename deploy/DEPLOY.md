# Deploying a09f

For the person putting a09f on its production server for the first time, and
for each release after that. Read `SECURITY.md` alongside it.

## What runs where

```
Browser ──► a09f.com          SvelteKit on Cloudflare Workers (SSR)
               │  HTTPS, X-A09f-Internal header
               ▼
            Cloudflare Tunnel ──► auth.a09f.com  → auth (Django, gunicorn)
            (outbound from VPS)   api.a09f.com   → api  (Go)
                                                      │
VPS (Docker Compose, no open ports except SSH)        ▼
            postgres · auth · api · cloudflared    Postgres 17 (volume)

media.a09f.com ──► Cloudflare R2 bucket (photos, logos, documents)
Email ──► Resend (SMTP) — login codes, notifications
```

Hostnames:

| Hostname | Points to | Set up in |
|---|---|---|
| `a09f.com` | the web Worker | Workers → Settings → Domains & Routes |
| `auth.a09f.com` | `http://auth:8000` | Zero Trust → Tunnels → Public hostnames |
| `api.a09f.com` | `http://api:8080` | Zero Trust → Tunnels → Public hostnames |
| `media.a09f.com` | R2 bucket `a09f-media` | R2 → bucket → Settings → Custom domains |

---

## First deployment

### 1. Accounts and services

1. **Resend**: Domains → Add `a09f.com` → add the DNS records it shows
   (in Cloudflare DNS, "DNS only") → wait for *Verified*. API Keys → create a
   *Sending access* key for that domain. That key is `EMAIL_HOST_PASSWORD`.
2. **R2**: production uses the bucket that already exists, **`a09f-media`**,
   on `media.a09f.com`. It has been the development bucket until now, so
   before launch:
   - point development elsewhere first (the local SeaweedFS in
     `deploy/compose.yml`, or a bucket of its own such as `a09f-media-dev`),
     because the smoke tests create workshops, photos and logos;
   - empty the bucket of what development left (R2 → bucket → select all →
     Delete), together with a fresh production database;
   - check Settings → Custom domains still shows `media.a09f.com`.
   - Settings → CORS policy:
     ```json
     [{ "AllowedOrigins": ["https://a09f.com"], "AllowedMethods": ["PUT"], "AllowedHeaders": ["*"], "MaxAgeSeconds": 3600 }]
     ```
   - Settings → Object lifecycle rules → delete objects with prefix `tmp/`
     after 1 day.
   - R2 → Manage API tokens → a **new** token for production, *Object Read &
     Write*, this bucket only → `S3_ACCESS_KEY` / `S3_SECRET_KEY` (not the
     development token; revoke that one once development has moved). The endpoint
     `https://<ACCOUNT_ID>.r2.cloudflarestorage.com` is `S3_ENDPOINT`.
   - Optional, for off-site backups: a second, private bucket
     `a09f-backups` with its own token (`BACKUP_S3_*`).
3. **Cloudflare Tunnel**: Zero Trust → Networks → Tunnels → Create a tunnel →
   *Cloudflared* → name it `a09f` → copy the token (`CLOUDFLARE_TUNNEL_TOKEN`).
   Skip the install step (the container runs it). Add two public hostnames:
   `auth.a09f.com` → HTTP `auth:8000`, `api.a09f.com` → HTTP `api:8080`.
4. **Cloudflare Access** in front of the Django admin: `SECURITY.md` §2.
5. **Google sign-in**: Google Cloud Console → APIs & Services → Credentials →
   the OAuth client → *Authorized JavaScript origins*: add
   `https://a09f.com`. Copy the client ID and secret.

### 2. Prepare the VPS

SSH in (Tencent Lighthouse: user `ubuntu`), then:

```sh
git clone https://github.com/PUYUP/0xa09f_community.git a09f
cd a09f
sudo bash deploy/bootstrap-vps.sh
exit   # log in again so docker works without sudo
```

The script installs Docker, closes every port except SSH, turns on automatic
security updates, adds swap on small machines and schedules the daily backup.
Also check the Tencent Cloud firewall (Lighthouse → Firewall): only port 22 is
needed. Login with an SSH key, and disable password login.

### 3. Secrets

On the VPS, in `~/a09f/deploy`:

```sh
cp env.prod.example .env.prod && chmod 600 .env.prod
nano .env.prod       # fill in every value; one new secret each:
python3 -c "import secrets; print(secrets.token_urlsafe(48))"

mkdir -p secrets
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out secrets/jwt_private.pem
openssl pkey -in secrets/jwt_private.pem -pubout -out secrets/jwt_public.pem
sudo chown 10001:10001 secrets/jwt_private.pem && sudo chmod 400 secrets/jwt_private.pem
chmod 644 secrets/jwt_public.pem
```

The auth container runs as user 10001, hence the `chown`. Keep a copy of
`.env.prod` and `secrets/` in a password manager: without the JWT private key
every member is logged out, without the database passwords nothing starts.

### 4. Start the server side

```sh
cd ~/a09f/deploy
C="docker compose -f compose.prod.yml --env-file .env.prod"
$C up -d --build postgres
$C run --rm auth python manage.py migrate      # auth tables (the API migrates itself)
$C up -d --build
$C ps                                           # all "running", auth "healthy"
$C logs -f api                                  # "migrated: …", "api listening"
```

Then create the staff account and its authenticator (`SECURITY.md` §3):

```sh
$C run --rm auth python manage.py createsuperuser
$C run --rm auth python manage.py totp_setup you@a09f.com
```

Check from your own computer: `https://auth.a09f.com/healthz` and
`https://api.a09f.com/healthz` answer `{"status":"ok"}`.

### 5. The website (Cloudflare Workers)

On your computer, in `apps/web`:

1. In `wrangler.jsonc`, set `vars`: `AUTH_URL` = `https://auth.a09f.com`,
   `API_URL` = `https://api.a09f.com`, `SITE_URL` = `https://a09f.com`,
   `GOOGLE_CLIENT_ID`.
2. Secrets (the same `INTERNAL_SECRET` as in `.env.prod`):
   ```sh
   npx wrangler login
   npx wrangler secret put INTERNAL_SECRET
   npx wrangler secret put GOOGLE_CLIENT_SECRET
   ```
3. Deploy: `npm run build && npx wrangler deploy`.
4. Workers → `a09f-web` → Settings → Domains & Routes → add `a09f.com`.

Open `https://a09f.com`: sign up with your email (the code comes through
Resend), create a workshop, upload a photo (R2), sign in with Google.

### 6. Cloudflare settings worth turning on

- Rate limiting for `/workshops/discover` and `/sitemap.xml` (`SECURITY.md` §7).
- WAF rule blocking `/tmp/*` on `media.a09f.com` (`SECURITY.md` §6).
- SSL/TLS → Edge Certificates → *Always Use HTTPS*.

---

## Each release

From your computer, after `make check` and `make smoke` pass and `main` is pushed:

```sh
# server side (auth, api)
ssh ubuntu@VPS 'cd a09f && git pull && cd deploy && \
  C="docker compose -f compose.prod.yml --env-file .env.prod" && \
  $C build && $C run --rm auth python manage.py migrate && $C up -d'

# website
cd apps/web && npm run build && npx wrangler deploy
```

The API applies its own migrations when it starts. Deploy the server side
before the website when a release changes both, so the new pages never call
an older API.

## Backups

- Daily at 03:30 (server time): `deploy/backups/a09f-<time>.sql.gz`, kept
  `BACKUP_KEEP_DAYS` days, copied to `BACKUP_S3_BUCKET` when set. Log:
  `/var/log/a09f-backup.log`. Run one by hand: `bash deploy/backup.sh`.
- Media lives in R2 (replicated by Cloudflare); the JWT keys and `.env.prod`
  only on the server and in your password manager.
- **Restore**, and test that on a spare machine now and then: with the same
  `.env.prod`, start postgres alone (`$C up -d postgres`: it makes the roles),
  then
  ```sh
  bash deploy/restore.sh backups/a09f-….sql.gz
  ```
  and `$C up -d` for the rest. It only fills an empty database. A dump does not
  say who owns what, so loading it by hand leaves everything with `postgres`
  and neither service may touch its own tables: the script gives the schema
  `auth` back to `a09f_auth` and `app` to `a09f_api`, and sets the admin's
  rights (`SECURITY.md` §4).

## When something is wrong

| Symptom | Look at |
|---|---|
| Site shows an error page | Workers → `a09f-web` → Logs; `curl https://api.a09f.com/healthz` |
| `auth` keeps restarting | `$C logs auth`: a dev value or a short secret in `.env.prod` stops it on purpose |
| `api` keeps restarting | `$C logs api`: `DATABASE_URL`/S3 dev values, or the JWT public key not readable |
| No login code arrives | Resend → Logs; the domain must be *Verified*; `DEFAULT_FROM_EMAIL` on that domain |
| Uploads fail | R2 CORS (origin `https://a09f.com`, method `PUT`), the token's bucket |
| Google sign-in fails | the origin in Google Cloud Console; the same client ID in `.env.prod` and `wrangler.jsonc` |
| 502 on auth/api hostnames | `$C logs cloudflared`; the tunnel's public hostnames (`auth:8000`, `api:8080`) |
