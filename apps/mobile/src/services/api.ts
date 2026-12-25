import axios from 'axios';
import type {
  CodedockApp,
  CodedockDatabase,
  CodedockDeployment,
  CodedockMeta,
  CodedockOrganization,
  CodedockProject,
  CodedockServer,
  UserProfile,
} from '@/interfaces';
import { env } from '@/env';
import { cleanUrl } from '@/utils';

export const DEFAULT_CLOUD_URL = env.EXPO_PUBLIC_CODEDOCK_CLOUD_URL;

interface ApiEnvelope<T> {
  status?: string;
  message?: string;
  data?: T;
}

function isEnvelope(value: unknown): value is ApiEnvelope<unknown> {
  return (
    typeof value === 'object' &&
    value !== null &&
    'data' in value &&
    ('status' in value || 'message' in value)
  );
}

function unwrapData<T>(payload: unknown): T {
  if (isEnvelope(payload)) {
    return payload.data as T;
  }
  return payload as T;
}

function unwrapList<T>(payload: unknown, keys: string[] = []): T[] {
  const inner = unwrapData<unknown>(payload);
  if (Array.isArray(inner)) return inner as T[];
  if (inner && typeof inner === 'object') {
    const record = inner as Record<string, unknown>;
    for (const key of ['records', 'items', ...keys]) {
      if (Array.isArray(record[key])) return record[key] as T[];
    }
  }
  if (payload && typeof payload === 'object') {
    const record = payload as Record<string, unknown>;
    for (const key of ['records', 'items', ...keys]) {
      if (Array.isArray(record[key])) return record[key] as T[];
    }
  }
  return [];
}

function createClient(url: string, token: string = '') {
  return axios.create({
    baseURL: cleanUrl(url),
    headers: {
      Accept: 'application/json',
      ...(token ? { Authorization: `Bearer ${token.trim()}` } : {}),
    },
    timeout: 15000,
  });
}

