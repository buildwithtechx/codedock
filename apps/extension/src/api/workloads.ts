import type { CodedockApp, CodedockProject, ServiceVariable } from '../interfaces';
import { apiRequest, unwrapArray } from './client';

export const WorkloadsApi = {
  async listProjects(url: string, token: string): Promise<CodedockProject[]> {
    const limit = 100;
    const all: CodedockProject[] = [];
    for (let page = 1; page <= 100; page++) {
      const res = await apiRequest<unknown>(
        url,
        token,
        `/api/projects?page=${page}&limit=${limit}`
      );
      const pageItems = unwrapArray<CodedockProject>(res);
      all.push(...pageItems);
      const data =
        res && typeof res === 'object' && 'data' in res
          ? (res as { data?: unknown }).data
          : undefined;
      const totalPages = Number(
        (data && typeof data === 'object' && 'totalPages' in data
          ? (data as { totalPages?: unknown }).totalPages
          : undefined) ??
          (res && typeof res === 'object' && 'totalPages' in res
            ? (res as { totalPages?: unknown }).totalPages
            : 0)
      );
      if (!totalPages || page >= totalPages || pageItems.length === 0) {
        break;
      }
    }
    return all;
  },

  async listApps(url: string, token: string): Promise<CodedockApp[]> {
    const res = await apiRequest<unknown>(url, token, '/api/services');
    return unwrapArray<CodedockApp>(res);
  },

  async redeployApp(url: string, token: string, appId: string): Promise<void> {
    await apiRequest<void>(url, token, `/api/services/${encodeURIComponent(appId)}/redeploy`, {
      method: 'POST',
    });
  },

  async restartApp(url: string, token: string, appId: string): Promise<void> {
    await apiRequest<void>(url, token, `/api/services/${encodeURIComponent(appId)}/restart`, {
      method: 'POST',
    });
  },

  async stopApp(url: string, token: string, appId: string): Promise<void> {
    await apiRequest<void>(url, token, `/api/services/${encodeURIComponent(appId)}/stop`, {
      method: 'POST',
    });
  },

  async getAppVariables(url: string, token: string, serviceId: string): Promise<ServiceVariable[]> {
    const res = await apiRequest<unknown>(
      url,
      token,
      `/api/services/${encodeURIComponent(serviceId)}/variables`
    );
    return unwrapArray<ServiceVariable>(res);
  },
};
