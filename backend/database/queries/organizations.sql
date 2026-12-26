-- name: CreateOrganization :exec
INSERT INTO organizations (id, name, created_at, updated_at)
VALUES ($1, $2, $3, $4);

-- name: GetOrganizationByID :one
SELECT id, name, created_at, updated_at
FROM organizations
WHERE id = $1;

-- name: ListOrganizationsByUser :many
SELECT o.id, o.name, o.created_at, o.updated_at
FROM organizations o
JOIN organization_members om ON o.id = om.organization_id
WHERE om.user_id = $1
ORDER BY o.name ASC;

-- name: UpdateOrganization :exec
UPDATE organizations
SET name = $2, updated_at = $3
WHERE id = $1;

-- name: DeleteOrganization :exec
DELETE FROM organizations
WHERE id = $1;

-- name: AddOrganizationMember :exec
INSERT INTO organization_members (id, organization_id, user_id, email, permission, status, invited_at, accepted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetOrganizationMember :one
SELECT id, organization_id, user_id, email, permission, status, invited_at, accepted_at
FROM organization_members
WHERE organization_id = $1 AND user_id = $2;

-- name: GetOrganizationMemberByEmail :one
SELECT id, organization_id, user_id, email, permission, status, invited_at, accepted_at
FROM organization_members
WHERE organization_id = $1 AND email = $2;

-- name: ListOrganizationMembers :many
SELECT
    om.id,
    om.organization_id,
    om.user_id,
    COALESCE(NULLIF(om.email, ''), u.email, '')::text AS email,
    om.permission,
    om.status,
    om.invited_at,
    om.accepted_at
FROM organization_members om
LEFT JOIN users u ON u.id = om.user_id
WHERE om.organization_id = $1
ORDER BY om.invited_at DESC;

-- name: UpdateOrganizationMember :exec
UPDATE organization_members
SET user_id = $2, permission = $3, status = $4, accepted_at = $5
WHERE id = $1;

-- name: GetOrganizationMemberByID :one
SELECT id, organization_id, user_id, email, permission, status, invited_at, accepted_at
FROM organization_members
WHERE id = $1;

-- name: RemoveOrganizationMember :exec
DELETE FROM organization_members
WHERE id = $1;

-- name: ListOrganizationInvitesByEmail :many
SELECT id, organization_id, user_id, email, permission, status, invited_at, accepted_at
FROM organization_members
WHERE email = $1 AND status = $2;

-- name: GetUserRole :one
SELECT role
FROM users
WHERE id = $1;
