-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: GetFeed :one
Select * from feeds
where feeds.url=$1;

-- name: GetFeeds :many
Select feeds.name as name, feeds.url as url , users.name as username from feeds
left join users
    on feeds.user_id = users.id;

-- name: MarkFeedFetched :one
update feeds
set updated_at=$2, last_fetch_at=$2
where feeds.id=$1
RETURNING *;

-- name: GetNextFeedToFetch :one
Select * from feeds
order by feeds.last_fetch_at asc nulls first
limit 1;