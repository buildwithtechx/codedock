import type { CodedockApp, CodedockProject, ServiceVariable } from '../interfaces';
import { apiRequest, unwrapArray } from './client';

export const WorkloadsApi = {
  async listProjects(url: string, token: string): Promise<CodedockProject[]> {
    const res = await apiRequest<unknown>(url, token, '/api/projects');
    return unwrapArray<CodedockProject>(res);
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
