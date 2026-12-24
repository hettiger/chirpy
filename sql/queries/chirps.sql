-- name: CreateChirp :one
INSERT INTO chirps (id, created_at, updated_at, body, user_id)
VALUES (gen_random_uuid(), NOW(), NOW(), $1, $2)
RETURNING *;

-- name: GetChirps :many
SELECT * FROM chirps
WHERE (sqlc.narg('author_id')::UUID IS NULL OR user_id = sqlc.narg('author_id'))
ORDER BY
    CASE WHEN @sort::sort_order = 'asc' THEN created_at END ASC,
    CASE WHEN @sort::sort_order = 'desc' THEN created_at END DESC;

-- name: GetChirp :one
SELECT * FROM chirps WHERE id = $1;

-- name: DeleteChirp :exec
DELETE FROM chirps WHERE id = $1;
