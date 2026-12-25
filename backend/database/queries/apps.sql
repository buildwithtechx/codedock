-- Queries for internal/apps/repository.go, internal/apps/repository_runtime.go,
-- internal/apps/autoscaling/repository.go, internal/apps/autoscaling/worker.go,
-- internal/apps/tasks/repository.go, internal/apps/vars/repository.go,
-- internal/apps/volumes/repository.go, and internal/apps/webhooks/repository.go.

-- App services (internal/apps/repository.go)

-- name: GetDefaultAppEnvironmentID :one
SELECT id
FROM environments
WHERE project_id = $1
ORDER BY is_default DESC, created_at ASC
LIMIT 1;

-- name: CreateAppService :exec
INSERT INTO app_services (
    id, project_id, environment_id, name, repository_url, git_user_id, image_ref,
    branch, root_directory, icon, runtime_mode, install_command, build_command,
    start_command, dockerfile_path, build_engine, internal_port, domain,
    static_output, health_check_path, container_id, status, replicas, cpu_limit,
    memory_limit, swap_disabled, deploy_token, enable_pr_previews, maintenance_mode,
    registry_id, created_at, updated_at, optimize, stack, stop_grace_period_seconds,
    runtime_version, spa_fallback, build_image, runtime_image
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12, $13,
    $14, $15, $16, $17, $18,
    $19, $20, $21, $22, $23, $24,
    $25, $26, $27, $28, $29,
    $30, $31, $32, $33, $34, $35,
    $36, $37, $38, $39
);

-- name: GetAppServiceByID :one
SELECT
    id, project_id, environment_id, name, repository_url, git_user_id,
    COALESCE(image_ref, '') AS image_ref, branch, root_directory,
    COALESCE(icon, 'git') AS icon, runtime_mode,
    COALESCE(install_command, '') AS install_command, build_command, start_command,
    dockerfile_path, build_engine, internal_port, domain,
    COALESCE(static_output, '') AS static_output, health_check_path, container_id,
    status, replicas, COALESCE(cpu_limit, 0) AS cpu_limit,
    COALESCE(memory_limit, 0) AS memory_limit,
    COALESCE(swap_disabled, FALSE) AS swap_disabled,
    COALESCE(deploy_token, '') AS deploy_token,
    COALESCE(enable_pr_previews, FALSE) AS enable_pr_previews,
    COALESCE(maintenance_mode, FALSE) AS maintenance_mode,
    registry_id, created_at, updated_at,
    COALESCE(optimize, FALSE) AS optimize,
    COALESCE(stack, '') AS stack,
    COALESCE(stop_grace_period_seconds, 0) AS stop_grace_period_seconds,
    COALESCE(runtime_version, '') AS runtime_version,
    COALESCE(spa_fallback, TRUE) AS spa_fallback,
    COALESCE(build_image, '') AS build_image,
    COALESCE(runtime_image, '') AS runtime_image
FROM app_services
WHERE id = $1;

-- name: ListAppServicesByEnvironment :many
SELECT
    id, project_id, environment_id, name, repository_url, git_user_id,
    COALESCE(image_ref, '') AS image_ref, branch, root_directory,
    COALESCE(icon, 'git') AS icon, runtime_mode,
    COALESCE(install_command, '') AS install_command, build_command, start_command,
    dockerfile_path, build_engine, internal_port, domain,
    COALESCE(static_output, '') AS static_output, health_check_path, container_id,
    status, replicas, COALESCE(cpu_limit, 0) AS cpu_limit,
    COALESCE(memory_limit, 0) AS memory_limit,
    COALESCE(swap_disabled, FALSE) AS swap_disabled,
    COALESCE(deploy_token, '') AS deploy_token,
    COALESCE(enable_pr_previews, FALSE) AS enable_pr_previews,
    COALESCE(maintenance_mode, FALSE) AS maintenance_mode,
    registry_id, created_at, updated_at,
    COALESCE(optimize, FALSE) AS optimize,
    COALESCE(stack, '') AS stack,
    COALESCE(stop_grace_period_seconds, 0) AS stop_grace_period_seconds,
    COALESCE(runtime_version, '') AS runtime_version,
    COALESCE(spa_fallback, TRUE) AS spa_fallback,
    COALESCE(build_image, '') AS build_image,
    COALESCE(runtime_image, '') AS runtime_image
FROM app_services
WHERE environment_id = $1
ORDER BY created_at ASC;

