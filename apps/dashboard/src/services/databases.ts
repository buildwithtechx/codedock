import type { BaseResponse } from '#/interfaces/base';
import type {
  CreateDatabaseRequest,
  CreateDatabaseResponse,
  DatabaseQueryResponseType,
  DeleteDatabaseResponse,
  GetDatabaseResponse,
  GetDatabasesResponse,
  ImportDatabaseRequest,
  ListTablesResponse,
  TableRowPayload,
} from '#/interfaces/databases';
import { apiClient } from '#/lib/api-client';
import { handleApiError } from '#/lib/error';

export const databasesService = {
  listDatabases: async (): Promise<GetDatabasesResponse> => {
    try {
      return await apiClient.get<GetDatabasesResponse>('/databases');
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getDatabases: async (projectId: string): Promise<GetDatabasesResponse> => {
    try {
      return await apiClient.get<GetDatabasesResponse>(`/projects/${projectId}/databases`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getDatabase: async (id: string): Promise<GetDatabaseResponse> => {
    try {
      return await apiClient.get<GetDatabaseResponse>(`/databases/${id}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  revealCredentials: async (id: string): Promise<{ password?: string }> => {
    try {
      const res = await apiClient.post<BaseResponse<{ password?: string }>>(
        `/databases/${id}/credentials/reveal`
      );
      return res.data || {};
    } catch (error) {
      throw handleApiError(error);
    }
  },

  createDatabase: async (
    payload: CreateDatabaseRequest & {
      port?: number;
      volumePath?: string;
      customArgs?: string;
      logicalReplication?: boolean;
    }
  ): Promise<CreateDatabaseResponse> => {
    try {
      return await apiClient.post<CreateDatabaseResponse>('/databases', payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  deleteDatabase: async (id: string): Promise<DeleteDatabaseResponse> => {
    try {
      return await apiClient.delete<DeleteDatabaseResponse>(`/databases/${id}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  startDatabase: async (id: string): Promise<void> => {
    try {
      await apiClient.post(`/databases/${id}/start`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  stopDatabase: async (id: string): Promise<void> => {
    try {
      await apiClient.post(`/databases/${id}/stop`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  restartDatabase: async (id: string): Promise<void> => {
    try {
      await apiClient.post(`/databases/${id}/restart`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  executeQuery: async (id: string, query: string): Promise<DatabaseQueryResponseType> => {
    try {
      return await apiClient.post<DatabaseQueryResponseType>(`/databases/${id}/query`, { query });
    } catch (error) {
      throw handleApiError(error);
    }
  },

  queryDatabase: async (
    id: string,
    payload: { query: string } | string
  ): Promise<DatabaseQueryResponseType> => {
    try {
      const queryStr = typeof payload === 'string' ? payload : payload.query;
      return await apiClient.post<DatabaseQueryResponseType>(`/databases/${id}/query`, {
        query: queryStr,
      });
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getSchemas: async (id: string): Promise<ListTablesResponse> => {
    try {
      return await apiClient.get<ListTablesResponse>(`/databases/${id}/schemas`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listTables: async (id: string): Promise<ListTablesResponse> => {
    try {
      return await apiClient.get<ListTablesResponse>(`/databases/${id}/tables`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getTableData: async (
    id: string,
    table: string,
    limitOrParams?: number | { limit?: number; offset?: number },
    offsetVal: number = 0
  ): Promise<DatabaseQueryResponseType> => {
    try {
      const limit =
        typeof limitOrParams === 'object' ? (limitOrParams?.limit ?? 100) : (limitOrParams ?? 100);
      const offset = typeof limitOrParams === 'object' ? (limitOrParams?.offset ?? 0) : offsetVal;
      return await apiClient.get<DatabaseQueryResponseType>(
        `/databases/${id}/data/${table}?limit=${limit}&offset=${offset}`
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  insertTableRow: async (
    id: string,
    table: string,
    payload: TableRowPayload
  ): Promise<DatabaseQueryResponseType> => {
    try {
      return await apiClient.post<DatabaseQueryResponseType>(
        `/databases/${id}/data/${table}`,
        payload
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  updateTableRow: async (
    id: string,
    table: string,
    payload: TableRowPayload
  ): Promise<DatabaseQueryResponseType> => {
    try {
      return await apiClient.put<DatabaseQueryResponseType>(
        `/databases/${id}/data/${table}`,
        payload
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  deleteTableRow: async (id: string, table: string, payload?: TableRowPayload): Promise<void> => {
    try {
      await apiClient.delete(`/databases/${id}/data/${table}`, {
        body: payload ? JSON.stringify(payload) : undefined,
      });
    } catch (error) {
      throw handleApiError(error);
    }
  },

  importDatabase: async (
    id: string,
    payload: ImportDatabaseRequest
  ): Promise<BaseResponse<void>> => {
    try {
      return await apiClient.post<BaseResponse<void>>(`/databases/${id}/import`, payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  updateDatabase: async (id: string, payload: Record<string, unknown>): Promise<void> => {
    try {
      await apiClient.put(`/databases/${id}`, payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  listRedisKeys: async <T = unknown>(id: string, pattern = '*'): Promise<T[]> => {
    try {
      const response = await apiClient.get<BaseResponse<T[]>>(
        `/databases/${id}/redis/keys?pattern=${encodeURIComponent(pattern)}`
      );
      return response.data ?? [];
    } catch (error) {
      throw handleApiError(error);
    }
  },

  deleteRedisKey: async (id: string, key: string): Promise<void> => {
    try {
      await apiClient.delete(`/databases/${id}/redis/keys/${encodeURIComponent(key)}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  importFromUrl: async (
    id: string,
    payload: { sourceUrl: string }
  ): Promise<BaseResponse<void>> => {
    try {
      return await apiClient.post<BaseResponse<void>>(`/databases/${id}/import`, payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getSchemaNames: async (id: string): Promise<{ tables: string[] }> => {
    try {
      const response = await apiClient.get<BaseResponse<Array<{ name: string }>>>(
        `/databases/${id}/schemas`
      );
      return { tables: (response.data ?? []).map((schema) => schema.name) };
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getTableDataPage: async (
    id: string,
    table: string,
    page: number,
    limit = 50
  ): Promise<{ rows: Record<string, unknown>[]; columns: string[]; rowCount: number }> => {
    try {
      const safePage = Math.max(1, page);
      const offset = (safePage - 1) * limit;
      const params = new URLSearchParams({
        limit: String(limit),
        offset: String(offset),
      });
      const response = await apiClient.get<
        BaseResponse<{
          rows?: Record<string, unknown>[];
          columns?: string[];
          rowCount?: number;
        }>
      >(`/databases/${id}/data/${encodeURIComponent(table)}?${params.toString()}`);
      const payload = response.data;
      const rows = payload?.rows ?? [];
      const columns = payload?.columns ?? [];
      const rowCount = payload?.rowCount ?? rows.length;
      return { rows, columns, rowCount };
    } catch (error) {
      throw handleApiError(error);
    }
  },
};
