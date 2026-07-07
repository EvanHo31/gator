-- +goose up
alter table feeds
add column last_fetch_at timestamptz;

-- +goose down
alter table feeds
drop column last_fetch_at;