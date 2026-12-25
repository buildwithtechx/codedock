-- Coolify-style 3-tier hierarchy: Organization -> Project -> Environment -> Service / Database
-- Unifies encrypted env_vars across project and service scopes and drops legacy project_apps / service_vars.

-- 1. Guarantee every project has a default environment row.
INSERT INTO environments (id, project_id, name, is_default, created_at, updated_at)
SELECT 'env-default-' || p.id, p.id, 'production', TRUE, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
FROM projects p
WHERE NOT EXISTS (
    SELECT 1 FROM environments e WHERE e.project_id = p.id
);

-- 2. Backfill empty environment_id values on app_services, env_vars, and databases.
UPDATE app_services s
SET environment_id = (
    SELECT e.id
    FROM environments e
    WHERE e.project_id = s.project_id
    ORDER BY e.is_default DESC, e.created_at ASC
    LIMIT 1
)
WHERE (s.environment_id IS NULL OR s.environment_id = '')
  AND EXISTS (SELECT 1 FROM environments e WHERE e.project_id = s.project_id);

UPDATE env_vars v
SET environment_id = (
    SELECT e.id
    FROM environments e
    WHERE e.project_id = v.project_id
    ORDER BY e.is_default DESC, e.created_at ASC
    LIMIT 1
)
WHERE (v.environment_id IS NULL OR v.environment_id = '')
  AND EXISTS (SELECT 1 FROM environments e WHERE e.project_id = v.project_id);

UPDATE databases d
SET environment_id = (
    SELECT e.id
    FROM environments e
    WHERE e.project_id = d.project_id
    ORDER BY e.is_default DESC, e.created_at ASC
    LIMIT 1
)
WHERE (d.environment_id IS NULL OR d.environment_id = '')
  AND d.project_id <> ''
  AND EXISTS (SELECT 1 FROM environments e WHERE e.project_id = d.project_id);

-- 3. Drop legacy Openship project_apps grouping and duplicate env columns on projects.
DROP INDEX IF EXISTS idx_projects_app;
ALTER TABLE projects DROP COLUMN IF EXISTS app_id;
ALTER TABLE projects DROP COLUMN IF EXISTS environment_name;
ALTER TABLE projects DROP COLUMN IF EXISTS environment_slug;
ALTER TABLE projects DROP COLUMN IF EXISTS environment_type;
DROP TABLE IF EXISTS project_apps;

-- 4. Enforce environment FK on app_services.
ALTER TABLE app_services ALTER COLUMN environment_id DROP DEFAULT;
ALTER TABLE app_services
    ADD CONSTRAINT fk_app_services_environment
    FOREIGN KEY (environment_id) REFERENCES environments(id) ON DELETE CASCADE;

-- 5. Unify plaintext service_vars into encrypted env_vars (re-encrypted on startup if legacy-plain:).
DROP INDEX IF EXISTS idx_env_vars_project_key;
ALTER TABLE env_vars DROP CONSTRAINT IF EXISTS env_vars_project_id_service_id_key_key;

CREATE UNIQUE INDEX IF NOT EXISTS idx_env_vars_project_env_key
    ON env_vars (project_id, environment_id, key)
    WHERE service_id IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_env_vars_service_env_key
    ON env_vars (project_id, environment_id, service_id, key)
    WHERE service_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_env_vars_environment ON env_vars (environment_id);

INSERT INTO env_vars (id, project_id, service_id, environment_id, key, encrypted_value, is_secret, target, created_at, updated_at)
SELECT
    sv.id,
    s.project_id,
    sv.service_id,
    CASE
        WHEN sv.environment_id <> '' THEN sv.environment_id
        ELSE s.environment_id
    END,
    sv.key,
    'legacy-plain:' || sv.value,
    sv.is_secret,
    COALESCE((SELECT e.name FROM environments e WHERE e.id = CASE WHEN sv.environment_id <> '' THEN sv.environment_id ELSE s.environment_id END), 'production'),
    sv.created_at,
    sv.updated_at
FROM service_vars sv
JOIN app_services s ON s.id = sv.service_id
ON CONFLICT DO NOTHING;

DROP TABLE IF EXISTS service_vars;