-- name: ListAppServicesByProject :many
SELECT
    id, project_id, environment_id, name, repository_url, git_user_id,
    COALESCE(image_ref, '') AS image_ref, branch, root_directory,
    COALESCE(icon, 'git') AS icon, runtime_mode,
    COALESCE(install_command, '') AS install_command, build_command, start_command,
    dockerfile_path, build_engine, internal_port, domain,
    COALESCE(static_output, '') AS static_output, health_check_path, container_id,
    status, replicas, COALESCE(cpu_limit, 0) AS cpu_limit,
    COALESCE(memory_limit, 0) AS memory_limit,
    COALESCE(swap_disabled, FALSE) AS swap_disabled,
    COALESCE(deploy_token, '') AS deploy_token,
    COALESCE(enable_pr_previews, FALSE) AS enable_pr_previews,
    COALESCE(maintenance_mode, FALSE) AS maintenance_mode,
    registry_id, created_at, updated_at,
    COALESCE(optimize, FALSE) AS optimize,
    COALESCE(stack, '') AS stack,
    COALESCE(stop_grace_period_seconds, 0) AS stop_grace_period_seconds,
    COALESCE(runtime_version, '') AS runtime_version,
    COALESCE(spa_fallback, TRUE) AS spa_fallback,
    COALESCE(build_image, '') AS build_image,
    COALESCE(runtime_image, '') AS runtime_image
FROM app_services
WHERE project_id = $1
ORDER BY created_at ASC;

-- name: ListAppServicesByOrganization :many
SELECT
    app_services.id, app_services.project_id, app_services.environment_id,
    app_services.name, app_services.repository_url, app_services.git_user_id,
    COALESCE(app_services.image_ref, '') AS image_ref, app_services.branch,
    app_services.root_directory, COALESCE(app_services.icon, 'git') AS icon,
    app_services.runtime_mode,
    COALESCE(app_services.install_command, '') AS install_command,
    app_services.build_command, app_services.start_command,
    app_services.dockerfile_path, app_services.build_engine,
    app_services.internal_port, app_services.domain,
    COALESCE(app_services.static_output, '') AS static_output,
    app_services.health_check_path, app_services.container_id,
    app_services.status, app_services.replicas,
    COALESCE(app_services.cpu_limit, 0) AS cpu_limit,
    COALESCE(app_services.memory_limit, 0) AS memory_limit,
    COALESCE(app_services.swap_disabled, FALSE) AS swap_disabled,
    COALESCE(app_services.deploy_token, '') AS deploy_token,
    COALESCE(app_services.enable_pr_previews, FALSE) AS enable_pr_previews,
    COALESCE(app_services.maintenance_mode, FALSE) AS maintenance_mode,
    app_services.registry_id, app_services.created_at, app_services.updated_at,
    COALESCE(app_services.optimize, FALSE) AS optimize,
    COALESCE(app_services.stack, '') AS stack,
    COALESCE(app_services.stop_grace_period_seconds, 0) AS stop_grace_period_seconds,
    COALESCE(app_services.runtime_version, '') AS runtime_version,
    COALESCE(app_services.spa_fallback, TRUE) AS spa_fallback,
    COALESCE(app_services.build_image, '') AS build_image,
    COALESCE(app_services.runtime_image, '') AS runtime_image
FROM app_services
JOIN projects ON projects.id = app_services.project_id
WHERE projects.organization_id = $1
  AND ($2::text = '' OR app_services.name ILIKE $3::text OR app_services.domain ILIKE $3::text OR app_services.repository_url ILIKE $3::text)
ORDER BY app_services.created_at DESC;

-- name: ListAllAppServices :many
SELECT
    id, project_id, environment_id, name, repository_url, git_user_id,
    COALESCE(image_ref, '') AS image_ref, branch, root_directory,
    COALESCE(icon, 'git') AS icon, runtime_mode,
    COALESCE(install_command, '') AS install_command, build_command, start_command,
    dockerfile_path, build_engine, internal_port, domain,
    COALESCE(static_output, '') AS static_output, health_check_path, container_id,
    status, replicas, COALESCE(cpu_limit, 0) AS cpu_limit,
    COALESCE(memory_limit, 0) AS memory_limit,
    COALESCE(swap_disabled, FALSE) AS swap_disabled,
    COALESCE(deploy_token, '') AS deploy_token,
    COALESCE(enable_pr_previews, FALSE) AS enable_pr_previews,
    COALESCE(maintenance_mode, FALSE) AS maintenance_mode,
    registry_id, created_at, updated_at,
    COALESCE(optimize, FALSE) AS optimize,
    COALESCE(stack, '') AS stack,
    COALESCE(stop_grace_period_seconds, 0) AS stop_grace_period_seconds,
    COALESCE(runtime_version, '') AS runtime_version,
    COALESCE(spa_fallback, TRUE) AS spa_fallback,
    COALESCE(build_image, '') AS build_image,
    COALESCE(runtime_image, '') AS runtime_image
