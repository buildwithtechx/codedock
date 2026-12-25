import type { CodedockDatabase } from '../interfaces';
import { apiRequest, unwrapArray, unwrapData } from './client';

export const DatabasesApi = {
  async listDatabases(url: string, token: string): Promise<CodedockDatabase[]> {
    const res = await apiRequest<unknown>(url, token, '/api/databases');
    return unwrapArray<CodedockDatabase>(res).map((db) => ({
      ...db,
      type: db.type || db.engine || '',
    }));
  },

  async restartDatabase(url: string, token: string, databaseId: string): Promise<void> {
    await apiRequest<void>(url, token, `/api/databases/${encodeURIComponent(databaseId)}/restart`, {
      method: 'POST',
    });
  },

  async stopDatabase(url: string, token: string, databaseId: string): Promise<void> {
    await apiRequest<void>(url, token, `/api/databases/${encodeURIComponent(databaseId)}/stop`, {
      method: 'POST',
    });
  },

  async startDatabase(url: string, token: string, databaseId: string): Promise<void> {
    await apiRequest<void>(url, token, `/api/databases/${encodeURIComponent(databaseId)}/start`, {
      method: 'POST',
    });
  },

  async revealCredentials(
    url: string,
    token: string,
    databaseId: string
  ): Promise<{ connectionString?: string; password?: string; username?: string }> {
    const res = await apiRequest<unknown>(
      url,
      token,
      `/api/databases/${encodeURIComponent(databaseId)}/credentials/reveal`,
      { method: 'POST' }
    );
    return unwrapData<{ connectionString?: string; password?: string; username?: string }>(res);
  },
};
