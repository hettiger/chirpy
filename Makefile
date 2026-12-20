.PHONY: all migrate-up migrate-status migrate-down sqlc-generate install

all: migrate-up sqlc-generate install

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
