-- name: CreateWorkshop :one
INSERT INTO workshops (slug, name, description, visibility, created_by, fields)
VALUES (@slug, @name, @description, @visibility, @created_by, @fields::text[])
RETURNING *;

-- name: GetWorkshopBySlug :one
SELECT * FROM workshops WHERE slug = $1;

-- name: UpdateWorkshop :one
UPDATE workshops
SET name = @name, description = @description, visibility = @visibility, currency = sqlc.narg(currency), fields = @fields::text[], show_parts = @show_parts, show_hours = @show_hours, updated_at = now()
WHERE id = @id
RETURNING *;

-- name: StartWorkshopCurrency :exec
-- The first price recorded chooses the workshop's currency; one already chosen stays.
UPDATE workshops SET currency = @currency::text WHERE id = @id AND currency IS NULL;

-- name: DeleteWorkshop :exec
DELETE FROM workshops WHERE id = $1;

-- name: ListMyWorkshops :many
-- query is a tsquery built by searchQuery() ('' lists everything).
SELECT w.*, m.role,
       (SELECT count(*) FROM workshop_members x WHERE x.workshop_id = w.id)::int AS member_count,
       coalesce(ow.display_name, '')::text AS owner_display_name,
       coalesce(ow.handle, '')::text AS owner_handle
FROM workshops w
JOIN workshop_members m ON m.workshop_id = w.id AND m.user_id = sqlc.arg(user_id)
LEFT JOIN LATERAL (
    SELECT p.display_name, p.handle
    FROM workshop_members o JOIN profiles p ON p.user_id = o.user_id
    WHERE o.workshop_id = w.id AND o.role = 'owner'
    LIMIT 1
) ow ON true
WHERE (sqlc.arg(query)::text = '' OR workshop_search_doc(w.name, w.slug, w.description) @@ to_tsquery('english', sqlc.arg(query)::text))
ORDER BY CASE WHEN sqlc.arg(query)::text = '' THEN 0 ELSE ts_rank_cd(workshop_search_doc(w.name, w.slug, w.description), to_tsquery('english', sqlc.arg(query)::text)) END DESC, (m.role = 'owner') DESC, w.name;

-- name: GetWorkshopOwnerName :one
-- The owner's public name parts, for "by ..." under the workshop name.
SELECT p.display_name, p.handle
FROM workshop_members o JOIN profiles p ON p.user_id = o.user_id
WHERE o.workshop_id = $1 AND o.role = 'owner'
LIMIT 1;

-- name: CountWorkshopItemsIn :one
-- Its items and services marked with one field only (not 'both').
SELECT (SELECT count(*) FROM assets a WHERE a.workshop_id = @workshop_id AND a.field = @field)::int AS items,
       (SELECT count(*) FROM workshop_services s WHERE s.workshop_id = @workshop_id AND s.field = @field)::int AS services;

-- ---- members ---------------------------------------------------------------

-- name: AddMember :exec
INSERT INTO workshop_members (workshop_id, user_id, role, invited_by)
VALUES ($1, $2, $3, $4);

-- name: GetMemberRole :one
SELECT role FROM workshop_members WHERE workshop_id = $1 AND user_id = $2;

-- name: GetMemberRoleForUpdate :one
SELECT role FROM workshop_members WHERE workshop_id = $1 AND user_id = $2 FOR UPDATE;

-- name: ListMembers :many
SELECT m.user_id, m.role, m.joined_at, p.display_name, p.handle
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
SELECT i.id, i.email, i.role, i.created_at, i.expires_at, p.handle AS invited_by_handle, p.display_name AS invited_by_name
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
       p.handle AS invited_by_handle, p.display_name AS invited_by_name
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
-- The logo's file is media (role logo); the old one's row goes with it
-- (trigger media_on_release). Returns the previous key so the old file can
-- be removed from storage.
WITH logo AS (
    INSERT INTO media (role, key) SELECT 'logo', sqlc.narg(logo_key)::text WHERE sqlc.narg(logo_key)::text IS NOT NULL
    RETURNING key
)
UPDATE workshops w SET logo_key = (SELECT key FROM logo), updated_at = now()
FROM (SELECT logo_key AS old_key FROM workshops WHERE id = @id) prev
WHERE w.id = @id
RETURNING prev.old_key;

