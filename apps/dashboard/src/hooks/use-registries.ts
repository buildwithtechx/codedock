import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { CreateRegistryRequest } from '#/interfaces/registries';
import { registryService } from '#/services/registries';

export const useListRegistries = (projectId: string, enabled = true) =>
  useQuery({
    queryKey: ['projects', projectId, 'registries'],
    queryFn: () => registryService.listByProject(projectId),
    enabled: Boolean(projectId) && enabled,
  });

export const useCreateRegistry = (projectId: string) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateRegistryRequest) => registryService.create(projectId, payload),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['projects', projectId, 'registries'] }),
  });
};

export const useDeleteRegistry = (projectId: string) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => registryService.delete(projectId, id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['projects', projectId, 'registries'] }),
  });
};
