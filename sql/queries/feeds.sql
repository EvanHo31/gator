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