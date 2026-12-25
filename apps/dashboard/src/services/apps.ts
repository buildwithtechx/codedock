import type { BaseResponse } from '#/interfaces/base';
import type {
  AppService,
  CreateAppResponse,
  CreateAppServiceRequest,
  CreateServiceVarRequest,
  GetAppResponse,
  ListAppsResponse,
  ListVariablesResponse,
  RuntimeOperationStatus,
  UpdateAppResponse,
  UpdateAppServiceRequest,
  UpdateServiceVarRequest,
  Variable,
} from '#/interfaces/services';
import type {
  InstallAppInput,
  InstallPreview,
  OneClickAppDetails,
  OneClickDeployRequest,
  OneClickDeployResponse,
} from '#/interfaces/templates';
import { apiClient } from '#/lib/api-client';
import { handleApiError } from '#/lib/error';

export const appsService = {
  listByOrganization: async (organizationId: string): Promise<ListAppsResponse> => {
    try {
      return await apiClient.get<ListAppsResponse>(
        `/services?organizationId=${encodeURIComponent(organizationId)}`
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listByProject: async (projectId: string, environmentId?: string): Promise<ListAppsResponse> => {
    try {
      const url = environmentId
        ? `/projects/${projectId}/services?environmentId=${encodeURIComponent(environmentId)}`
        : `/projects/${projectId}/services`;
      return await apiClient.get<ListAppsResponse>(url);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listByEnvironment: async (environmentId: string): Promise<ListAppsResponse> => {
    try {
      return await apiClient.get<ListAppsResponse>(`/environments/${environmentId}/services`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getApp: async (appId: string): Promise<GetAppResponse> => {
    try {
      return await apiClient.get<GetAppResponse>(`/services/${appId}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  createApp: async (
    environmentId: string,
    payload: CreateAppServiceRequest
  ): Promise<CreateAppResponse> => {
    try {
      return await apiClient.post<CreateAppResponse>(
        `/environments/${environmentId}/services`,
        payload
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  updateApp: async (
    appId: string,
    payload: UpdateAppServiceRequest
  ): Promise<UpdateAppResponse> => {
    try {
      return await apiClient.put<UpdateAppResponse>(`/services/${appId}`, payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  deleteApp: async (appId: string): Promise<void> => {
    try {
      await apiClient.delete(`/services/${appId}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  stopApp: async (appId: string): Promise<void> => {
    try {
      await apiClient.post(`/services/${appId}/stop`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  redeployApp: async (appId: string): Promise<void> => {
    try {
      await apiClient.post(`/services/${appId}/redeploy`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  restartApp: async (appId: string): Promise<void> => {
    try {
      await apiClient.post(`/services/${appId}/restart`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listVariables: async (appId: string): Promise<ListVariablesResponse> => {
    try {
      return await apiClient.get<ListVariablesResponse>(`/services/${appId}/variables`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  createVariable: async (
    appId: string,
    payload: CreateServiceVarRequest
  ): Promise<BaseResponse<Variable>> => {
    try {
      return await apiClient.post<BaseResponse<Variable>>(`/services/${appId}/variables`, payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  updateVariable: async (
    appId: string,
    varId: string,
    payload: UpdateServiceVarRequest
  ): Promise<BaseResponse<Variable>> => {
    try {
      return await apiClient.put<BaseResponse<Variable>>(
        `/services/${appId}/variables/${varId}`,
        payload
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  deleteVariable: async (appId: string, varId: string): Promise<void> => {
    try {
      await apiClient.delete(`/services/${appId}/variables/${varId}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listLogDrains: async (appId: string): Promise<any[]> => {
    try {
      const response = await apiClient.get<any>(`/services/${appId}/log-drains`);
      return response.data?.data || [];
    } catch (error) {
      throw handleApiError(error);
    }
  },

  createLogDrain: async (appId: string, data: any): Promise<any> => {
    try {
      const response = await apiClient.post<any>(`/services/${appId}/log-drains`, data);
      return response.data;
    } catch (error) {
      throw handleApiError(error);
    }
  },

  deleteLogDrain: async (appId: string, drainId: string): Promise<void> => {
    try {
      await apiClient.delete(`/services/${appId}/log-drains/${drainId}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listInstalled: async (organizationId: string): Promise<AppService[]> => {
    try {
      const response = await apiClient.get<BaseResponse<AppService[]>>(
        `/services?organizationId=${encodeURIComponent(organizationId)}`
      );
      return response.data;
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listCatalog: async (): Promise<OneClickAppDetails[]> => {
    try {
      const response = await apiClient.get<{ data: OneClickAppDetails[] }>('/one-click');
      return response.data;
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getCatalogApp: async (appId: string): Promise<OneClickAppDetails> => {
    try {
      const response = await apiClient.get<{ data: OneClickAppDetails }>(
        `/one-click/${encodeURIComponent(appId)}`
      );
      return response.data;
    } catch (error) {
      throw handleApiError(error);
    }
  },

  reviewInstall: async (payload: InstallAppInput): Promise<InstallPreview> => {
    try {
      const response = await apiClient.post<{ data: InstallPreview }>('/one-click/review', payload);
      return response.data;
    } catch (error) {
      throw handleApiError(error);
    }
  },

  deployCatalogApp: async (payload: OneClickDeployRequest): Promise<OneClickDeployResponse> => {
    try {
      return await apiClient.post<OneClickDeployResponse>('/one-click/deploy', payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  addCustom: async (template: unknown): Promise<OneClickAppDetails> => {
    try {
      const response = await apiClient.post<{ data: OneClickAppDetails }>(
        '/one-click/custom',
        template
      );
      return response.data;
    } catch (error) {
      throw handleApiError(error);
    }
  },

  removeCustom: async (appId: string): Promise<void> => {
    try {
      await apiClient.delete(`/one-click/custom/${encodeURIComponent(appId)}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listVolumes: async (serviceId: string): Promise<any> => {
    try {
      const response = await apiClient.get<any>(
        `/services/${encodeURIComponent(serviceId)}/volumes`
      );
      return response.data;
    } catch (error) {
      throw handleApiError(error);
    }
  },

  createVolume: async (
    serviceId: string,
    payload: { hostPath: string; containerPath: string }
  ): Promise<any> => {
    try {
      return await apiClient.post(`/services/${encodeURIComponent(serviceId)}/volumes`, payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  deleteVolume: async (serviceId: string, volumeId: string): Promise<void> => {
    try {
      await apiClient.delete(
        `/services/${encodeURIComponent(serviceId)}/volumes/${encodeURIComponent(volumeId)}`
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  emptyVolume: async (serviceId: string, volumeId: string): Promise<void> => {
    try {
      await apiClient.post(
        `/services/${encodeURIComponent(serviceId)}/volumes/${encodeURIComponent(volumeId)}/empty`
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  updateBuildSettings: async (serviceId: string, data: Record<string, string>): Promise<void> => {
    try {
      await apiClient.put(`/services/${encodeURIComponent(serviceId)}/build`, data);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  updateRuntimeMode: async (serviceId: string, data: Record<string, unknown>): Promise<void> => {
    try {
      const appRes = await apiClient.get<any>(`/services/${encodeURIComponent(serviceId)}`);
      const app = appRes.data?.data || appRes.data;
      await apiClient.put(`/services/${encodeURIComponent(serviceId)}`, { ...app, ...data });
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getRuntime: async <T>(serviceId: string): Promise<BaseResponse<T>> => {
    try {
      return await apiClient.get<BaseResponse<T>>(
        `/services/${encodeURIComponent(serviceId)}/runtime`
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  observeRuntime: async <T>(serviceId: string): Promise<BaseResponse<T>> => {
    try {
      return await apiClient.get<BaseResponse<T>>(
        `/services/${encodeURIComponent(serviceId)}/runtime/observe`
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getRuntimeLogs: async (serviceId: string): Promise<BaseResponse<string>> => {
    try {
      return await apiClient.get<BaseResponse<string>>(
        `/services/${encodeURIComponent(serviceId)}/runtime/logs`
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  execRuntime: async (serviceId: string, command: string[]): Promise<BaseResponse<string>> => {
    try {
      return await apiClient.post<BaseResponse<string>>(
        `/services/${encodeURIComponent(serviceId)}/runtime/exec`,
        { command }
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  reviewRuntime: async <T>(
    serviceId: string,
    payload: { target: unknown; revision?: number }
  ): Promise<BaseResponse<T>> => {
    try {
      return await apiClient.post<BaseResponse<T>>(
        `/services/${encodeURIComponent(serviceId)}/runtime/review`,
        payload
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getRuntimeOperation: async (
    serviceId: string,
    operationId: string
  ): Promise<BaseResponse<RuntimeOperationStatus>> => {
    try {
      return await apiClient.get<BaseResponse<RuntimeOperationStatus>>(
        `/services/${encodeURIComponent(serviceId)}/runtime/operation?operationId=${encodeURIComponent(operationId)}`
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  applyRuntime: async (
    serviceId: string,
    payload: { operationId?: string; confirmation?: string }
  ): Promise<void> => {
    try {
      await apiClient.post(`/services/${encodeURIComponent(serviceId)}/runtime/apply`, payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listRouteRules: async <T>(serviceId: string): Promise<T[]> => {
    try {
      const res = await apiClient.get<{ data: T[] }>(
        `/services/${encodeURIComponent(serviceId)}/route-rules`
      );
      return res.data || [];
    } catch (error) {
      throw handleApiError(error);
    }
  },

  createRouteRule: async (
    serviceId: string,
    payload: { name: string; ruleType: string; spec: Record<string, unknown>; enabled: boolean }
  ): Promise<void> => {
    try {
      await apiClient.post(`/services/${encodeURIComponent(serviceId)}/route-rules`, payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  deleteRouteRule: async (serviceId: string, ruleId: string): Promise<void> => {
    try {
      await apiClient.delete(
        `/services/${encodeURIComponent(serviceId)}/route-rules/${encodeURIComponent(ruleId)}`
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getAutoscaling: async <T>(serviceId: string): Promise<{ data: T }> => {
    try {
      return await apiClient.get<{ data: T }>(
        `/services/${encodeURIComponent(serviceId)}/autoscaling`
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  saveAutoscaling: async <T>(serviceId: string, policy: T): Promise<{ data: T }> => {
    try {
      return await apiClient.put<{ data: T }>(
        `/services/${encodeURIComponent(serviceId)}/autoscaling`,
        policy
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },
};

export const appsApi = appsService;
