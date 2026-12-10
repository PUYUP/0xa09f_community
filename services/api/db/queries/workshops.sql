-- name: CreateWorkshop :one
INSERT INTO workshops (slug, name, description, visibility, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetWorkshopBySlug :one
SELECT * FROM workshops WHERE slug = $1;

-- name: UpdateWorkshop :one
UPDATE workshops
SET name = $2, description = $3, visibility = $4, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteWorkshop :exec
DELETE FROM workshops WHERE id = $1;

-- name: ListMyWorkshops :many
SELECT w.*, m.role,
       (SELECT count(*) FROM workshop_members x WHERE x.workshop_id = w.id)::int AS member_count,
       coalesce(ow.display_name, '')::text AS owner_display_name,
       coalesce(ow.handle, '')::text AS owner_handle,
       coalesce(ow.email, '')::text AS owner_email
FROM workshops w
JOIN workshop_members m ON m.workshop_id = w.id AND m.user_id = $1
LEFT JOIN LATERAL (
    SELECT p.display_name, p.handle, p.email
    FROM workshop_members o JOIN profiles p ON p.user_id = o.user_id
    WHERE o.workshop_id = w.id AND o.role = 'owner'
    LIMIT 1
) ow ON true
ORDER BY (m.role = 'owner') DESC, w.name;

-- name: GetWorkshopOwnerName :one
-- The owner's public name parts, for "by ..." under the workshop name.
SELECT p.display_name, coalesce(p.handle, '')::text AS handle, p.email
FROM workshop_members o JOIN profiles p ON p.user_id = o.user_id
WHERE o.workshop_id = $1 AND o.role = 'owner'
LIMIT 1;

-- ---- members ---------------------------------------------------------------

-- name: AddMember :exec
INSERT INTO workshop_members (workshop_id, user_id, role, invited_by)
VALUES ($1, $2, $3, $4);

-- name: GetMemberRole :one
SELECT role FROM workshop_members WHERE workshop_id = $1 AND user_id = $2;

-- name: GetMemberRoleForUpdate :one
SELECT role FROM workshop_members WHERE workshop_id = $1 AND user_id = $2 FOR UPDATE;

-- name: ListMembers :many
SELECT m.user_id, m.role, m.joined_at, p.email, p.display_name, p.handle
FROM workshop_members m
JOIN profiles p ON p.user_id = m.user_id
WHERE m.workshop_id = $1
ORDER BY CASE m.role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 WHEN 'member' THEN 2 ELSE 3 END,
         m.joined_at;

-- name: SetMemberRole :exec
UPDATE workshop_members SET role = $3 WHERE workshop_id = $1 AND user_id = $2;

-- name: RemoveMember :execrows
DELETE FROM workshop_members WHERE workshop_id = $1 AND user_id = $2;

-- name: IsMemberByEmail :one
SELECT EXISTS (
    SELECT 1 FROM workshop_members m JOIN profiles p ON p.user_id = m.user_id
    WHERE m.workshop_id = $1 AND p.email = $2
)::boolean AS is_member;

-- ---- invitations -------------------------------------------------------------

-- name: CreateInvitation :one
INSERT INTO workshop_invitations (workshop_id, email, role, invited_by)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ExpireStaleInvitations :exec
-- Lets the one-pending-invite index accept a fresh invite after expiry.
UPDATE workshop_invitations SET status = 'revoked', responded_at = now()
WHERE workshop_id = $1 AND email = $2 AND status = 'pending' AND expires_at <= now();

-- name: ListWorkshopInvitations :many
SELECT i.id, i.email, i.role, i.created_at, i.expires_at, p.email AS invited_by_email, p.display_name AS invited_by_name
FROM workshop_invitations i
JOIN profiles p ON p.user_id = i.invited_by
WHERE i.workshop_id = $1 AND i.status = 'pending' AND i.expires_at > now()
ORDER BY i.created_at DESC;

-- name: GetPendingInvitation :one
SELECT * FROM workshop_invitations
WHERE id = $1 AND workshop_id = $2 AND status = 'pending' AND expires_at > now();

-- name: RevokeInvitation :execrows
UPDATE workshop_invitations SET status = 'revoked', responded_at = now()
WHERE id = $1 AND workshop_id = $2 AND status = 'pending';

-- name: ListMyInvitations :many
SELECT i.id, i.role, i.created_at, i.expires_at,
       w.slug AS workshop_slug, w.name AS workshop_name,
       p.email AS invited_by_email, p.display_name AS invited_by_name
FROM workshop_invitations i
JOIN workshops w ON w.id = i.workshop_id
JOIN profiles p ON p.user_id = i.invited_by
WHERE i.email = $1 AND i.status = 'pending' AND i.expires_at > now()
ORDER BY i.created_at DESC;

-- name: GetMyInvitationForUpdate :one
SELECT * FROM workshop_invitations
WHERE id = $1 AND email = $2 AND status = 'pending' AND expires_at > now()
FOR UPDATE;

-- name: RespondToInvitation :exec
UPDATE workshop_invitations SET status = $2, responded_at = now() WHERE id = $1;

-- name: GetWorkshopByID :one
SELECT * FROM workshops WHERE id = $1;

-- name: GetWorkshopOwner :one
SELECT user_id FROM workshop_members WHERE workshop_id = $1 AND role = 'owner';

-- name: SetWorkshopLogo :one
-- Returns the previous key so the old file can be removed.
UPDATE workshops w SET logo_key = $2, updated_at = now()
FROM (SELECT logo_key AS old_key FROM workshops WHERE id = $1) prev
WHERE w.id = $1
RETURNING prev.old_key;

-- name: CountPendingInvitations :one
SELECT count(*)::int FROM workshop_invitations
WHERE workshop_id = $1 AND status = 'pending' AND expires_at > now();

-- name: CountMembers :one
SELECT count(*)::int FROM workshop_members WHERE workshop_id = $1;