-- name: CountPendingInvitations :one
SELECT count(*)::int FROM workshop_invitations
WHERE workshop_id = $1 AND status = 'pending' AND expires_at > now();

-- name: CountMembers :one
SELECT count(*)::int FROM workshop_members WHERE workshop_id = $1;

-- ---- discover ------------------------------------------------------------------

-- name: ListDiscoverWorkshops :many
-- Workshops the viewer may open but is not in: public ones, plus "members"
-- ones for signed-in people. Never private ones. viewer_id is 0 when signed
-- out. query is a tsquery built by searchQuery() ('' lists everything).
-- service: only those offering that kind of service ('' any), in the field
-- looked at.
-- Best match first when searching, otherwise newest first.
SELECT w.*,
       (SELECT count(*) FROM workshop_members x WHERE x.workshop_id = w.id)::int AS member_count,
       p.display_name AS owner_display_name, p.handle AS owner_handle,
       -- what it offers, each kind once (chips on its card)
       ARRAY(SELECT s.category FROM workshop_services s WHERE s.workshop_id = w.id
             GROUP BY s.category ORDER BY min(s.position), min(s.id))::text[] AS service_categories
FROM workshops w
JOIN workshop_members o ON o.workshop_id = w.id AND o.role = 'owner'
JOIN profiles p ON p.user_id = o.user_id
WHERE w.id IN (SELECT id FROM visible_workshops(sqlc.arg(viewer_id)::bigint))
  AND NOT EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = w.id AND m.user_id = sqlc.arg(viewer_id))
  AND (sqlc.arg(query)::text = '' OR workshop_search_doc(w.name, w.slug, w.description) @@ to_tsquery('english', sqlc.arg(query)::text))
  AND (@field::text = '' OR @field::text = ANY(w.fields))
  AND (sqlc.arg(service)::text = '' OR EXISTS (SELECT 1 FROM workshop_services s WHERE s.workshop_id = w.id AND s.category = sqlc.arg(service)::text AND in_field(s.field, @field::text)))
ORDER BY CASE WHEN sqlc.arg(query)::text = '' THEN 0 ELSE ts_rank_cd(workshop_search_doc(w.name, w.slug, w.description), to_tsquery('english', sqlc.arg(query)::text)) END DESC, w.created_at DESC, w.id DESC
LIMIT sqlc.arg(max_rows) OFFSET sqlc.arg(skip_rows);

-- name: CountDiscoverWorkshops :one
SELECT count(*)::int
FROM workshops w
WHERE w.id IN (SELECT id FROM visible_workshops(sqlc.arg(viewer_id)::bigint))
  AND NOT EXISTS (SELECT 1 FROM workshop_members m WHERE m.workshop_id = w.id AND m.user_id = sqlc.arg(viewer_id))
  AND (sqlc.arg(query)::text = '' OR workshop_search_doc(w.name, w.slug, w.description) @@ to_tsquery('english', sqlc.arg(query)::text))
  AND (@field::text = '' OR @field::text = ANY(w.fields))
  AND (sqlc.arg(service)::text = '' OR EXISTS (SELECT 1 FROM workshop_services s WHERE s.workshop_id = w.id AND s.category = sqlc.arg(service)::text AND in_field(s.field, @field::text)));

-- ---- sitemap -------------------------------------------------------------------

