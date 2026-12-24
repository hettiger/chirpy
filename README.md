# Chirpy

Small HTTP API written in Go, backed by PostgreSQL.

**Requires:** Go 1.26+, PostgreSQL, [goose](https://github.com/pressly/goose), [sqlc](https://sqlc.dev)

## Setup

1. Create the database:

   ```sh
   createdb chirpy
   ```

2. Create `.env` in the project root:

   ```sh
   DB_URL="postgres://user:password@localhost:5432/chirpy?sslmode=disable"
   POLKA_KEY="your-polka-api-key"
   PLATFORM="dev" # optional, default: prod; dev enables POST /admin/reset, which deletes all users
   ```

3. Append a random `JWT_SECRET` to `.env` (run once):

   ```sh
   make key-generate
   ```

4. Migrate, generate code and install:

   ```sh
   make
   ```

## Run

From the project root, so that `.env` is found:

```sh
go run .
```

Or run the installed binary, `chirpy`. Use `-port` to change the port (default: 8080) and `-h` to list all flags.

**API docs:** <http://localhost:8080/docs/>

## Make commands

| Command                    | Description                                   |
| -------------------------- | --------------------------------------------- |
| `make`                     | `migrate-up`, `sqlc-generate` and `install`   |
| `make migration name=foo`  | Create a new migration in `sql/schema`        |
| `make migrate-up`          | Apply all pending migrations                  |
| `make migrate-status`      | Show migration status                         |
| `make migrate-down`        | Roll back the latest migration                |
| `make sqlc-generate`       | Regenerate `internal/database` from `sql/`    |
| `make install`             | Install the `chirpy` binary via `go install`  |
| `make key-generate`        | Append a new `JWT_SECRET` to `.env`           |
