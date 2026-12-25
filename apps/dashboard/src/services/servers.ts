import type { CreateServerRequest, TestSSHRequest, UpdateServerRequest } from '@codedock/contracts';
import type { BaseResponse } from '#/interfaces/base';
import type {
  Server,
  ServerComponentStatus,
  ServerConnectionVerdict,
  ServerPortScanResult,
  ServerRateLimitConfig,
} from '#/interfaces/server';
import { apiClient } from '#/lib/api-client';
import { handleApiError } from '#/lib/error';

export const serverService = {
  list: async (): Promise<Server[]> => {
    try {
      const res = await apiClient.get<BaseResponse<Server[]>>('/servers');
      return res.data;
    } catch (err) {
      throw handleApiError(err);
    }
  },

  get: async (id: string): Promise<Server> => {
    try {
      const res = await apiClient.get<BaseResponse<Server>>(`/servers/${id}`);
      return res.data;
    } catch (err) {
      throw handleApiError(err);
    }
  },
  create: async (payload: CreateServerRequest): Promise<Server> => {
    try {
      const res = await apiClient.post<BaseResponse<Server>>('/servers', payload);
      return res.data;
    } catch (err) {
      throw handleApiError(err);
    }
  },

  update: async (id: string, payload: UpdateServerRequest): Promise<Server> => {
    try {
      const res = await apiClient.patch<BaseResponse<Server>>(`/servers/${id}`, payload);
      return res.data;
    } catch (err) {
      throw handleApiError(err);
    }
  },

  delete: async (id: string): Promise<void> => {
    try {
      await apiClient.delete<BaseResponse<null>>(`/servers/${id}`);
    } catch (err) {
      throw handleApiError(err);
    }
  },

  testSSH: async (payload: TestSSHRequest): Promise<{ success: boolean; message: string }> => {
    try {
      const res = await apiClient.post<BaseResponse<null>>('/servers/test-ssh', payload);
      return { success: true, message: res.message || 'SSH connection successful' };
    } catch (err) {
      const error = handleApiError(err);
      return { success: false, message: error.message };
    }
  },

  getComponents: async (id: string): Promise<ServerComponentStatus[]> => {
    try {
      const res = await apiClient.get<BaseResponse<ServerComponentStatus[]>>(
        `/servers/${id}/components`
      );
      return res.data;
    } catch (err) {
      throw handleApiError(err);
    }
  },

  scanPorts: async (id: string): Promise<ServerPortScanResult> => {
    try {
      const res = await apiClient.post<BaseResponse<ServerPortScanResult>>(
        `/servers/${id}/scan-ports`
      );
      return res.data;
    } catch (err) {
      throw handleApiError(err);
    }
  },

  getRateLimit: async (id: string): Promise<ServerRateLimitConfig> => {
    try {
      const res = await apiClient.get<BaseResponse<ServerRateLimitConfig>>(
        `/servers/${id}/rate-limit`
      );
      return res.data;
    } catch (err) {
      throw handleApiError(err);
    }
  },

  updateRateLimit: async (
    id: string,
    payload: ServerRateLimitConfig
  ): Promise<ServerRateLimitConfig> => {
    try {
      const res = await apiClient.put<BaseResponse<ServerRateLimitConfig>>(
        `/servers/${id}/rate-limit`,
        payload
      );
      return res.data;
    } catch (err) {
      throw handleApiError(err);
    }
  },

  getMonitorStreamUrl: (serverId: string, options?: ServerMonitorOptions): string => {
    return getServerMonitorStreamUrl(serverId, options);
  },

  scanTakeover: async (payload: TakeoverScanPayload): Promise<TakeoverScanResult> => {
    try {
      const fingerprint = payload.sshFingerprint.trim();
      if (!fingerprint) {
        throw new Error('SSH host key fingerprint is required.');
      }
      const res = await apiClient.post<BaseResponse<TakeoverScanResult>>('/system/takeover/scan', {
        host: formatTakeoverHost(payload.host, payload.port),
        sshUser: payload.sshUser,
        sshKey: payload.sshKey,
        sshFingerprint: fingerprint,
        ...(payload.platform ? { platform: payload.platform } : {}),
      });
      const rawStack = res.data?.stack;
      const containers = (rawStack?.containers ?? []).map((container) => ({
        ...container,
        ports: container.ports ?? [],
        env: container.env ?? {},
        volumes: container.volumes ?? [],
        labels: container.labels ?? {},
      }));
      return {
        runId: res.data?.runId ?? '',
        stack: {
          containers,
          composeProjects: rawStack?.composeProjects ?? [],
          platform: rawStack?.platform ?? 'docker',
          host: rawStack?.host ?? '',
        },
      };
    } catch (err) {
      throw handleApiError(err);
    }
  },

  adoptTakeover: async (payload: TakeoverAdoptPayload): Promise<void> => {
    try {
      await apiClient.post('/system/takeover/adopt', payload);
    } catch (err) {
      throw handleApiError(err);
    }
  },
};

export interface TakeoverScanPayload {
  host: string;
  port?: number;
  sshUser: string;
  sshKey: string;
  sshFingerprint: string;
  platform?: string;
}

export interface TakeoverDiscoveredContainer {
  name: string;
  image: string;
  ports: string[];
  env: Record<string, string>;
  volumes: string[];
  labels: Record<string, string>;
  status: string;
  composeProject?: string;
}

export interface TakeoverScanResult {
  runId: string;
  stack: {
    containers: TakeoverDiscoveredContainer[];
    composeProjects: string[];
    platform: string;
    host: string;
  };
}

export interface TakeoverAdoptPayload {
  runId: string;
  projectName: string;
  serviceNames: string[];
  importEnv?: boolean;
}

function formatTakeoverHost(host: string, port?: number): string {
  const trimmed = host.trim();
  if (!trimmed || !port) return trimmed;
  if (/^\[.+\]:\d+$/.test(trimmed)) return trimmed;
  if (trimmed.startsWith('[') && trimmed.endsWith(']')) {
    return `${trimmed}:${port}`;
  }
  if (trimmed.includes(':') && trimmed.indexOf(':') !== trimmed.lastIndexOf(':')) {
    return `[${trimmed}]:${port}`;
  }
  if (/:\d+$/.test(trimmed)) return trimmed;
  return `${trimmed}:${port}`;
}

export interface ServerMonitorOptions {
  format?: 'stats' | 'usage';
}

export function getServerMonitorStreamUrl(
  serverId: string,
  options?: ServerMonitorOptions
): string {
  const params = new URLSearchParams({ serverId });
  if (options?.format) {
    params.set('format', options.format);
  }
  return `/api/system/monitor/stream?${params.toString()}`;
}

export const listServers = serverService.list;
export const getServer = serverService.get;
export const createServer = serverService.create;
export const updateServer = serverService.update;
export const removeServer = serverService.delete;

export async function testServerConnection(
  payload: TestSSHRequest
): Promise<ServerConnectionVerdict> {
  const result = await serverService.testSSH(payload);
  return { ok: result.success, message: result.message };
}

export type { ServerConnectionVerdict } from '#/interfaces/server';
