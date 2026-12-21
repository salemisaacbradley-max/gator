-- CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetFeed :one
SELECT *
FROM feeds
WHERE name = $1;

-- name: ResetFeeds :exec 
DELETE FROM feeds;

-- name: GetFeeds :many
SELECT *
FROM feeds;