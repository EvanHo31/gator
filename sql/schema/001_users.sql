-- +goose Up
CREATE TABLE users(
    id uuid primary key,
    created_at timestamptz not null,
    updated_at timestamptz not null,
    name text unique not null
);

-- +goose Down
DROP TABLE users;