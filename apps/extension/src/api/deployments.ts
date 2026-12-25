import type { CodedockDeployment, CodedockOrganization } from '../interfaces';
import { apiRequest, unwrapArray, unwrapData } from './client';

async function resolveOrganizationId(url: string, token: string): Promise<string | undefined> {
  const res = await apiRequest<unknown>(url, token, '/api/organizations');
  const orgs = unwrapArray<CodedockOrganization>(res);
  return orgs[0]?.id;
}

export const DeploymentsApi = {
  async listDeployments(
    url: string,
    token: string,
    limit: number = 20,
    organizationId?: string
  ): Promise<CodedockDeployment[]> {
    const orgId = organizationId?.trim() || (await resolveOrganizationId(url, token));
    if (!orgId) {
      return [];
    }

    const params = new URLSearchParams({
      organizationId: orgId,
      limit: String(limit),
    });
    const res = await apiRequest<unknown>(url, token, `/api/deployments?${params.toString()}`);
    return unwrapArray<CodedockDeployment>(res);
  },

  async getDeploymentLogs(url: string, token: string, deploymentId: string): Promise<string> {
    const res = await apiRequest<unknown>(
      url,
      token,
      `/api/deployments/${encodeURIComponent(deploymentId)}/logs`
    );
    const data = unwrapData<unknown>(res);
    if (typeof data === 'string') {
      return data;
    }
    if (typeof data === 'object' && data !== null && 'buildLogs' in data) {
      const logs = (data as { buildLogs?: unknown }).buildLogs;
      return typeof logs === 'string' ? logs : '';
    }
    return '';
  },
};
