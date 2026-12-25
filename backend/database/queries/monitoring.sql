-- name: UpsertAttentionIssue :exec
INSERT INTO attention_issues (
    id, organization_id, kind, subject, project_id, service_id, severity, status,
    title, detail, remediation, action, action_params, occurrences,
    first_seen, last_seen, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, 'open',
    $8, $9, $10, $11, $12, 1,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
)
ON CONFLICT (organization_id, kind, subject) DO UPDATE SET
    project_id = EXCLUDED.project_id,
    service_id = EXCLUDED.service_id,
    severity = EXCLUDED.severity,
    status = CASE WHEN attention_issues.status = 'resolved' THEN 'open' ELSE attention_issues.status END,
    title = EXCLUDED.title,
    detail = EXCLUDED.detail,
    remediation = EXCLUDED.remediation,
    action = EXCLUDED.action,
    action_params = EXCLUDED.action_params,
    occurrences = attention_issues.occurrences + 1,
    last_seen = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP;

-- name: GetAttentionIssueByID :one
SELECT id, organization_id, kind, subject, project_id, service_id, severity, status,
       title, detail, remediation, action, action_params, occurrences,
       first_seen, last_seen, updated_at
FROM attention_issues
WHERE id = $1;

-- name: ListAttentionIssues :many
SELECT id, organization_id, kind, subject, project_id, service_id, severity, status,
       title, detail, remediation, action, action_params, occurrences,
       first_seen, last_seen, updated_at
FROM attention_issues
WHERE organization_id = $1
  AND ($2::text = '' OR status = $2::text)
ORDER BY last_seen DESC
LIMIT $3;

-- name: CountOpenAttentionIssues :one
SELECT COUNT(*)
FROM attention_issues
WHERE organization_id = $1 AND status = 'open';

-- name: SetAttentionIssueStatus :execrows
UPDATE attention_issues
SET status = $3,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND organization_id = $2;

-- name: ResolveAllOpenAttentionIssues :exec
UPDATE attention_issues
SET status = 'resolved',
    updated_at = CURRENT_TIMESTAMP
WHERE organization_id = $1 AND status = 'open';

-- name: ResolveMissingAttentionIssues :exec
UPDATE attention_issues
SET status = 'resolved',
    updated_at = CURRENT_TIMESTAMP
WHERE organization_id = $1
  AND status = 'open'
  AND (kind || ':' || subject) <> ALL($2::text[]);

-- name: AppendAttentionIssueDetail :exec
UPDATE attention_issues
SET detail = right(detail || E'\n' || $2::text, 8192),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: ClearResolvedAttentionIssues :execrows
DELETE FROM attention_issues
WHERE organization_id = $1 AND status = 'resolved';

-- name: UpsertTrafficBucket :exec
INSERT INTO traffic_buckets (
    bucket_minute, project_id, domain, path, status, requests, bytes, duration_ms
) VALUES (
    $1, $2, $3, $4, $5, 1, $6, $7
)
ON CONFLICT (bucket_minute, project_id, domain, path, status) DO UPDATE SET
    requests = traffic_buckets.requests + 1,
    bytes = traffic_buckets.bytes + EXCLUDED.bytes,
    duration_ms = traffic_buckets.duration_ms + EXCLUDED.duration_ms;

-- name: UpsertTrafficVisitor :exec
INSERT INTO traffic_visitors (day, project_id, ip, country, requests, bytes)
VALUES ($1, $2, $3, $4, 1, $5)
ON CONFLICT (day, project_id, ip) DO UPDATE SET
    requests = traffic_visitors.requests + 1,
    bytes = traffic_visitors.bytes + EXCLUDED.bytes,
    country = CASE WHEN traffic_visitors.country = '' THEN EXCLUDED.country ELSE traffic_visitors.country END;

-- name: GetTrafficSummary :one
SELECT COUNT(*) AS bucket_count,
       COALESCE(SUM(requests), 0)::bigint AS total_requests,
       COALESCE(SUM(bytes), 0)::bigint AS total_bytes,
       COALESCE(SUM(duration_ms), 0)::bigint AS total_duration_ms,
       COALESCE(SUM(CASE WHEN status >= 500 THEN requests ELSE 0 END), 0)::bigint AS error_requests
FROM traffic_buckets
WHERE project_id = $1
  AND ($2::text = '' OR domain = $2::text)
  AND ($3::text = '' OR bucket_minute >= $3::text)
  AND ($4::text = '' OR bucket_minute <= $4::text);

-- name: GetTrafficSeries :many
SELECT bucket_minute,
       COALESCE(SUM(requests), 0)::bigint AS requests,
       COALESCE(SUM(bytes), 0)::bigint AS bytes,
       COALESCE(SUM(CASE WHEN status >= 500 THEN requests ELSE 0 END), 0)::bigint AS errors
FROM traffic_buckets
WHERE project_id = $1
  AND ($2::text = '' OR domain = $2::text)
  AND ($3::text = '' OR bucket_minute >= $3::text)
  AND ($4::text = '' OR bucket_minute <= $4::text)
GROUP BY bucket_minute
ORDER BY bucket_minute ASC
LIMIT 1500;

-- name: GetTrafficStatusBreakdown :many
SELECT status,
       COALESCE(SUM(requests), 0)::bigint AS requests
FROM traffic_buckets
WHERE project_id = $1
  AND ($2::text = '' OR domain = $2::text)
  AND ($3::text = '' OR bucket_minute >= $3::text)
  AND ($4::text = '' OR bucket_minute <= $4::text)
GROUP BY status
ORDER BY requests DESC
LIMIT 20;

-- name: GetTrafficTopPaths :many
SELECT path,
       COALESCE(SUM(requests), 0)::bigint AS requests,
       COALESCE(SUM(bytes), 0)::bigint AS bytes
FROM traffic_buckets
WHERE project_id = $1
  AND ($2::text = '' OR domain = $2::text)
  AND ($3::text = '' OR bucket_minute >= $3::text)
  AND ($4::text = '' OR bucket_minute <= $4::text)
  AND path <> ''
GROUP BY path
ORDER BY requests DESC
LIMIT 25;

-- name: GetTrafficGeo :many
SELECT COALESCE(NULLIF(country, ''), 'unknown')::text AS country,
       COALESCE(SUM(requests), 0)::bigint AS requests,
       COUNT(DISTINCT ip)::bigint AS visitors,
       COALESCE(SUM(bytes), 0)::bigint AS bytes
FROM traffic_visitors
WHERE project_id = $1
  AND day >= $2
  AND day <= $3
GROUP BY COALESCE(NULLIF(country, ''), 'unknown')
ORDER BY requests DESC
LIMIT 50;

-- name: GetTrafficPathsEnabled :one
SELECT enabled
FROM traffic_paths
WHERE project_id = $1;

-- name: UpsertTrafficPathsEnabled :exec
INSERT INTO traffic_paths (project_id, enabled, updated_at)
VALUES ($1, $2, CURRENT_TIMESTAMP)
ON CONFLICT (project_id) DO UPDATE SET
    enabled = EXCLUDED.enabled,
    updated_at = CURRENT_TIMESTAMP;

-- name: DeleteTrafficBucketsBefore :exec
DELETE FROM traffic_buckets
WHERE bucket_minute < $1;

-- name: DeleteTrafficVisitorsBefore :exec
DELETE FROM traffic_visitors
WHERE day < $1;

-- name: GetTelemetrySettings :one
SELECT id, telemetry_enabled
FROM server_settings
LIMIT 1;

-- name: CountTelemetryServices :one
SELECT COUNT(*)
FROM app_services;