FROM app_services
WHERE ($1::text = '' OR name ILIKE $2::text OR domain ILIKE $2::text OR repository_url ILIKE $2::text)
ORDER BY created_at ASC;

-- name: SearchAppServiceIDsByName :many
SELECT id
FROM app_services
WHERE name ILIKE $1::text
LIMIT $2;

-- name: UpdateAppService :exec
UPDATE app_services
SET name = $1,
    repository_url = $2,
    image_ref = $3,
    branch = $4,
    root_directory = $5,
    icon = $6,
    runtime_mode = $7,
    install_command = $8,
    build_command = $9,
    start_command = $10,
    dockerfile_path = $11,
    build_engine = $12,
    internal_port = $13,
    domain = $14,
    static_output = $15,
    health_check_path = $16,
    container_id = $17,
    status = $18,
    replicas = $19,
    cpu_limit = $20,
    memory_limit = $21,
    swap_disabled = $22,
    deploy_token = $23,
    enable_pr_previews = $24,
    maintenance_mode = $25,
    registry_id = $26,
    updated_at = $27,
    optimize = $28,
    stack = $29,
    stop_grace_period_seconds = $30,
    runtime_version = $31,
    spa_fallback = $32,
    build_image = $33,
    runtime_image = $34
WHERE id = $35;

-- name: DeleteAppService :exec
DELETE FROM app_services
WHERE id = $1;

-- name: GetAppServiceProjectID :one
SELECT project_id
FROM app_services
WHERE id = $1;

-- Service webhooks and log drains (internal/apps/repository.go & internal/apps/webhooks/repository.go)

