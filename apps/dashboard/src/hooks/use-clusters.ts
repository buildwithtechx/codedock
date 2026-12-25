import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { Cluster } from '#/interfaces/clusters';
import type { ClusterDatabaseSpec, DatabaseAction } from '#/interfaces/databases';
import { clustersService } from '#/services/clusters';

export function useComputeClusters(projectId: string) {
  return useQuery({
    queryKey: ['projects', projectId, 'clusters'],
    queryFn: () => clustersService.list(projectId),
    enabled: Boolean(projectId),
  });
}

export function useProjectClusters(projectId: string) {
  return useQuery({
    queryKey: ['clusters', projectId],
    queryFn: () => clustersService.listClusters(projectId),
    enabled: Boolean(projectId),
    refetchInterval: 5000,
  });
}

export function useRuntimeClusters(projectId: string, enabled = true) {
  return useQuery({
    queryKey: ['runtime-clusters', projectId],
    queryFn: () => clustersService.listRuntimeClusters(projectId),
    enabled: Boolean(projectId) && enabled,
  });
}

export function useReviewCluster(projectId: string) {
  return useMutation({
    mutationFn: (payload: {
      cluster: Cluster;
      action: 'install' | 'join' | 'upgrade' | 'remove' | 'recover';
    }) => clustersService.reviewCluster(projectId, payload),
  });
}

export function useClusterOperation(operationId?: string) {
  return useQuery({
    queryKey: ['cluster-operation', operationId],
    queryFn: () => clustersService.getClusterOperation(operationId ?? ''),
    enabled: Boolean(operationId),
    refetchInterval: 1500,
  });
}

export function useApplyClusterOperation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ operationId, confirmation }: { operationId: string; confirmation?: string }) =>
      clustersService.applyClusterOperation(operationId, confirmation),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ['cluster-operation'] }),
  });
}

export function useCancelClusterOperation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (operationId: string) => clustersService.cancelClusterOperation(operationId),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ['cluster-operation'] }),
  });
}

export function useClusterDatabases(projectId: string, clusterId: string) {
  return useQuery({
    queryKey: ['cluster-databases', clusterId],
    queryFn: () => clustersService.listClusterDatabases(projectId, clusterId),
    enabled: Boolean(projectId) && Boolean(clusterId),
    refetchInterval: 5000,
  });
}

export function useReviewClusterDatabase(projectId: string, clusterId: string) {
  return useMutation({
    mutationFn: (payload: {
      action: DatabaseAction;
      spec: ClusterDatabaseSpec;
      operatorVersion: string;
      barmanVersion: string;
      certManagerVersion: string;
      sourceId?: string;
      restoreTime: string;
    }) => clustersService.reviewClusterDatabase(projectId, clusterId, payload),
  });
}

export function useClusterDatabaseOperation(operationId?: string) {
  return useQuery({
    queryKey: ['cluster-data-operation', operationId],
    queryFn: () => clustersService.getClusterDatabaseOperation(operationId ?? ''),
    enabled: Boolean(operationId),
    refetchInterval: 1500,
  });
}

export function useApplyClusterDatabaseOperation(operationId?: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (confirmation?: string) =>
      clustersService.applyClusterDatabaseOperation(operationId ?? '', confirmation),
    onSettled: () =>
      queryClient.invalidateQueries({ queryKey: ['cluster-data-operation', operationId] }),
  });
}

export function useCancelClusterDatabaseOperation(operationId?: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => clustersService.cancelClusterDatabaseOperation(operationId ?? ''),
    onSettled: () =>
      queryClient.invalidateQueries({ queryKey: ['cluster-data-operation', operationId] }),
  });
}

export function useClusterDatabaseCredentials(
  projectId: string,
  clusterId: string,
  recordId: string
) {
  return useMutation({
    mutationFn: () => clustersService.getClusterDatabaseCredentials(projectId, clusterId, recordId),
  });
}

export function useClusterDatabaseBackups(
  projectId: string,
  clusterId: string,
  recordId: string,
  enabled: boolean
) {
  return useQuery({
    queryKey: ['cluster-database-backups', recordId],
    queryFn: () => clustersService.listClusterDatabaseBackups(projectId, clusterId, recordId),
    enabled: enabled && Boolean(projectId) && Boolean(clusterId) && Boolean(recordId),
    refetchInterval: enabled ? 5000 : false,
  });
}

export function useClusterScaling(clusterId?: string) {
  return useQuery({
    queryKey: ['system', 'compute-clusters', clusterId, 'scaling'],
    queryFn: () => (clusterId ? clustersService.getScaling(clusterId) : null),
    enabled: Boolean(clusterId),
  });
}

export function useSetupClusterScaling() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (clusterId: string) => clustersService.setupScaling(clusterId),
    onSuccess: (_, clusterId) => {
      queryClient.invalidateQueries({
        queryKey: ['system', 'compute-clusters', clusterId, 'scaling'],
      });
    },
  });
}

export function useRetryClusterScaling() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (clusterId: string) => clustersService.retryScaling(clusterId),
    onSuccess: (_, clusterId) => {
      queryClient.invalidateQueries({
        queryKey: ['system', 'compute-clusters', clusterId, 'scaling'],
      });
    },
  });
}

export function useRemoveClusterScaling() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (clusterId: string) => clustersService.removeScaling(clusterId),
    onSuccess: (_, clusterId) => {
      queryClient.invalidateQueries({
        queryKey: ['system', 'compute-clusters', clusterId, 'scaling'],
      });
    },
  });
}

export function useReviewDatabaseScale() {
  return useMutation({
    mutationFn: ({
      projectId,
      clusterId,
      spec,
    }: {
      projectId: string;
      clusterId: string;
      spec: { id: string; instances: number };
    }) => clustersService.reviewDatabaseScale(projectId, clusterId, spec),
  });
}

export function useApplyDatabaseScale() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({
      projectId,
      clusterId,
      operationId,
      confirmation,
    }: {
      projectId: string;
      clusterId: string;
      operationId: string;
      confirmation?: string;
    }) => clustersService.applyDatabaseScale(projectId, clusterId, operationId, confirmation),
    onSuccess: (_, { projectId }) => {
      queryClient.invalidateQueries({ queryKey: ['projects', projectId] });
      queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
}
