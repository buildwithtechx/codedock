/**
 * Centralized TanStack Query key factories for the Codedock dashboard.
 *
 * Every query hook and cache invalidation should derive keys from here
 * so invalidations stay consistent across domains and never drift.
 */
export const queryKeys = {
  auth: {
    all: ['auth'] as const,
  },
  projects: {
    all: ['projects'] as const,
    list: (organizationId?: string | null, params?: unknown) =>
      ['projects', 'listProjects', organizationId, params] as const,
    detail: (id: string) => ['projects', 'getProject', id] as const,
    vars: (id: string) => ['projects', 'getVars', id] as const,
    domains: (projectId: string) => ['projects', projectId, 'domains'] as const,
    allList: (organizationId?: string | null) =>
      ['projects', 'all', organizationId ?? 'default'] as const,
  },
  projectSettings: {
    all: ['projectSettings'] as const,
    tokens: (projectId: string) => ['projectSettings', 'listTokens', projectId] as const,
    members: (projectId: string) => ['projectSettings', 'listMembers', projectId] as const,
    rollbackCapacity: (projectId: string) =>
      ['projectSettings', 'rollbackCapacity', projectId] as const,
  },
  serviceSettings: {
    all: ['serviceSettings'] as const,
    webhooks: (serviceId: string) => ['serviceSettings', 'listWebhooks', serviceId] as const,
  },
  apps: {
    all: ['apps'] as const,
    detail: (id: string) => ['apps', 'getApp', id] as const,
    volumes: (serviceId: string) => ['apps', serviceId, 'volumes'] as const,
    routeRules: (serviceId: string) => ['apps', serviceId, 'routeRules'] as const,
    autoscaling: (serviceId: string) => ['apps', serviceId, 'autoscaling'] as const,
    runtimeMetrics: (serviceId: string) => ['apps', serviceId, 'runtimeMetrics'] as const,
    runtimeStatus: (serviceId: string) => ['apps', serviceId, 'runtimeStatus'] as const,
  },
  scheduledTasks: {
    all: ['scheduled-tasks'] as const,
    byService: (serviceId: string) => ['scheduled-tasks', serviceId] as const,
    detail: (id: string) => ['scheduled-tasks', 'getScheduledTask', id] as const,
  },
  deployments: {
    all: ['deployments'] as const,
    detail: (id: string) => ['deployments', id] as const,
  },
  databases: {
    all: ['databases'] as const,
    list: (projectId?: string) =>
      projectId ? (['databases', 'list', projectId] as const) : (['databases', 'list'] as const),
    detail: (id: string) => ['databases', id] as const,
    tables: (id: string) => ['databases', id, 'tables'] as const,
    rows: (id: string, table: string, params?: unknown) =>
      ['databases', id, 'tables', table, params] as const,
    redisKeys: (id: string, pattern?: string) => ['databases', id, 'redisKeys', pattern] as const,
    networking: (id: string) => ['databases', id, 'networking'] as const,
  },
  backups: {
    all: ['backups'] as const,
    operations: (scope?: unknown) => ['backups', 'operations', scope] as const,
    restoreReview: (recordId: string, targetId?: string) =>
      ['backups', 'restoreReview', recordId, targetId] as const,
  },
  servers: {
    all: ['servers'] as const,
    detail: (id: string) => ['servers', id] as const,
    takeover: (serverId: string) => ['servers', serverId, 'takeover'] as const,
  },
  clusters: {
    all: ['clusters'] as const,
    byProject: (projectId: string) => ['clusters', 'project', projectId] as const,
    databases: (clusterId: string) => ['clusters', clusterId, 'databases'] as const,
    review: (clusterId: string, action?: string) =>
      ['clusters', clusterId, 'review', action] as const,
  },
  canvas: {
    all: ['canvas'] as const,
    environment: (environmentId: string) => ['canvas', environmentId] as const,
  },
  compose: {
    all: ['compose'] as const,
    stacks: (projectId: string) => ['compose', 'stacks', projectId] as const,
  },
  settings: {
    all: ['settings'] as const,
    current: ['settings', 'getSettings'] as const,
    public: ['settings', 'getPublicSettings'] as const,
    setupStatus: ['settings', 'getSetupStatus'] as const,
    ai: ['settings', 'getAISettings'] as const,
    gitApps: ['settings', 'getGitApps', 'github'] as const,
    updateStatus: ['settings', 'getUpdateStatus'] as const,
  },
  system: {
    all: ['system'] as const,
    stats: ['system', 'stats'] as const,
  },
} as const;
