-- name: CreateFeedFollows :one
with inserted_feed_follow as (
    insert into feed_follows (id, created_at, updated_at, user_id, feed_id)
    VALUES(
        $1,
        $2,
        $3,
        $4,
        $5
    )RETURNING *
)

Select 
    inserted_feed_follow.*,
    feeds.name as feed_name,
    users.name as user_name
from inserted_feed_follow
inner join feeds
    on inserted_feed_follow.feed_id = feeds.id
inner join users
    on inserted_feed_follow.user_id = users.id;

-- name: GetFeedFollowsForUser :many
Select feeds.name as feed_name, users.name as user_name from feed_follows
inner join feeds
    on feed_follows.feed_id = feeds.id
inner join users
    on feed_follows.user_id = users.id
where users.name = $1;

-- name: DeleteFeedFollow :exec
delete from feed_follows
where feed_id = $1 and user_id = $2;
