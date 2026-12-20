.PHONY: all migrate-up migrate-status migrate-down sqlc-generate install

all: migrate-up sqlc-generate install

migrate-up:
	goose postgres "postgresql://postgres@127.0.0.1:5433/chirpy" up -dir sql/schema

migrate-status:
	goose postgres "postgresql://postgres@127.0.0.1:5433/chirpy" status -dir sql/schema

migrate-down:
	goose postgres "postgresql://postgres@127.0.0.1:5433/chirpy" down -dir sql/schema

sqlc-generate:
	sqlc generate

install:
	go install .
