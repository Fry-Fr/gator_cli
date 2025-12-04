-- name: CreateFeedFollow :one
WITH inserted AS (
  INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
  VALUES (
    gen_random_uuid(),
    now(),
    now(),
    $1,
    $2
  )
  RETURNING *
)
SELECT f.*, i.*
FROM inserted i
JOIN feeds f ON f.id = i.feed_id;

-- name: GetFeedFollowByUserId :many
SELECT *
FROM feed_follows as ff
JOIN feeds as f ON ff.feed_id = f.id
WHERE ff.user_id = $1;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows
WHERE user_id = $1 AND feed_id = $2;