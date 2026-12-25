-- OAuth providers (internal/auth/repository_oauth.go)
-- Note: OAuthRepo.GetUserTOTPSecret shares GetUserTOTPSecret defined in users.sql.

-- name: ListOAuthProviders :many
SELECT id,
       provider_name,
       enabled,
       COALESCE(allow_signup, TRUE)::boolean AS allow_signup,
       COALESCE(client_id, '')::text AS client_id,
       COALESCE(client_secret, '')::text AS client_secret,
       COALESCE(redirect_uri, '')::text AS redirect_uri,
       COALESCE(base_url, '')::text AS base_url,
       COALESCE(tenant, '')::text AS tenant,
       created_at,
       updated_at
FROM oauth_providers
ORDER BY provider_name ASC;

-- name: GetOAuthProvider :one
SELECT id,
       provider_name,
       enabled,
       COALESCE(allow_signup, TRUE)::boolean AS allow_signup,
       COALESCE(client_id, '')::text AS client_id,
       COALESCE(client_secret, '')::text AS client_secret,
       COALESCE(redirect_uri, '')::text AS redirect_uri,
       COALESCE(base_url, '')::text AS base_url,
       COALESCE(tenant, '')::text AS tenant,
       created_at,
       updated_at
FROM oauth_providers
WHERE id = $1 OR provider_name = $2;

-- name: UpsertOAuthProvider :exec
INSERT INTO oauth_providers (
    id, provider_name, enabled, allow_signup, client_id, client_secret,
    redirect_uri, base_url, tenant, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (id) DO UPDATE SET
    provider_name = EXCLUDED.provider_name,
    enabled = EXCLUDED.enabled,
    allow_signup = EXCLUDED.allow_signup,
    client_id = EXCLUDED.client_id,
    client_secret = EXCLUDED.client_secret,
    redirect_uri = EXCLUDED.redirect_uri,
    base_url = EXCLUDED.base_url,
    tenant = EXCLUDED.tenant,
    updated_at = EXCLUDED.updated_at;

-- name: UpdateUserTOTP :exec
UPDATE users
SET totp_enabled = $1,
    totp_secret = $2,
    recovery_codes = $3,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $4;

-- Passkey credentials and challenges (internal/auth/repository_passkey.go)

-- name: CreatePasskeyCredential :exec
INSERT INTO passkey_credentials (
    id, user_id, name, credential_id, public_key, counter,
    device_type, backed_up, transports, aaguid, created_at, last_used_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: GetPasskeyCredentialByID :one
SELECT id, user_id, name, credential_id, public_key, counter,
       device_type, backed_up, transports, aaguid, created_at, last_used_at
FROM passkey_credentials
WHERE id = $1;

-- name: GetPasskeyCredentialByCredentialID :one
SELECT id, user_id, name, credential_id, public_key, counter,
       device_type, backed_up, transports, aaguid, created_at, last_used_at
FROM passkey_credentials
WHERE credential_id = $1;

-- name: ListPasskeyCredentialsByUserID :many
SELECT id, user_id, name, credential_id, public_key, counter,
       device_type, backed_up, transports, aaguid, created_at, last_used_at
FROM passkey_credentials
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: UpdatePasskeyCredentialCounter :exec
UPDATE passkey_credentials
SET counter = $1, last_used_at = $2
WHERE id = $3;

-- name: RenamePasskeyCredential :execrows
UPDATE passkey_credentials
SET name = $1
WHERE id = $2 AND user_id = $3;

-- name: DeletePasskeyCredential :execrows
DELETE FROM passkey_credentials
WHERE id = $1 AND user_id = $2;

-- name: DeleteExpiredPasskeyChallenges :exec
DELETE FROM passkey_challenges
WHERE expires_at < $1;

-- name: CreatePasskeyChallenge :exec
INSERT INTO passkey_challenges (challenge, user_id, ceremony_type, session_data, created_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: ConsumePasskeyChallenge :one
DELETE FROM passkey_challenges
WHERE challenge = $1 AND ceremony_type = $2 AND expires_at > $3
RETURNING challenge, user_id, ceremony_type, session_data, created_at, expires_at;

-- Refresh token revocations (internal/auth/repository_token.go)

-- name: UpsertRefreshToken :exec
INSERT INTO refresh_token_revocations (id, token_hash, user_id, expires_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (token_hash) DO UPDATE SET
    expires_at = CASE
        WHEN refresh_token_revocations.revoked_at IS NULL THEN GREATEST(refresh_token_revocations.expires_at, EXCLUDED.expires_at)
        ELSE refresh_token_revocations.expires_at
    END
WHERE refresh_token_revocations.user_id = EXCLUDED.user_id
  AND refresh_token_revocations.revoked_at IS NULL;

-- name: GetRefreshTokenRevokedAt :one
SELECT revoked_at
FROM refresh_token_revocations
WHERE token_hash = $1;

-- name: RevokeRefreshToken :exec
UPDATE refresh_token_revocations
SET revoked_at = CURRENT_TIMESTAMP
WHERE token_hash = $1;

-- name: RevokeAllRefreshTokensForUser :exec
UPDATE refresh_token_revocations
SET revoked_at = CURRENT_TIMESTAMP
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: PruneExpiredRefreshTokens :exec
DELETE FROM refresh_token_revocations
WHERE expires_at < $1;
