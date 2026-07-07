-- +goose up
Create table posts(
    id uuid primary key,
    created_at timestamptz not null,
    updated_at timestamptz not null,
    title text not null,
    url text not null unique,
    description text,
    published_at timestamptz not null,
    feed_id uuid not null,
    constraint con_feed_id
        foreign key (feed_id) references feeds(id)
);

-- +goose down
drop table posts;