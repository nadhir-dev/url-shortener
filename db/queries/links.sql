-- name: GetUserLinks :many
select * from links
where user_id = $1 and is_active =true
limit $2 
offset $3;

-- name: GetLink :one
select * from links
where id=$1;


-- name: CreateLink :one
INSERT INTO links (
    user_id, 
    title, 
    description, 
    original_url, 
    signature, 
    expires_at,
    visibility
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateLink :one
UPDATE links
SET
    title = COALESCE($3, title),
    visibility = COALESCE($4, visibility),
    signature = COALESCE($5, signature),
    description = COALESCE($6, description),
    updated_at = now()
WHERE id = $1 AND user_id = $2 and is_active=true
RETURNING *;

-- name: DisactivateLink :one
update links
set is_active=false
where id=$1 and user_id=$2 and is_active=true
returning 1;


-- name: PauseLink :one
UPDATE links
SET is_paused = true
WHERE id = $1 AND user_id = $2 AND is_active = true AND is_paused=false
RETURNING *;

-- name: ResumeLink :one
UPDATE links
SET is_paused = false
WHERE id = $1 AND user_id = $2 AND is_active = true AND is_paused=true
RETURNING *;