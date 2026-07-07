-- +goose up
Create TABLE feed_follows (
    id uuid primary key,
    created_at timestamptz not null,
    updated_at timestamptz not null,
    user_id uuid not null,
    feed_id uuid not null,
    unique(user_id, feed_id),
    foreign key (user_id) references users(id) on delete cascade,
    foreign key (feed_id) references feeds(id)
);

-- +goose down
drop table feed_follows;