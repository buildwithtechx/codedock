import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { appsService } from '#/services/apps';
import type { InstallAppInput, OneClickDeployRequest } from '#/interfaces/templates';
import { useOrganizationStore } from '#/stores/organization-store';

export const useListAppsByOrganization = () => {
  const activeOrganizationId = useOrganizationStore((state) => state.activeOrganizationId);

  return useQuery({
    queryKey: ['apps', 'listByOrganization', activeOrganizationId],
    queryFn: () => appsService.listByOrganization(activeOrganizationId as string),
    enabled: Boolean(activeOrganizationId),
  });
};

export const useListByProject = (projectId: string, environmentId?: string, enabled = true) => {
  return useQuery({
    queryKey: ['apps', 'listByProject', projectId, environmentId].filter(Boolean),
    queryFn: () => appsService.listByProject(projectId, environmentId),
    enabled: Boolean(projectId) && enabled,
  });
};

export const useListByEnvironment = (environmentId: string) => {
  return useQuery({
    queryKey: ['apps', 'listByEnvironment', environmentId].filter(Boolean),
    queryFn: () => appsService.listByEnvironment(environmentId),
    enabled: Boolean(environmentId),
  });
};

export const useGetApp = (appId: string) => {
  return useQuery({
    queryKey: ['apps', 'getApp', appId].filter(Boolean),
    queryFn: () => appsService.getApp(appId),
  });
};

export const useCreateApp = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      environmentId: string;
      payload: Parameters<typeof appsService.createApp>[1];
    }) => appsService.createApp(payload.environmentId, payload.payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['apps'] });
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
};

export const useUpdateApp = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      appId: string;
      payload: Parameters<typeof appsService.updateApp>[1];
    }) => appsService.updateApp(payload.appId, payload.payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['apps'] });
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
};

export const useDeleteApp = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { appId: string }) => appsService.deleteApp(payload.appId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['apps'] });
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
};

export const useStopApp = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { appId: string }) => appsService.stopApp(payload.appId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['apps'] });
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
};

export const useRedeployApp = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { appId: string }) => appsService.redeployApp(payload.appId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['apps'] });
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
};

export const useRestartApp = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { appId: string }) => appsService.restartApp(payload.appId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['apps'] });
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
};

export const useListVariables = (appId: string) => {
  return useQuery({
    queryKey: ['apps', 'variables', appId],
    queryFn: () => appsService.listVariables(appId),
    enabled: !!appId,
  });
};

export const useCreateVariable = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      appId: string;
      payload: Parameters<typeof appsService.createVariable>[1];
    }) => appsService.createVariable(payload.appId, payload.payload),
    onSuccess: async (_, { appId }) => {
      await queryClient.invalidateQueries({ queryKey: ['apps', 'variables', appId] });
    },
  });
};

export const useUpdateVariable = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      appId: string;
      varId: string;
      payload: Parameters<typeof appsService.updateVariable>[2];
    }) => appsService.updateVariable(payload.appId, payload.varId, payload.payload),
    onSuccess: async (_, { appId }) => {
      await queryClient.invalidateQueries({ queryKey: ['apps', 'variables', appId] });
    },
  });
};

export const useDeleteVariable = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { appId: string; varId: string }) =>
      appsService.deleteVariable(payload.appId, payload.varId),
    onSuccess: async (_, { appId }) => {
      await queryClient.invalidateQueries({ queryKey: ['apps', 'variables', appId] });
    },
  });
};

export const useListLogDrains = (appId: string) => {
  return useQuery({
    queryKey: ['apps', 'logDrains', appId],
    queryFn: () => appsService.listLogDrains(appId),
    enabled: !!appId,
  });
};

export const useCreateLogDrain = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { appId: string; payload: any }) =>
      appsService.createLogDrain(payload.appId, payload.payload),
    onSuccess: async (_, { appId }) => {
      await queryClient.invalidateQueries({ queryKey: ['apps', 'logDrains', appId] });
    },
  });
};

export const useDeleteLogDrain = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { appId: string; drainId: string }) =>
      appsService.deleteLogDrain(payload.appId, payload.drainId),
    onSuccess: async (_, { appId }) => {
      await queryClient.invalidateQueries({ queryKey: ['apps', 'logDrains', appId] });
    },
  });
};

export function useInstalledApps() {
  const organizationId = useOrganizationStore((state) => state.activeOrganizationId);
  return useQuery({
    queryKey: ['apps', 'installed', organizationId],
    queryFn: () => appsService.listInstalled(organizationId as string),
    enabled: Boolean(organizationId),
  });
}

export function useAppCatalog() {
  return useQuery({
    queryKey: ['apps', 'catalog'],
    queryFn: () => appsService.listCatalog(),
  });
}

export function useCatalogApp(appId: string) {
  return useQuery({
    queryKey: ['apps', 'catalog', appId],
    queryFn: () => appsService.getCatalogApp(appId),
    enabled: appId.length > 0,
    retry: false,
  });
}

export function useReviewCatalogInstall() {
  return useMutation({
    mutationFn: (payload: InstallAppInput) => appsService.reviewInstall(payload),
  });
}

