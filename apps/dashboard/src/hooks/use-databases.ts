import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { databasesService } from '#/services/databases';

export const useListDatabases = () => {
  return useQuery({
    queryKey: ['databases', 'listDatabases'].filter(Boolean),
    queryFn: () => databasesService.listDatabases(),
  });
};

export const useGetDatabase = (id: string, enabled = true) => {
  return useQuery({
    queryKey: ['databases', 'getDatabase', id].filter(Boolean),
    queryFn: () => databasesService.getDatabase(id),
    enabled: Boolean(id) && enabled,
  });
};

export const useGetDatabases = (projectId: string) => {
  return useQuery({
    queryKey: ['databases', 'getDatabases', projectId].filter(Boolean),
    queryFn: () => databasesService.getDatabases(projectId),
    enabled: !!projectId,
  });
};

export const useCreateDatabase = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { payload: Parameters<typeof databasesService.createDatabase>[0] }) =>
      databasesService.createDatabase(payload.payload),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['databases'] }),
        queryClient.invalidateQueries({ queryKey: ['canvas'] }),
      ]);
    },
  });
};

export const useDeleteDatabase = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { id: string }) => databasesService.deleteDatabase(payload.id),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['databases'] }),
        queryClient.invalidateQueries({ queryKey: ['canvas'] }),
      ]);
    },
  });
};

export const useStartDatabase = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { id: string }) => databasesService.startDatabase(payload.id),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['databases'] }),
        queryClient.invalidateQueries({ queryKey: ['canvas'] }),
      ]);
    },
  });
};

export const useStopDatabase = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { id: string }) => databasesService.stopDatabase(payload.id),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['databases'] }),
        queryClient.invalidateQueries({ queryKey: ['canvas'] }),
      ]);
    },
  });
};

export const useRestartDatabase = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { id: string }) => databasesService.restartDatabase(payload.id),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['databases'] }),
        queryClient.invalidateQueries({ queryKey: ['canvas'] }),
      ]);
    },
  });
};

export const useQueryDatabase = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      id: string;
      payload: Parameters<typeof databasesService.queryDatabase>[1];
    }) => databasesService.queryDatabase(payload.id, payload.payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['databases'] });
    },
  });
};

export const useGetSchemas = (id: string) => {
  return useQuery({
    queryKey: ['databases', 'getSchemas', id].filter(Boolean),
    queryFn: () => databasesService.getSchemas(id),
  });
};

export const useGetTableData = (
  id: string,
  table: string,
  params?: { limit?: number; offset?: number }
) => {
  return useQuery({
    queryKey: ['databases', 'getTableData', id, table, params].filter(Boolean),
    queryFn: () => databasesService.getTableData(id, table, params),
    enabled: Boolean(id) && Boolean(table),
  });
};

export const useInsertTableRow = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      id: string;
      table: string;
      payload: Parameters<typeof databasesService.insertTableRow>[2];
    }) => databasesService.insertTableRow(payload.id, payload.table, payload.payload),
    onSuccess: async (_, variables) => {
      await queryClient.invalidateQueries({
        queryKey: ['databases', 'getTableData', variables.id, variables.table],
      });
    },
  });
};

export const useUpdateTableRow = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      id: string;
      table: string;
      payload: Parameters<typeof databasesService.updateTableRow>[2];
    }) => databasesService.updateTableRow(payload.id, payload.table, payload.payload),
    onSuccess: async (_, variables) => {
      await queryClient.invalidateQueries({
        queryKey: ['databases', 'getTableData', variables.id, variables.table],
      });
    },
  });
};

export const useDeleteTableRow = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      id: string;
      table: string;
      payload?: Parameters<typeof databasesService.deleteTableRow>[2];
    }) => databasesService.deleteTableRow(payload.id, payload.table, payload.payload),
    onSuccess: async (_, variables) => {
      await queryClient.invalidateQueries({
        queryKey: ['databases', 'getTableData', variables.id, variables.table],
      });
    },
  });
};

export const useImportDatabase = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      id: string;
      payload: Parameters<typeof databasesService.importDatabase>[1];
    }) => databasesService.importDatabase(payload.id, payload.payload),
    onSuccess: async (_, variables) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['databases', 'getSchemas', variables.id] }),
        queryClient.invalidateQueries({ queryKey: ['databases', 'getTableData', variables.id] }),
      ]);
    },
  });
};

export const useRevealDatabaseCredentials = () => {
  return useMutation({
    mutationFn: (id: string) => databasesService.revealCredentials(id),
  });
};

export const useUpdateDatabase = (id: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: Record<string, unknown>) => databasesService.updateDatabase(id, payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['databases'] });
    },
  });
};

export const useListRedisKeys = <T = unknown>(databaseId: string, pattern = '*') => {
  return useQuery({
    queryKey: ['databases', databaseId, 'redis-keys', pattern],
    queryFn: () => databasesService.listRedisKeys<T>(databaseId, pattern),
    enabled: Boolean(databaseId),
  });
};

export const useDeleteRedisKey = (databaseId: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (key: string) => databasesService.deleteRedisKey(databaseId, key),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['databases', databaseId, 'redis-keys'] });
    },
  });
};

export const useImportDatabaseFromUrl = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { id: string; sourceUrl: string }) =>
      databasesService.importFromUrl(payload.id, { sourceUrl: payload.sourceUrl }),
    onSuccess: async (_, variables) => {
      await queryClient.invalidateQueries({ queryKey: ['databases', variables.id] });
    },
  });
};

export const useGetSchemaNames = (databaseId: string) => {
  return useQuery({
    queryKey: ['database-schemas', databaseId],
    queryFn: () => databasesService.getSchemaNames(databaseId),
    enabled: Boolean(databaseId),
  });
};

export const useGetTableDataPage = (
  databaseId: string,
  tableName: string,
  page: number,
  filter: string
) => {
  return useQuery({
    queryKey: ['table-data', databaseId, tableName, page, filter],
    queryFn: () => databasesService.getTableDataPage(databaseId, tableName, page, filter),
    enabled: Boolean(databaseId) && Boolean(tableName),
  });
};
