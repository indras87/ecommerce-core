.PHONY: up down migrate seed sqlc dev-api dev-store dev-admin test test-api test-web lint check check-deps check-guards check-web

ENVLOAD = set -a && . ./.env && set +a

up:
	docker compose up -d --wait

down:
	docker compose down

migrate:
	cd backend && $(ENVLOAD) && go run ./cmd/api migrate

seed:
	cd backend && $(ENVLOAD) && go run ./cmd/seed

sqlc:
	cd backend && go tool sqlc generate

dev-api:
	cd backend && $(ENVLOAD) && go run ./cmd/api

dev-store:
	pnpm --dir web/store dev

dev-admin:
	pnpm --dir web/admin dev

test: test-api test-web

test-api:
	if [ -d backend ]; then cd backend && go test -p 1 ./...; fi

test-web:
	if [ -d web ]; then pnpm --dir web -r --if-present test; fi

lint:
	if [ -d backend ]; then cd backend && go vet ./... && test -z "$$(gofmt -l .)"; fi
	if [ -d web ]; then pnpm --dir web -r --if-present lint; fi

check-deps:
	@echo skip

check-guards:
	@echo skip

check-web:
	if [ -d web ]; then pnpm --dir web -r --if-present check; fi

check: lint test check-deps check-web
