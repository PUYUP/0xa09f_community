#!/usr/bin/env bash
# Daily dump of the production database (run by cron, see bootstrap-vps.sh):
#
#   bash deploy/backup.sh
#
# Writes deploy/backups/a09f-<UTC time>.sql.gz (pg_dump as plain
# SQL, compressed), keeps BACKUP_KEEP_DAYS days of them, and copies each one to
# a private R2 bucket when BACKUP_S3_BUCKET is set in .env.prod.
# Restore: gunzip -c FILE | docker compose -f compose.prod.yml --env-file .env.prod exec -T postgres psql -U postgres -d a09f
set -euo pipefail

cd "$(dirname "$0")"
set -a; . ./.env.prod; set +a
mkdir -p backups
chmod 700 backups
file="backups/a09f-$(date -u +%Y%m%dT%H%M%SZ).sql.gz"

docker compose -f compose.prod.yml --env-file .env.prod exec -T postgres \
	pg_dump -U postgres -d a09f --no-owner | gzip -9 > "$file"
chmod 600 "$file"
echo "$(date -u) wrote $file ($(du -h "$file" | cut -f1))"

find backups -name 'a09f-*.sql.gz' -mtime +"${BACKUP_KEEP_DAYS:-14}" -delete

if [ -n "${BACKUP_S3_BUCKET:-}" ]; then
	docker run --rm -v "$PWD/backups:/backups:ro" \
		-e AWS_ACCESS_KEY_ID="$BACKUP_S3_ACCESS_KEY" -e AWS_SECRET_ACCESS_KEY="$BACKUP_S3_SECRET_KEY" \
		-e AWS_DEFAULT_REGION=auto \
		amazon/aws-cli s3 cp "/backups/$(basename "$file")" "s3://${BACKUP_S3_BUCKET}/db/$(basename "$file")" \
		--endpoint-url "$S3_ENDPOINT" --only-show-errors
	echo "$(date -u) copied to s3://${BACKUP_S3_BUCKET}/db/"
fi
