-- name: CreateUser :one
with user_info as (
    insert into users (name, username, email,created_at, updated_at) values ($1, $2, $3, $4, $5)
    returning id,name, username, email, plan
), user_auth as (
insert into "authentication" (user_id, password,last_password_reset) 
select id, $6, $7 from user_info
)
select * from user_info;

-- name: GetUserLight :one
select id,name, username, email, plan, is_active as isActive from users
where id=$1;

-- name: CheckUserExistance :one
select plan from users where users.id =$1 and users.is_active = true;

-- name: GetUser :one
select users.id,name, username, email,is_active as isActive, plan,  password from users
join authentication on users.id=authentication.user_id
where users.id=$1;

-- name: GetUserByEmail :one
select users.id,name, username,is_active ,email, plan, password from users 
join authentication on users.id=authentication.user_id
where users.email=$1::varchar(255);

-- name: UpdateUser :one
update users 
set name=COALESCE(sqlc.narg('name'), name),
 username=COALESCE(sqlc.narg('username'), username),
 email=COALESCE(sqlc.narg('email'), email),
 updated_at=sqlc.arg('updated_at')

where users.id=$1
returning *;

-- name: DisactiveAccount :one
update users 
set is_active=false
where id=$1
returning 1;

-- name: UpdatePassword :exec
update "authentication" 
set password=$2
where user_id=$1;

-- name: SaveResetToken :exec
update "authentication"
set reset_token=$2,
reset_token_expires_at=$3,
reset_token_purpose=$4
where user_id=$1;

-- name: GetUserByResetToken :one
select * from users 
join "authentication" on users.id="authentication".user_id
where "authentication".reset_token=$1;

-- name: ChangePlan :exec
update users 
set plan=$2
where id=$1;