export const MobileApi = {
  async startDeviceAuth(
    url: string,
    clientName: string = 'Codedock Mobile'
  ): Promise<{
    deviceCode: string;
    userCode: string;
    verificationUri: string;
    verificationUriComplete: string;
    expiresIn: number;
    interval: number;
  }> {
    const client = createClient(url);
    const { data } = await client.post('/api/auth/device/code', { clientName });
    return unwrapData(data);
  },

  async pollDeviceToken(
    url: string,
    deviceCode: string
  ): Promise<{
    status: 'pending' | 'approved' | 'denied';
    token?: string;
    email?: string;
    name?: string;
    message?: string;
  }> {
    const client = createClient(url);
    const { data } = await client.post('/api/auth/device/token', { deviceCode });
    return unwrapData(data);
  },

  async getMeta(url: string): Promise<CodedockMeta> {
    const client = createClient(url);
    const { data } = await client.get<unknown>('/api/meta');
    return unwrapData<CodedockMeta>(data);
  },

  async getMe(url: string, token: string): Promise<UserProfile> {
    const client = createClient(url, token);
    const { data } = await client.get<unknown>('/api/auth/me');
    return unwrapData<UserProfile>(data);
  },

  async listOrganizations(url: string, token: string): Promise<CodedockOrganization[]> {
    const client = createClient(url, token);
    const { data } = await client.get<unknown>('/api/organizations');
    return unwrapList<CodedockOrganization>(data);
  },

  async listProjects(url: string, token: string): Promise<CodedockProject[]> {
    const client = createClient(url, token);
    const { data } = await client.get<unknown>('/api/projects');
    return unwrapList<CodedockProject>(data, ['projects']);
  },

  async listApps(url: string, token: string, projectId?: string): Promise<CodedockApp[]> {
    const client = createClient(url, token);
    const endpoint = projectId
      ? `/api/projects/${encodeURIComponent(projectId)}/services`
      : '/api/services';
    const { data } = await client.get<unknown>(endpoint);
    return unwrapList<CodedockApp>(data, ['services']);
  },

  async redeployApp(url: string, token: string, appId: string): Promise<void> {
    const client = createClient(url, token);
    await client.post(`/api/services/${encodeURIComponent(appId)}/redeploy`);
  },

  async restartApp(url: string, token: string, appId: string): Promise<void> {
    const client = createClient(url, token);
    await client.post(`/api/services/${encodeURIComponent(appId)}/restart`);
  },

  async stopApp(url: string, token: string, appId: string): Promise<void> {
    const client = createClient(url, token);
    await client.post(`/api/services/${encodeURIComponent(appId)}/stop`);
  },

  async listDatabases(url: string, token: string): Promise<CodedockDatabase[]> {
    const client = createClient(url, token);
    const { data } = await client.get<unknown>('/api/databases');
    return unwrapList<CodedockDatabase>(data);
  },

  async restartDatabase(url: string, token: string, dbId: string): Promise<void> {
    const client = createClient(url, token);
    await client.post(`/api/databases/${encodeURIComponent(dbId)}/restart`);
  },

  async startDatabase(url: string, token: string, dbId: string): Promise<void> {
    const client = createClient(url, token);
    await client.post(`/api/databases/${encodeURIComponent(dbId)}/start`);
  },

  async stopDatabase(url: string, token: string, dbId: string): Promise<void> {
    const client = createClient(url, token);
    await client.post(`/api/databases/${encodeURIComponent(dbId)}/stop`);
  },

  async revealDatabaseCredentials(
    url: string,
    token: string,
    dbId: string
  ): Promise<{ password?: string }> {
    const client = createClient(url, token);
    const { data } = await client.post<unknown>(
      `/api/databases/${encodeURIComponent(dbId)}/credentials/reveal`
    );
    return unwrapData<{ password?: string }>(data) ?? {};
  },

  async listServers(url: string, token: string): Promise<CodedockServer[]> {
    const client = createClient(url, token);
    const { data } = await client.get<unknown>('/api/servers');
    return unwrapList<CodedockServer>(data);
  },

  async listDeployments(
    url: string,
    token: string,
    limit: number = 20,
    organizationId?: string
  ): Promise<CodedockDeployment[]> {
    let orgId = organizationId?.trim();
    if (!orgId) {
      const orgs = await MobileApi.listOrganizations(url, token);
      orgId = orgs[0]?.id;
    }
    if (!orgId) {
      return [];
    }

    const client = createClient(url, token);
    const { data } = await client.get<unknown>('/api/deployments', {
      params: { organizationId: orgId, limit },
    });
    return unwrapList<CodedockDeployment>(data);
  },

  async getDeploymentLogs(url: string, token: string, id: string): Promise<string> {
    const client = createClient(url, token);
    const { data } = await client.get<unknown>(`/api/deployments/${encodeURIComponent(id)}/logs`);
    const inner = unwrapData<unknown>(data);
    if (typeof inner === 'string') return inner;
    if (inner && typeof inner === 'object') {
      const record = inner as { buildLogs?: unknown; logs?: unknown };
      if (typeof record.buildLogs === 'string') return record.buildLogs;
      if (typeof record.logs === 'string') return record.logs;
    }
    return '';
  },

  async registerDeviceToken(
    url: string,
    token: string,
    deviceToken: string,
    platform: string
  ): Promise<void> {
    const client = createClient(url, token);
    await client.post('/api/notifications/devices', {
      token: deviceToken,
      platform,
    });
  },

  async askAiCopilot(url: string, token: string, prompt: string): Promise<string> {
    const client = createClient(url, token);
    const { data } = await client.post<unknown>('/api/ai/chat', {
      messages: [{ role: 'user', content: prompt }],
      mode: 'agent',
      currentPath: '/mobile',
    });
    const result = unwrapData<{ reply?: string }>(data);
    return result?.reply || 'No response returned from Codedock Copilot.';
  },
};
