import type {
  CodedockMeta,
  CodedockOrganization,
  CodedockServer,
  SystemStats,
  UserProfile,
} from '../interfaces';
import { apiRequest, unwrapArray, unwrapData } from './client';

export const InfrastructureApi = {
  async getMeta(url: string): Promise<CodedockMeta> {
    const res = await apiRequest<unknown>(url, '', '/api/meta');
    return unwrapData<CodedockMeta>(res);
  },

  async getMe(url: string, token: string): Promise<UserProfile> {
    const res = await apiRequest<unknown>(url, token, '/api/auth/me');
    return unwrapData<UserProfile>(res);
  },

  async listOrganizations(url: string, token: string): Promise<CodedockOrganization[]> {
    const res = await apiRequest<unknown>(url, token, '/api/organizations');
    return unwrapArray<CodedockOrganization>(res);
  },

  async startDeviceAuth(
    url: string,
    clientName = 'VS Code Extension'
  ): Promise<{
    deviceCode: string;
    userCode: string;
    verificationUri: string;
    verificationUriComplete: string;
    expiresIn: number;
    interval: number;
  }> {
    const res = await apiRequest<unknown>(url, '', '/api/auth/device/code', {
      method: 'POST',
      body: JSON.stringify({ clientName }),
    });
    return unwrapData(res);
  },

  async pollDeviceToken(
    url: string,
    deviceCode: string
  ): Promise<{
    status: 'pending' | 'approved' | 'denied';
    token?: string;
    email?: string;
    name?: string;
  }> {
    const res = await apiRequest<unknown>(url, '', '/api/auth/device/token', {
      method: 'POST',
      body: JSON.stringify({ deviceCode }),
    });
    return unwrapData(res);
  },

  async listServers(url: string, token: string): Promise<CodedockServer[]> {
    const res = await apiRequest<unknown>(url, token, '/api/servers');
    return unwrapArray<CodedockServer>(res);
  },

  async testServerSSH(
    url: string,
    token: string,
    serverId: string
  ): Promise<{ success: boolean; message?: string }> {
    const res = await apiRequest<{ success?: boolean; status?: string; message?: string }>(
      url,
      token,
      '/api/servers/test-ssh',
      {
        method: 'POST',
        body: JSON.stringify({ serverId }),
      }
    );
    return {
      success: res?.success ?? res?.status === 'success',
      message: res?.message,
    };
  },

  async getSystemStats(url: string, token: string): Promise<SystemStats> {
    const res = await apiRequest<unknown>(url, token, '/api/system/stats');
    return unwrapData<SystemStats>(res);
  },

  async askAiAssistant(
    url: string,
    token: string,
    prompt: string
  ): Promise<{
    reply: string;
    provider?: string;
    model?: string;
    steps?: Array<{ id: string; tool: string; label: string; status: string }>;
  }> {
    const res = await apiRequest<unknown>(url, token, '/api/ai/assistant/chat', {
      method: 'POST',
      body: JSON.stringify({
        messages: [{ role: 'user', content: prompt }],
        mode: 'agent',
        currentPath: '/vscode',
      }),
    });
    const data = unwrapData<{
      reply?: string;
      provider?: string;
      model?: string;
      steps?: Array<{ id: string; tool: string; label: string; status: string }>;
    }>(res);
    return {
      ...data,
      reply: data?.reply || 'No response returned from Codedock Copilot.',
    };
  },
};
