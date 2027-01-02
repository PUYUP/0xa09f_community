# a09f — developer commands. Run `make help`.
SHELL := /bin/bash
COMPOSE := docker compose -f deploy/compose.yml --env-file .env
# Python 3.13 via uv: the macOS system Python cannot do TLS 1.3 with R2.
PY := uv run --python 3.13 --no-project python
DJANGO := cd services/auth && uv run --env-file ../../.env python manage.py

.DEFAULT_GOAL := help

help: ## List commands
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*## "}{printf "  \033[1m%-12s\033[0m %s\n",$$1,$$2}'

setup: ## First run: .env files, JWT keys, deps, infra, migrations
	@cp -n .env.example .env || true
	@cp -n apps/web/.env.example apps/web/.env || true
	cd services/auth && uv sync
	cd services/api && go mod download
	cd apps/web && npm install
	$(MAKE) infra-up
	@test -f secrets/jwt_private.pem || ($(DJANGO) gen_jwt_keys)
	$(DJANGO) migrate

infra-up: ## Start Postgres, S3 storage, Mailpit
	$(COMPOSE) up -d --wait postgres mailpit storage

admin-role: ## Create/refresh the read-only a09f_admin role on an existing Postgres volume
	set -a; [ -f .env ] && . ./.env; set +a; \
	$(COMPOSE) exec -T -e A09F_ADMIN_DB_PASSWORD="$${ADMIN_DB_PASSWORD:-a09f_admin}" postgres sh /docker-entrypoint-initdb.d/02-admin-role.sh

infra-down: ## Stop infra (data volumes are kept)
	$(COMPOSE) down

auth: ## Run the Django auth service on :8180
	$(DJANGO) runserver 127.0.0.1:8180

api: ## Run the Go API on :8080 (applies migrations on start)
	set -a && source .env && set +a && cd services/api && \
	  JWT_PUBLIC_KEY_FILE=../../secrets/jwt_public.pem API_DEBUG=true go run ./cmd/api

web: ## Run the SvelteKit dev server on :5173
	cd apps/web && npm run dev -- --port 5173

migrate: ## Apply Django + Go migrations
	$(DJANGO) migrate
	set -a && source .env && set +a && cd services/api && go run ./cmd/api migrate

sqlc: ## Regenerate typed Go queries from db/queries/*.sql
	cd services/api && go tool sqlc generate

check: ## Static checks and unit tests for all three apps
	cd services/api && go vet ./... && go test ./...
	$(DJANGO) check
	$(DJANGO) check --database app  # Django Admin models match the Go schema
	python3 scripts/check_reserved_handles.py
	cd apps/web && npm run check

smoke: ## End-to-end checks (needs auth, api, web and infra running)
	$(PY) scripts/smoke_auth.py
	bash scripts/smoke_web.sh
	$(PY) scripts/smoke_workshops.py
	$(PY) scripts/smoke_web_workshops.py
	$(PY) scripts/smoke_notifications.py
	$(PY) scripts/smoke_follows.py
	$(PY) scripts/smoke_likes.py
	$(PY) scripts/smoke_web_notifications.py
	$(PY) scripts/smoke_logo.py
	$(PY) scripts/smoke_avatar.py
	$(PY) scripts/smoke_site_search.py
	$(PY) scripts/smoke_quick_logs.py
	$(PY) scripts/smoke_drawings.py
	$(PY) scripts/smoke_hide_parts.py
	$(PY) scripts/smoke_assets.py
	$(PY) scripts/smoke_prices.py
	$(PY) scripts/smoke_receipts.py
	$(PY) scripts/smoke_invoices.py
	$(PY) scripts/smoke_estimates.py
	$(PY) scripts/smoke_export.py
	$(PY) scripts/smoke_comments.py
	$(PY) scripts/smoke_digest.py
	$(PY) scripts/smoke_models.py
	$(PY) scripts/smoke_fields.py
	$(PY) scripts/smoke_field_filter.py
	$(PY) scripts/smoke_vehicles.py
	$(PY) scripts/smoke_vehicle_identity.py
	$(PY) scripts/smoke_vehicle_bags.py
	$(PY) scripts/smoke_vehicle_pieces.py
	$(PY) scripts/smoke_vehicle_models.py
	$(PY) scripts/smoke_people_only.py
	$(PY) scripts/smoke_handovers.py
	$(PY) scripts/smoke_outcomes.py
	$(PY) scripts/smoke_parts.py
	$(PY) scripts/smoke_jobs.py
	$(PY) scripts/smoke_readings.py
	$(PY) scripts/smoke_calibrations.py
	$(PY) scripts/smoke_offline.py
	$(PY) scripts/smoke_tags.py
	$(PY) scripts/smoke_posts.py
	$(PY) scripts/smoke_messages.py
	$(PY) scripts/smoke_before_after.py
	$(PY) scripts/smoke_notes.py
	$(PY) scripts/smoke_profiles.py
	$(PY) scripts/smoke_discover.py
	$(PY) scripts/smoke_search.py
	$(PY) scripts/smoke_seo.py
	$(PY) scripts/smoke_theme.py
	$(PY) scripts/smoke_security.py

superuser: ## Create a Django Admin account
	$(DJANGO) createsuperuser

.PHONY: help setup infra-up infra-down admin-role auth api web migrate sqlc check smoke superuser
