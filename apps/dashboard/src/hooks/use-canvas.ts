import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { canvasService } from '#/services/canvas';
import { useOrganizationStore } from '#/stores/organization-store';

export const useListCanvasSummaries = (enabled = true) => {
  const activeOrganizationId = useOrganizationStore((state) => state.activeOrganizationId);

  return useQuery({
    queryKey: ['canvas', 'listCanvasSummaries', activeOrganizationId],
    queryFn: () => canvasService.listCanvasSummaries(activeOrganizationId),
    enabled: Boolean(activeOrganizationId) && enabled,
  });
};

export const useGetCanvasSummary = (projectId: string) => {
  return useQuery({
    queryKey: ['canvas', 'getCanvasSummary', projectId].filter(Boolean),
    queryFn: () => canvasService.getCanvasSummary(projectId),
    enabled: Boolean(projectId),
  });
};

export const useGetEnvironmentCanvas = (envId: string) => {
  return useQuery({
    queryKey: ['canvas', 'getEnvironmentCanvas', envId].filter(Boolean),
    queryFn: () => canvasService.getEnvironmentCanvas(envId),
    enabled: Boolean(envId),
    refetchInterval: 5000,
  });
};

export const useObserveCanvasResource = (
  envId: string,
  nodeId: string,
  options?: { enabled?: boolean }
) => {
  return useQuery({
    queryKey: ['canvas-observation', envId, nodeId],
    queryFn: () => canvasService.observeResource(envId, nodeId),
    enabled: options?.enabled ?? (Boolean(envId) && Boolean(nodeId)),
    refetchInterval: 5000,
  });
};

export const useExecuteResourceAction = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ path, operation }: { path: string; operation: string }) =>
      canvasService.executeAction(path, operation),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
};

export const useGetCanvasResourceDetails = (nodeId: string, path: string) => {
  return useQuery({
    queryKey: ['canvas-resource', nodeId],
    queryFn: () => canvasService.getResourceDetails(path),
    enabled: Boolean(path),
  });
};

export const useUpdateCanvasDependencies = (envId: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { revision?: string; dependencies?: unknown[] }) =>
      canvasService.updateDependencies(envId, payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['canvas'] });
    },
  });
};