export function useDeployCatalogApp() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: OneClickDeployRequest) => appsService.deployCatalogApp(payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['apps'] });
      await queryClient.invalidateQueries({ queryKey: ['projects'] });
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
}

export function useAddCustomApp() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (template: unknown) => appsService.addCustom(template),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['apps'] });
      await queryClient.invalidateQueries({ queryKey: ['catalog'] });
    },
  });
}

export const useListServiceVolumes = (serviceId: string) => {
  return useQuery({
    queryKey: ['volumes', 'service', serviceId],
    queryFn: () => appsService.listVolumes(serviceId),
    enabled: Boolean(serviceId),
  });
};

export const useCreateServiceVolume = (serviceId: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { hostPath: string; containerPath: string }) =>
      appsService.createVolume(serviceId, payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['volumes', 'service', serviceId] });
    },
  });
};

export const useDeleteServiceVolume = (serviceId: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (volumeId: string) => appsService.deleteVolume(serviceId, volumeId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['volumes', 'service', serviceId] });
    },
  });
};

export const useEmptyServiceVolume = (serviceId: string) => {
  return useMutation({
    mutationFn: (volumeId: string) => appsService.emptyVolume(serviceId, volumeId),
  });
};

export const useUpdateBuildSettings = (serviceId: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: Record<string, string>) => appsService.updateBuildSettings(serviceId, data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['service', serviceId] }),
  });
};

export const useUpdateRuntimeMode = (serviceId: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: Record<string, unknown>) => appsService.updateRuntimeMode(serviceId, data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['service', serviceId] }),
  });
};

export const useServiceRuntime = <T>(serviceId: string, refetchInterval?: number) => {
  return useQuery({
    queryKey: ['service-runtime', serviceId],
    queryFn: () => appsService.getRuntime<T>(serviceId),
    enabled: Boolean(serviceId),
    ...(refetchInterval ? { refetchInterval } : {}),
  });
};

export const useObserveRuntime = <T>(serviceId: string) => {
  return useQuery({
    queryKey: ['runtime-observation', serviceId],
    queryFn: () => appsService.observeRuntime<T>(serviceId),
    enabled: Boolean(serviceId),
    refetchInterval: 5000,
  });
};

export const useRuntimeLogs = (serviceId: string, enabled: boolean) => {
  return useQuery({
    queryKey: ['runtime-logs', serviceId],
    queryFn: () => appsService.getRuntimeLogs(serviceId),
    enabled: enabled && Boolean(serviceId),
    refetchInterval: 5000,
  });
};

export const useExecRuntime = (serviceId: string) => {
  return useMutation({
    mutationFn: (command: string[]) => appsService.execRuntime(serviceId, command),
  });
};

export const useReviewRuntime = <T>(serviceId?: string) => {
  return useMutation({
    mutationFn: (payload: { serviceId?: string; target: unknown; revision?: number }) =>
      appsService.reviewRuntime<T>(payload.serviceId ?? serviceId ?? '', {
        target: payload.target,
        revision: payload.revision,
      }),
  });
};

export const useRuntimeOperation = (serviceId: string, operationId?: string) => {
  return useQuery({
    queryKey: ['runtime-operation', serviceId, operationId],
    queryFn: () => appsService.getRuntimeOperation(serviceId, operationId ?? ''),
    enabled: Boolean(serviceId) && Boolean(operationId),
    refetchInterval: 1500,
  });
};

export const useApplyRuntime = (serviceId?: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { serviceId?: string; operationId?: string; confirmation?: string }) =>
      appsService.applyRuntime(payload.serviceId ?? serviceId ?? '', {
        operationId: payload.operationId,
        confirmation: payload.confirmation,
      }),
    onSuccess: async (_, variables) => {
      const id = variables.serviceId ?? serviceId ?? '';
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['service-runtime', id] }),
        queryClient.invalidateQueries({ queryKey: ['runtime-operation', id] }),
      ]);
    },
  });
};

export const useListRouteRules = <T>(serviceId: string) => {
  return useQuery({
    queryKey: ['route-rules', serviceId],
    queryFn: () => appsService.listRouteRules<T>(serviceId),
    enabled: Boolean(serviceId),
  });
};

export const useCreateRouteRule = (serviceId: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      name: string;
      ruleType: string;
      spec: Record<string, unknown>;
      enabled: boolean;
    }) => appsService.createRouteRule(serviceId, payload),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['route-rules', serviceId] }),
  });
};

export const useDeleteRouteRule = (serviceId: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (ruleId: string) => appsService.deleteRouteRule(serviceId, ruleId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['route-rules', serviceId] }),
  });
};

export const useAutoscalingPolicy = <T>(serviceId: string) => {
  return useQuery({
    queryKey: ['autoscaling', serviceId],
    queryFn: () => appsService.getAutoscaling<T>(serviceId),
    enabled: Boolean(serviceId),
    refetchInterval: 10000,
  });
};

export const useSaveAutoscalingPolicy = <T>(serviceId: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (policy: T) => appsService.saveAutoscaling(serviceId, policy),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['autoscaling', serviceId] }),
  });
};
