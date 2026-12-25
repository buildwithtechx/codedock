import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { queryKeys } from '#/lib/query-keys';
import { composeService } from '#/services/compose';

export const useListComposeStacks = (projectId: string) => {
  return useQuery({
    queryKey: queryKeys.compose.stacks(projectId),
    queryFn: () => composeService.listStacks(projectId),
    refetchInterval: 5000,
    enabled: Boolean(projectId),
  });
};

export const useReviewComposeStack = (projectId: string) => {
  return useMutation({
    mutationFn: (payload: Record<string, unknown>) =>
      composeService.reviewStack(projectId, payload),
  });
};

export const useSaveComposeStack = (projectId: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({
      payload,
      deploy,
    }: {
      payload: Record<string, unknown>;
      deploy: boolean;
    }) => {
      const result = await composeService.saveStack(projectId, payload);
      if (deploy) {
        await composeService.runStackAction(projectId, result.data.id, 'deploy');
      }
      return result;
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.compose.stacks(projectId) });
    },
  });
};

export const useRunComposeStackAction = (projectId: string, stackId: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (action: 'deploy' | 'cancel') =>
      composeService.runStackAction(projectId, stackId, action),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.compose.stacks(projectId) });
    },
  });
};

export const useLoadComposeStackConfig = (projectId: string, stackId: string) => {
  return useMutation({
    mutationFn: () => composeService.getStackConfig(projectId, stackId),
  });
};
