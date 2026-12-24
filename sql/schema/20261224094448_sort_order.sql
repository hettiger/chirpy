-- +goose Up
CREATE TYPE sort_order AS ENUM ('asc', 'desc');

-- +goose Down
DROP TYPE sort_order;
