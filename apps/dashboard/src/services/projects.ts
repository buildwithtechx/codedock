import type {
  AddMemberRequest,
  CreateProjectRequest,
  CreateTokenRequest,
  CreateWebhookRequest,
  ProjectMember,
  ProjectToken,
  RollbackCapacityUI,
  ServiceWebhook,
  UpdateRollbackSettingsRequest,
} from '@codedock/contracts';
import type { BaseResponse } from '#/interfaces/base';
import type {
  CreateProjectResponse,
  GetProjectResponse,
  ListDomainsResponse,
  ListProjectsResponse,
} from '#/interfaces/projects';
import { apiClient } from '#/lib/api-client';
import { handleApiError } from '#/lib/error';

export const projectsService = {
  listProjects: async (
    organizationId?: string,
    params?: { page?: number; limit?: number }
  ): Promise<ListProjectsResponse> => {
    try {
      const searchParams = new URLSearchParams();
      if (organizationId) searchParams.set('organizationId', organizationId);
      if (params?.page) searchParams.set('page', String(params.page));
      if (params?.limit) searchParams.set('limit', String(params.limit));
      const query = searchParams.toString();
      const url = query ? `/projects?${query}` : '/projects';
      return await apiClient.get<ListProjectsResponse>(url);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getProject: async (id: string): Promise<GetProjectResponse> => {
    try {
      return await apiClient.get<GetProjectResponse>(`/projects/${id}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listProjectDomains: async (projectId: string): Promise<ListDomainsResponse> => {
    try {
      return await apiClient.get<ListDomainsResponse>(`/projects/${projectId}/domains`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  createProject: async (payload: CreateProjectRequest): Promise<CreateProjectResponse> => {
    try {
      return await apiClient.post<CreateProjectResponse>('/projects', payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  deleteProject: async (id: string): Promise<void> => {
    try {
      await apiClient.delete(`/projects/${id}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getVars: async (id: string): Promise<BaseResponse<Record<string, string>>> => {
    try {
      return await apiClient.get<BaseResponse<Record<string, string>>>(`/projects/${id}/env`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  setVars: async (
    id: string,
    payload: Record<string, string> | { variables: Record<string, string> }
  ): Promise<BaseResponse<void>> => {
    try {
      const body =
        'variables' in payload && typeof payload.variables === 'object' && payload.variables
          ? payload.variables
          : payload;
      return await apiClient.put<BaseResponse<void>>(`/projects/${id}/env`, body);
    } catch (error) {
      throw handleApiError(error);
    }
  },
};

export const projectSettingsService = {
  listWebhooks: async (serviceId: string): Promise<BaseResponse<ServiceWebhook[]>> => {
    try {
      return await apiClient.get<BaseResponse<ServiceWebhook[]>>(`/services/${serviceId}/webhooks`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  createWebhook: async (
    serviceId: string,
    payload: CreateWebhookRequest
  ): Promise<BaseResponse<ServiceWebhook>> => {
    try {
      return await apiClient.post<BaseResponse<ServiceWebhook>>(
        `/services/${serviceId}/webhooks`,
        payload
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  deleteWebhook: async (serviceId: string, id: string): Promise<void> => {
    try {
      await apiClient.delete(`/services/${serviceId}/webhooks/${id}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listTokens: async (projectId: string): Promise<BaseResponse<ProjectToken[]>> => {
    try {
      return await apiClient.get<BaseResponse<ProjectToken[]>>(`/projects/${projectId}/tokens`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  createToken: async (
    projectId: string,
    payload: CreateTokenRequest
  ): Promise<BaseResponse<{ token: string; projectToken: ProjectToken }>> => {
    try {
      return await apiClient.post<BaseResponse<{ token: string; projectToken: ProjectToken }>>(
        `/projects/${projectId}/tokens`,
        payload
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  deleteToken: async (projectId: string, id: string): Promise<void> => {
    try {
      await apiClient.delete(`/projects/${projectId}/tokens/${id}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listMembers: async (projectId: string): Promise<BaseResponse<ProjectMember[]>> => {
    try {
      return await apiClient.get<BaseResponse<ProjectMember[]>>(`/projects/${projectId}/members`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  addMember: async (
    projectId: string,
    payload: AddMemberRequest
  ): Promise<BaseResponse<ProjectMember>> => {
    try {
      return await apiClient.post<BaseResponse<ProjectMember>>(
        `/projects/${projectId}/members`,
        payload
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  removeMember: async (projectId: string, memberId: string): Promise<void> => {
    try {
      await apiClient.delete(`/projects/${projectId}/members/${memberId}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getRollbackCapacity: async (projectId: string): Promise<BaseResponse<RollbackCapacityUI>> => {
    try {
      return await apiClient.get<BaseResponse<RollbackCapacityUI>>(
        `/projects/${projectId}/rollback-capacity`
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  updateRollbackSettings: async (
    projectId: string,
    payload: UpdateRollbackSettingsRequest
  ): Promise<BaseResponse<RollbackCapacityUI>> => {
    try {
      return await apiClient.patch<BaseResponse<RollbackCapacityUI>>(
        `/projects/${projectId}/rollback-settings`,
        payload
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listRouteProtection: async (
    projectId: string
  ): Promise<BaseResponse<import('@codedock/contracts').RouteProtectionStatus[]>> => {
    try {
      return await apiClient.get<
        BaseResponse<import('@codedock/contracts').RouteProtectionStatus[]>
      >(`/projects/${projectId}/route-protection`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  changeRouteProtection: async (
    projectId: string,
    payload: import('@codedock/contracts').RouteProtectionInput
  ): Promise<BaseResponse<import('@codedock/contracts').RouteProtectionStatus>> => {
    try {
      return await apiClient.post<
        BaseResponse<import('@codedock/contracts').RouteProtectionStatus>
      >(`/projects/${projectId}/route-protection`, payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  migrateCommandEnv: async (
    projectId: string,
    payload: { environment: string; serviceId?: string; commands: Record<string, string> }
  ): Promise<Record<string, string>> => {
    try {
      const response = await apiClient.post<{ data: { commands: Record<string, string> } }>(
        `/projects/${encodeURIComponent(projectId)}/env/migrate-commands`,
        payload
      );
      return response?.data?.commands || {};
    } catch (error) {
      throw handleApiError(error);
    }
  },

  inspectRepository: async <T>(
    projectId: string,
    payload: { repositoryUrl: string; branch?: string; rootDirectory?: string }
  ): Promise<BaseResponse<T>> => {
    try {
      return await apiClient.post<BaseResponse<T>>(
        `/projects/${encodeURIComponent(projectId)}/repository-inspection`,
        payload
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },
};

export const projectsApi = {
  ...projectsService,
  ...projectSettingsService,
};
