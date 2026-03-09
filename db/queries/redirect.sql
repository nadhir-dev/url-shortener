-- name: GetLinkInfo :one
select links.id, links.signature,links.visibility,  links.original_url,links.is_paused, links.expires_at , links.clicks, users.id, users.plan ,plans.max_clicks  from users
join links on users.id=links.user_id
join plans on users.plan =plans.name
where links.signature=$1 and links.is_active=true and users.is_active=true;

-- name: GetLinkInfoById :one
select links.id, links.signature,links.visibility,  links.original_url,links.is_paused, links.expires_at , links.clicks, users.id,  users.plan ,plans.max_clicks from users
join links on users.id=links.user_id
join plans on users.plan =plans.name
where links.id=$1 and links.is_active=true and users.is_active=true;

-- name: AddClick :exec
insert into clicks (link_id, clicked_at, ip_address)
values ($1, $2, $3);