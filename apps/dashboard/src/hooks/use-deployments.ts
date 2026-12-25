import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { ListOrganizationDeploymentsParams } from '#/interfaces/services';
import { deploymentsService } from '#/services/deployments';
import { useOrganizationStore } from '#/stores/organization-store';

export const useListByOrganization = (params: ListOrganizationDeploymentsParams = {}) => {
  const activeOrganizationId = useOrganizationStore((state) => state.activeOrganizationId);

  return useQuery({
    queryKey: ['deployments', 'listByOrganization', activeOrganizationId, params],
    queryFn: () => deploymentsService.listByOrganization(activeOrganizationId as string, params),
    enabled: Boolean(activeOrganizationId),
  });
};

export const useListByService = (serviceId: string) => {
  return useQuery({
    queryKey: ['deployments', 'listByService', serviceId].filter(Boolean),
    queryFn: () => deploymentsService.listByService(serviceId),
    enabled: Boolean(serviceId),
  });
};

export const useTrigger = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      serviceId: string;
      payload?: Parameters<typeof deploymentsService.trigger>[1];
    }) => deploymentsService.trigger(payload.serviceId, payload.payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['deployments'] });
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
};

export const useTriggerProject = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { projectId: string; environmentId?: string }) =>
      deploymentsService.triggerProject(payload.projectId, payload.environmentId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['deployments'] });
      await queryClient.invalidateQueries({ queryKey: ['apps'] });
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
};

export const useRollback = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { deploymentId: string }) =>
      deploymentsService.rollback(payload.deploymentId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['deployments'] });
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
};

export const useRetryDeployment = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { deploymentId: string }) =>
      deploymentsService.retry(payload.deploymentId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['deployments'] });
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
};

export const useDeployment = (deploymentId: string) => {
  return useQuery({
    queryKey: ['deployments', 'get', deploymentId].filter(Boolean),
    queryFn: () => deploymentsService.get(deploymentId),
    enabled: Boolean(deploymentId),
  });
};

export const useCancelDeployment = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { deploymentId: string }) =>
      deploymentsService.cancel(payload.deploymentId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['deployments'] });
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
};

export const TERMINAL_DEPLOYMENT_STATUSES = new Set(['READY', 'FAILED', 'CANCELLED']);

export const useDeploymentProgress = (deploymentId: string) => {
  return useQuery({
    queryKey: ['deployment-progress', deploymentId],
    queryFn: async () => {
      const [deploymentResponse, logsResponse] = await Promise.all([
        deploymentsService.get(deploymentId),
        deploymentsService.getLogs(deploymentId),
      ]);
      const deployment = deploymentResponse.data;
      const logsPayload = logsResponse.data;
      const buildLogs =
        typeof logsPayload === 'string'
          ? logsPayload
          : (logsPayload?.buildLogs ?? deployment?.buildLogs ?? '');
      return {
        status: deployment?.status ?? 'PREPARING',
        buildLogs,
      };
    },
    enabled: Boolean(deploymentId),
    refetchInterval: (query) =>
      TERMINAL_DEPLOYMENT_STATUSES.has(query.state.data?.status ?? '') ? false : 1500,
  });
};

export const useGetLogs = (deploymentId: string) => {
  return useQuery({
    queryKey: ['deployments', 'getLogs', deploymentId].filter(Boolean),
    queryFn: () => deploymentsService.getLogs(deploymentId),
  });
};

export const useGetMetrics = (serviceId: string) => {
  return useQuery({
    queryKey: ['deployments', 'getMetrics', serviceId].filter(Boolean),
    queryFn: () => deploymentsService.getMetrics(serviceId),
    refetchInterval: 3000,
  });
};

export const useExplainFailure = (deploymentId: string, enabled: boolean) => {
  return useQuery({
    queryKey: ['deployments', 'explainFailure', deploymentId].filter(Boolean),
    queryFn: () => deploymentsService.explainFailure(deploymentId),
    enabled: enabled && !!deploymentId,
  });
};

export const useTogglePinDeployment = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { deploymentId: string }) =>
      deploymentsService.togglePin(payload.deploymentId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['deployments'] });
    },
  });
};