-- name: ListSitemapWorkshops :many
-- Public workshops only: the pages search engines may index. With when each
-- of its lists last changed, the zero time (year 1) when the list is empty
-- (and so noindex):
-- repairs (devices), projects, tools (parts are members only) and the
-- logbook.
SELECT w.slug, w.updated_at,
       coalesce((SELECT max(a.updated_at) FROM assets a WHERE a.workshop_id = w.id AND NOT a.people_only AND a.kind = 'device'), '0001-01-01 00:00:00+00')::timestamptz AS repairs_at,
       coalesce((SELECT max(a.updated_at) FROM assets a WHERE a.workshop_id = w.id AND NOT a.people_only AND a.kind = 'project'), '0001-01-01 00:00:00+00')::timestamptz AS projects_at,
       coalesce((SELECT max(a.updated_at) FROM assets a WHERE a.workshop_id = w.id AND NOT a.people_only AND a.kind = 'tool'), '0001-01-01 00:00:00+00')::timestamptz AS tools_at,
       coalesce((SELECT max(e.created_at) FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
                 WHERE a.workshop_id = w.id AND NOT a.people_only AND a.kind <> 'part'), '0001-01-01 00:00:00+00')::timestamptz AS logbook_at
FROM workshops w
WHERE w.visibility = 'public' AND NOT w.demo
ORDER BY w.id
LIMIT @max_rows OFFSET @skip_rows;

-- name: CountSitemapWorkshops :one
SELECT count(*)::int FROM workshops WHERE visibility = 'public' AND NOT demo;

-- name: ListSitemapProfiles :many
-- Profiles with something on them: a name, a bio or a public workshop. The
-- rest (a random @handle and nothing else) are thin pages, marked noindex.
SELECT p.handle, p.updated_at FROM profiles p
WHERE p.display_name <> '' OR p.bio <> ''
   OR EXISTS (
       SELECT 1 FROM workshop_members o JOIN workshops w ON w.id = o.workshop_id
       WHERE o.user_id = p.user_id AND o.role = 'owner' AND w.visibility = 'public'
   )
ORDER BY p.user_id
LIMIT @max_rows OFFSET @skip_rows;

-- name: CountSitemapProfiles :one
SELECT count(*)::int FROM profiles p
WHERE p.display_name <> '' OR p.bio <> ''
   OR EXISTS (
       SELECT 1 FROM workshop_members o JOIN workshops w ON w.id = o.workshop_id
       WHERE o.user_id = p.user_id AND o.role = 'owner' AND w.visibility = 'public'
   );

-- name: LockMemberRoles :many
-- Locks the rows of the people an action is about (the actor and its
-- target), always in user_id order so two concurrent actions cannot
-- deadlock, and returns their current roles for the policy check.
SELECT user_id, role FROM workshop_members
WHERE workshop_id = @workshop_id AND user_id = ANY(@user_ids::bigint[])
ORDER BY user_id
FOR UPDATE;

-- name: CountInvitationsSentSince :one
-- Invitations someone sent recently, across all workshops (rate limit).
SELECT count(*)::int FROM workshop_invitations
WHERE invited_by = $1 AND created_at > $2;

-- ---- handles (a09f.com/w/<slug>) ---------------------------------------------

-- name: SetWorkshopSlug :one
-- A new handle chosen by its people (the old one goes to the history first).
UPDATE workshops SET slug = @slug, slug_changed_at = now(), updated_at = now()
WHERE id = @id
RETURNING *;

-- name: AddWorkshopSlugHistory :exec
INSERT INTO workshop_slug_history (slug, workshop_id) VALUES (@slug, @workshop_id)
ON CONFLICT (slug) DO NOTHING;

-- name: DeleteWorkshopSlugHistory :exec
-- Taking back one of its own old handles.
DELETE FROM workshop_slug_history WHERE slug = @slug AND workshop_id = @workshop_id;

-- name: WorkshopSlugHolder :one
-- Which workshop has this handle, now or in the past (0 rows: free).
SELECT w.id FROM workshops w WHERE w.slug = @wanted
UNION ALL
SELECT h.workshop_id FROM workshop_slug_history h WHERE h.slug = @wanted
LIMIT 1;

-- name: MovedWorkshopSlug :one
-- The current handle of the workshop that used to have this one.
SELECT w.slug FROM workshop_slug_history h JOIN workshops w ON w.id = h.workshop_id
WHERE h.slug = @old_slug;
