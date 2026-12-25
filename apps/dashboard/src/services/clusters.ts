import type { BaseResponse } from '#/interfaces/base';
import type {
  Cluster,
  ClusterNode,
  ClusterOperation,
  ClusterReview,
  ClusterScaling,
  ComputeCluster,
} from '#/interfaces/clusters';
import type {
  ClusterDatabase,
  ClusterDatabaseSpec,
  DatabaseAction,
  DatabaseOperation,
  DatabaseReview,
} from '#/interfaces/databases';
import { apiClient } from '#/lib/api-client';

export const clustersService = {
  list: async (projectId: string): Promise<ComputeCluster[]> => {
    const res = await apiClient.get<{ data: ComputeCluster[] }>(
      `/projects/${encodeURIComponent(projectId)}/clusters`
    );
    return res.data ?? [];
  },

  listClusters: async (projectId: string): Promise<BaseResponse<Cluster[]>> => {
    return apiClient.get<BaseResponse<Cluster[]>>(
      `/projects/${encodeURIComponent(projectId)}/clusters`
    );
  },

  listRuntimeClusters: async (projectId: string): Promise<BaseResponse<Cluster[]>> => {
    return apiClient.get<BaseResponse<Cluster[]>>(
      `/projects/${encodeURIComponent(projectId)}/runtime-clusters`
    );
  },

  reviewCluster: async (
    projectId: string,
    payload: { cluster: Cluster; action: 'install' | 'join' | 'upgrade' | 'remove' | 'recover' }
  ): Promise<BaseResponse<ClusterReview>> => {
    return apiClient.post<BaseResponse<ClusterReview>>(
      `/projects/${encodeURIComponent(projectId)}/clusters/review`,
      payload
    );
  },

  getClusterOperation: async (operationId: string): Promise<BaseResponse<ClusterOperation>> => {
    return apiClient.get<BaseResponse<ClusterOperation>>(
      `/cluster-operations/${encodeURIComponent(operationId)}`
    );
  },

  applyClusterOperation: async (operationId: string, confirmation?: string): Promise<void> => {
    await apiClient.post(`/cluster-operations/${encodeURIComponent(operationId)}/apply`, {
      confirmation,
    });
  },

  cancelClusterOperation: async (operationId: string): Promise<void> => {
    await apiClient.post(`/cluster-operations/${encodeURIComponent(operationId)}/cancel`);
  },

  listClusterDatabases: async (
    projectId: string,
    clusterId: string
  ): Promise<BaseResponse<ClusterDatabase[]>> => {
    return apiClient.get<BaseResponse<ClusterDatabase[]>>(
      `/projects/${encodeURIComponent(projectId)}/clusters/${encodeURIComponent(clusterId)}/databases`
    );
  },

  reviewClusterDatabase: async (
    projectId: string,
    clusterId: string,
    payload: {
      action: DatabaseAction;
      spec: ClusterDatabaseSpec;
      operatorVersion: string;
      barmanVersion: string;
      certManagerVersion: string;
      sourceId?: string;
      restoreTime: string;
    }
  ): Promise<BaseResponse<DatabaseReview>> => {
    return apiClient.post<BaseResponse<DatabaseReview>>(
      `/projects/${encodeURIComponent(projectId)}/clusters/${encodeURIComponent(clusterId)}/databases/review`,
      payload
    );
  },

  getClusterDatabaseOperation: async (
    operationId: string
  ): Promise<BaseResponse<DatabaseOperation>> => {
    return apiClient.get<BaseResponse<DatabaseOperation>>(
      `/cluster-data-operations/${encodeURIComponent(operationId)}`
    );
  },

  applyClusterDatabaseOperation: async (
    operationId: string,
    confirmation?: string
  ): Promise<void> => {
    await apiClient.post(`/cluster-data-operations/${encodeURIComponent(operationId)}/apply`, {
      confirmation,
    });
  },

  cancelClusterDatabaseOperation: async (operationId: string): Promise<void> => {
    await apiClient.post(`/cluster-data-operations/${encodeURIComponent(operationId)}/cancel`);
  },

  getClusterDatabaseCredentials: async (
    projectId: string,
    clusterId: string,
    recordId: string
  ): Promise<BaseResponse<{ username: string; password: string; host: string; port: number }>> => {
    return apiClient.get<
      BaseResponse<{ username: string; password: string; host: string; port: number }>
    >(
      `/projects/${encodeURIComponent(projectId)}/clusters/${encodeURIComponent(clusterId)}/databases/${encodeURIComponent(recordId)}/credentials`
    );
  },

  listClusterDatabaseBackups: async (
    projectId: string,
    clusterId: string,
    recordId: string
  ): Promise<
    BaseResponse<
      { name: string; phase: string; startedAt: string; stoppedAt: string; error: string }[]
    >
  > => {
    return apiClient.get<
      BaseResponse<
        { name: string; phase: string; startedAt: string; stoppedAt: string; error: string }[]
      >
    >(
      `/projects/${encodeURIComponent(projectId)}/clusters/${encodeURIComponent(clusterId)}/databases/${encodeURIComponent(recordId)}/backups`
    );
  },

  getScaling: async (clusterId: string): Promise<ClusterScaling> => {
    const res = await apiClient.get<{ data: ClusterScaling }>(
      `/system/compute-clusters/${encodeURIComponent(clusterId)}/scaling`
    );
    return res.data;
  },

  setupScaling: async (clusterId: string): Promise<ClusterScaling> => {
    const res = await apiClient.post<{ data: ClusterScaling }>(
      `/system/compute-clusters/${encodeURIComponent(clusterId)}/scaling/setup`,
      {}
    );
    return res.data;
  },

  retryScaling: async (clusterId: string): Promise<ClusterScaling> => {
    const res = await apiClient.post<{ data: ClusterScaling }>(
      `/system/compute-clusters/${encodeURIComponent(clusterId)}/scaling/retry`,
      {}
    );
    return res.data;
  },

  removeScaling: async (clusterId: string): Promise<ClusterScaling> => {
    const res = await apiClient.post<{ data: ClusterScaling }>(
      `/system/compute-clusters/${encodeURIComponent(clusterId)}/scaling/remove`,
      {}
    );
    return res.data;
  },

  reviewDatabaseScale: async (
    projectId: string,
    clusterId: string,
    spec: { id: string; instances: number }
  ): Promise<ClusterOperation> => {
    const res = await apiClient.post<{ data: ClusterOperation }>(
      `/projects/${encodeURIComponent(projectId)}/clusters/${encodeURIComponent(clusterId)}/databases/review`,
      {
        action: 'scale',
        spec,
      }
    );
    return res.data;
  },

  applyDatabaseScale: async (
    projectId: string,
    clusterId: string,
    operationId: string,
    confirmation = 'CONFIRM'
  ): Promise<void> => {
    await apiClient.post(
      `/projects/${encodeURIComponent(projectId)}/clusters/${encodeURIComponent(clusterId)}/databases/apply/${encodeURIComponent(operationId)}`,
      {
        confirmation,
      }
    );
  },
};

export type { ClusterNode, ClusterScaling, ComputeCluster };
export * from '#/interfaces/clusters';
