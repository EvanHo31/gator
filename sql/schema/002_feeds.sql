-- +goose Up
CREATE TABLE feeds(
    id uuid primary key,
    created_at timestamptz not null,
    updated_at timestamptz not null,
    name text not null,
    url text unique not null,
    user_id uuid not null,
    constraint user_id
        foreign key (user_id)
        references users(id)
        on delete cascade
);

-- +goose Down
DROP TABLE feeds;