-- name: CreateServiceWebhook :exec
INSERT INTO service_webhooks (id, service_id, url, secret, events, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ListServiceWebhooksByService :many
SELECT id, service_id, url, secret, events, created_at, updated_at
FROM service_webhooks
WHERE service_id = $1
ORDER BY created_at DESC;

-- name: DeleteServiceWebhook :exec
DELETE FROM service_webhooks
WHERE id = $1 AND service_id = $2;

-- name: CreateLogDrain :exec
INSERT INTO log_drains (id, project_id, service_id, drain_type, endpoint_url, auth_token, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ListLogDrainsByService :many
SELECT id, project_id, service_id, drain_type, endpoint_url, COALESCE(auth_token, '') AS api_key, created_at, updated_at
FROM log_drains
WHERE service_id = $1
ORDER BY created_at DESC;

-- name: DeleteLogDrain :exec
DELETE FROM log_drains
WHERE id = $1 AND service_id = $2;

-- Service runtimes (internal/apps/repository_runtime.go)

-- name: GetServiceRuntime :one
SELECT service_id, project_id, encrypted_config, encrypted_journal, runtime_kind, revision, status, error, updated_at
FROM service_runtimes
WHERE service_id = $1;

-- name: CreateServiceRuntime :exec
INSERT INTO service_runtimes (service_id, project_id, encrypted_config, updated_at, runtime_kind)
VALUES ($1, $2, $3, $4, $5);

-- name: UpdateServiceRuntime :execrows
UPDATE service_runtimes
SET encrypted_config = $1,
    runtime_kind = $2,
    revision = revision + 1,
    status = 'CONFIGURED',
    error = '',
    updated_at = $3
WHERE service_id = $4
  AND project_id = $5
  AND revision = $6
  AND status NOT IN ('DEPLOYING', 'RECOVERING')
  AND encrypted_journal = '';

-- name: BeginServiceRuntime :execrows
UPDATE service_runtimes
SET status = 'DEPLOYING',
    encrypted_journal = $1,
    error = '',
    updated_at = $2
WHERE service_id = $3
  AND revision = $4
  AND encrypted_journal = ''
  AND status NOT IN ('DEPLOYING', 'RECOVERING');

-- name: ObserveServiceRuntime :execrows
UPDATE service_runtimes
SET status = $1,
    error = $2,
    encrypted_journal = CASE WHEN $3::boolean THEN '' ELSE encrypted_journal END,
    updated_at = $4
WHERE service_id = $5;

-- name: ListPendingServiceRuntimes :many
SELECT service_id
FROM service_runtimes
WHERE encrypted_journal <> ''
ORDER BY updated_at;

-- Autoscaling policies and serverless function code
-- (internal/apps/autoscaling/repository.go & internal/apps/autoscaling/worker.go)

-- name: GetAutoscalingPolicyByServiceID :one
SELECT
    service_id, enabled, min_replicas, max_replicas, scale_up_cpu, scale_down_cpu,
    cooldown_seconds, last_cpu, last_decision, last_evaluated_at, last_scaled_at, updated_at
FROM autoscaling_policies
WHERE service_id = $1;

-- name: UpsertAutoscalingPolicy :exec
INSERT INTO autoscaling_policies (
    service_id, enabled, min_replicas, max_replicas, scale_up_cpu, scale_down_cpu,
    cooldown_seconds, last_cpu, last_decision, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP::text)
ON CONFLICT (service_id) DO UPDATE SET
    enabled = EXCLUDED.enabled,
    min_replicas = EXCLUDED.min_replicas,
    max_replicas = EXCLUDED.max_replicas,
    scale_up_cpu = EXCLUDED.scale_up_cpu,
    scale_down_cpu = EXCLUDED.scale_down_cpu,
    cooldown_seconds = EXCLUDED.cooldown_seconds,
    last_cpu = EXCLUDED.last_cpu,
    last_decision = EXCLUDED.last_decision,
    updated_at = CURRENT_TIMESTAMP::text;

-- name: SaveAutoscalingPolicy :exec
INSERT INTO autoscaling_policies (
    service_id, enabled, min_replicas, max_replicas, scale_up_cpu, scale_down_cpu,
    cooldown_seconds, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (service_id) DO UPDATE SET
    enabled = EXCLUDED.enabled,
    min_replicas = EXCLUDED.min_replicas,
    max_replicas = EXCLUDED.max_replicas,
    scale_up_cpu = EXCLUDED.scale_up_cpu,
    scale_down_cpu = EXCLUDED.scale_down_cpu,
    cooldown_seconds = EXCLUDED.cooldown_seconds,
    updated_at = EXCLUDED.updated_at;

-- name: ListEnabledAutoscalingPolicies :many
SELECT
    service_id, enabled, min_replicas, max_replicas, scale_up_cpu, scale_down_cpu,
    cooldown_seconds, last_cpu, last_decision, last_evaluated_at, last_scaled_at, updated_at
FROM autoscaling_policies
WHERE enabled = TRUE;

-- name: ObserveAutoscalingPolicy :exec
UPDATE autoscaling_policies
SET last_cpu = $1,
    last_decision = $2,
    last_evaluated_at = $3,
    last_scaled_at = CASE WHEN $4::boolean THEN $3 ELSE last_scaled_at END
WHERE service_id = $5;

-- name: ReserveAutoscalingReplicas :execrows
UPDATE app_services
SET replicas = $1, updated_at = $2
WHERE app_services.id = $3
  AND CASE WHEN app_services.replicas < 1 THEN 1 ELSE app_services.replicas END = $4
  AND app_services.status = 'running'
  AND EXISTS (
      SELECT 1
      FROM projects
      WHERE projects.id = app_services.project_id
        AND COALESCE(projects.server_id, '') = ''
  )
  AND NOT EXISTS (
      SELECT 1
      FROM service_runtimes
      WHERE service_runtimes.service_id = app_services.id
        AND (service_runtimes.runtime_kind <> 'docker' OR service_runtimes.encrypted_journal <> '')
  )
  AND EXISTS (
      SELECT 1
      FROM autoscaling_policies
      WHERE autoscaling_policies.service_id = app_services.id
        AND autoscaling_policies.enabled = TRUE
        AND autoscaling_policies.updated_at = $5
  )
  AND NOT EXISTS (
      SELECT 1
      FROM deployments
      WHERE deployments.service_id = app_services.id
        AND deployments.status IN ('pending', 'PREPARING', 'CLONING', 'PULLING', 'BUILDING', 'STARTING', 'READINESS', 'ROUTING')
  );

-- name: RollbackAutoscalingReplicas :exec
UPDATE app_services
SET replicas = $1
WHERE id = $2 AND replicas = $3;

-- name: UpdateServerlessFunctionCode :exec
UPDATE serverless_functions_code
SET runtime = $1, code_content = $2, updated_at = $3
WHERE service_id = $4;

-- name: CreateServerlessFunctionCode :exec
INSERT INTO serverless_functions_code (id, service_id, runtime, code_content, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetServerlessFunctionCodeByServiceID :one
SELECT id, service_id, runtime, code_content, created_at, updated_at
FROM serverless_functions_code
WHERE service_id = $1;

-- Scheduled tasks (internal/apps/tasks/repository.go)

-- name: CreateScheduledTask :exec
INSERT INTO scheduled_tasks (
    id, service_id, name, schedule, command, status, last_run_at, last_output, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: GetScheduledTaskByID :one
SELECT id, service_id, name, schedule, command, status, last_run_at, COALESCE(last_output, '') AS last_output, created_at, updated_at
FROM scheduled_tasks
WHERE id = $1;

-- name: ListScheduledTasks :many
SELECT id, service_id, name, schedule, command, status, last_run_at, COALESCE(last_output, '') AS last_output, created_at, updated_at
FROM scheduled_tasks
ORDER BY created_at ASC;

-- name: ListScheduledTasksByProject :many
SELECT
    st.id, st.service_id, st.name, st.schedule, st.command, st.status,
    st.last_run_at, COALESCE(st.last_output, '') AS last_output,
    st.created_at, st.updated_at
FROM scheduled_tasks st
JOIN app_services a ON st.service_id = a.id
WHERE a.project_id = $1
ORDER BY st.created_at ASC;

-- name: ListScheduledTasksByService :many
SELECT id, service_id, name, schedule, command, status, last_run_at, COALESCE(last_output, '') AS last_output, created_at, updated_at
FROM scheduled_tasks
WHERE service_id = $1
ORDER BY created_at ASC;

-- name: UpdateScheduledTask :exec
UPDATE scheduled_tasks
SET service_id = $1,
    name = $2,
    schedule = $3,
    command = $4,
    status = $5,
    last_run_at = $6,
    last_output = $7,
    updated_at = $8
WHERE id = $9;

-- name: DeleteScheduledTask :exec
DELETE FROM scheduled_tasks
WHERE id = $1;

-- name: UpdateScheduledTaskStatus :exec
UPDATE scheduled_tasks
SET status = $1, last_run_at = $2, last_output = $3, updated_at = $4
WHERE id = $5;

-- Service environment variables (internal/apps/vars/repository.go)

-- name: ResolveServiceEnvScope :one
SELECT s.project_id, s.environment_id, COALESCE(e.name, 'production') AS environment_name
FROM app_services s
LEFT JOIN environments e ON e.id = s.environment_id
WHERE s.id = $1;

-- name: UpsertServiceEnvVar :exec
INSERT INTO env_vars (
    id, project_id, service_id, environment_id, key, encrypted_value, is_secret, target, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (project_id, environment_id, service_id, key) WHERE service_id IS NOT NULL
DO UPDATE SET
    encrypted_value = EXCLUDED.encrypted_value,
    is_secret = EXCLUDED.is_secret,
    updated_at = EXCLUDED.updated_at;

-- name: UpdateServiceEnvVar :exec
UPDATE env_vars
SET key = $1, encrypted_value = $2, is_secret = $3, updated_at = $4
WHERE id = $5 AND service_id IS NOT NULL;

-- name: GetServiceEnvVarByID :one
SELECT
    id, service_id, COALESCE(environment_id, '') AS environment_id,
    key, encrypted_value, is_secret, created_at, updated_at
FROM env_vars
WHERE id = $1 AND service_id IS NOT NULL;

-- name: ListServiceEnvVarsByService :many
SELECT
    id, service_id, COALESCE(environment_id, '') AS environment_id,
    key, encrypted_value, is_secret, created_at, updated_at
FROM env_vars
WHERE service_id = $1
ORDER BY key ASC;

-- name: DeleteServiceEnvVar :exec
DELETE FROM env_vars
WHERE id = $1 AND service_id IS NOT NULL;

-- Service volumes (internal/apps/volumes/repository.go)

-- name: CreateServiceVolume :exec
INSERT INTO service_volumes (id, service_id, host_path, container_path, created_at)
VALUES ($1, $2, $3, $4, $5);

-- name: GetServiceVolumeByID :one
SELECT id, service_id, host_path, container_path, created_at
FROM service_volumes
WHERE id = $1;

-- name: ListServiceVolumesByService :many
SELECT id, service_id, host_path, container_path, created_at
FROM service_volumes
WHERE service_id = $1
ORDER BY created_at DESC;

-- name: UpdateServiceVolume :exec
UPDATE service_volumes
SET host_path = $1, container_path = $2
WHERE id = $3 AND service_id = $4;

-- name: DeleteServiceVolume :exec
DELETE FROM service_volumes
WHERE id = $1;
