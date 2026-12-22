.PHONY: all migration migrate-up migrate-status migrate-down sqlc-generate install key-generate

all: migrate-up sqlc-generate install

migration:
	goose create "$(name)" sql --dir sql/schema

migrate-up:
	@set -a && . ./.env && set +a && goose postgres "$$DB_URL" up -dir sql/schema

migrate-status:
	@set -a && . ./.env && set +a && goose postgres "$$DB_URL" status -dir sql/schema

migrate-down:
	@set -a && . ./.env && set +a && goose postgres "$$DB_URL" down -dir sql/schema

sqlc-generate:
	sqlc generate

install:
	go install .

key-generate:
	@echo "JWT_SECRET=$$(openssl rand -hex 64)" >> .env
