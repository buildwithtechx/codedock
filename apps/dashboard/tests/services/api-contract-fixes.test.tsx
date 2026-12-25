import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { DeploymentProgress } from '#/features/sources/deployment-progress';
import { apiClient } from '#/lib/api-client';
import { backupsService } from '#/services/backups';
import { composeService } from '#/services/compose';
import { databasesService } from '#/services/databases';
import { libraryApi } from '#/services/library';
import { serverService } from '#/services/servers';
import { systemService } from '#/services/settings';

vi.mock('#/lib/api-client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('#/lib/api-client')>();
  return {
    ...actual,
    apiClient: {
      get: vi.fn(),
      post: vi.fn(),
      put: vi.fn(),
      patch: vi.fn(),
      delete: vi.fn(),
      postBlob: vi.fn(),
    },
  };
});

describe('Dashboard API contract fixes', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('sends { until } for backup record protection', async () => {
    vi.mocked(apiClient.put).mockResolvedValueOnce({ success: true });
    await backupsService.updateRecordProtection('rec-1', 1_900_000_000);
    expect(apiClient.put).toHaveBeenCalledWith('/backup-records/rec-1/protection', {
      until: 1_900_000_000,
    });
  });

  it('posts onboarding setup import to /system/setup/import', async () => {
    vi.mocked(apiClient.post).mockResolvedValueOnce({ success: true });
    const formData = new FormData();
    formData.set('passphrase', 'secret');
    await systemService.importSystemDuringSetup(formData);
    expect(apiClient.post).toHaveBeenCalledWith('/system/setup/import', formData);
  });

  it('matches takeover scan and adopt request/response contracts', async () => {
    vi.mocked(apiClient.post).mockResolvedValueOnce({
      success: true,
      message: 'Scan complete',
      data: {
        runId: 'run-1',
        stack: {
          containers: [
            {
              name: 'web',
              image: 'nginx:alpine',
              ports: ['80/tcp'],
              env: {},
              volumes: [],
              labels: {},
              status: 'running',
            },
          ],
          composeProjects: ['app'],
          platform: 'docker',
          host: '192.168.1.10:2222',
        },
      },
    });

    const scanResult = await serverService.scanTakeover({
      host: '192.168.1.10',
      port: 2222,
      sshUser: 'root',
      sshKey: 'KEY',
      sshFingerprint: 'SHA256:abc',
    });

    expect(apiClient.post).toHaveBeenCalledWith('/system/takeover/scan', {
      host: '192.168.1.10:2222',
      sshUser: 'root',
      sshKey: 'KEY',
      sshFingerprint: 'SHA256:abc',
    });
    expect(scanResult.runId).toBe('run-1');
    expect(scanResult.stack.containers[0].name).toBe('web');

    await expect(
      serverService.scanTakeover({
        host: '192.168.1.10',
        sshUser: 'root',
        sshKey: 'KEY',
        sshFingerprint: '   ',
      })
    ).rejects.toThrow('SSH host key fingerprint is required.');

    vi.mocked(apiClient.post).mockResolvedValueOnce({
      success: true,
      message: 'Scan complete',
      data: {
        runId: 'run-2',
        stack: {
          containers: [
            {
              name: 'worker',
              image: 'alpine',
              ports: null,
              env: null,
              volumes: null,
              labels: null,
              status: 'running',
            },
          ],
          composeProjects: null,
          platform: 'docker',
          host: '192.168.1.10:22',
        },
      },
    });
    const normalized = await serverService.scanTakeover({
      host: '192.168.1.10',
      sshUser: 'root',
      sshKey: 'KEY',
      sshFingerprint: 'SHA256:abc',
    });
    expect(normalized.stack.composeProjects).toEqual([]);
    expect(normalized.stack.containers[0].ports).toEqual([]);
    expect(normalized.stack.containers[0].env).toEqual({});
    expect(normalized.stack.containers[0].volumes).toEqual([]);
    expect(normalized.stack.containers[0].labels).toEqual({});

    vi.mocked(apiClient.post).mockResolvedValueOnce({ success: true });
    await serverService.adoptTakeover({
      runId: 'run-1',
      projectName: 'migrated',
      serviceNames: ['web'],
    });
    expect(apiClient.post).toHaveBeenCalledWith('/system/takeover/adopt', {
      runId: 'run-1',
      projectName: 'migrated',
      serviceNames: ['web'],
    });
  });

  it('handles compose stack config envelopes and rejects omitted config', async () => {
    const stack = {
      id: 'st-1',
      projectId: 'proj-1',
      environmentId: 'env-1',
      name: 'web',
      revision: 2,
      status: 'READY',
      error: '',
      results: '[]',
    };

    vi.mocked(apiClient.get).mockResolvedValueOnce({
      success: true,
      message: 'Compose configuration',
      data: { stack, content: 'services:\n  web:\n    image: nginx' },
    });
    const wrapped = await composeService.getStackConfig('proj-1', 'st-1');
    expect(wrapped.data).toEqual({ stack, content: 'services:\n  web:\n    image: nginx' });

    vi.mocked(apiClient.get).mockResolvedValueOnce({
      success: true,
      message: 'Compose configuration',
      data: stack,
    });
    await expect(composeService.getStackConfig('proj-1', 'st-1')).rejects.toThrow(
      'Saved compose configuration was not returned by the server.'
    );
  });

  it('unwraps database browser responses and sends limit/offset', async () => {
    vi.mocked(apiClient.get).mockResolvedValueOnce({
      success: true,
      message: 'OK',
      data: [{ key: 'session:1', type: 'string', value: 'ok', ttl: -1 }],
    });
    const keys = await databasesService.listRedisKeys<{ key: string }>('db-1', 'session:*');
    expect(apiClient.get).toHaveBeenCalledWith('/databases/db-1/redis/keys?pattern=session%3A*');
    expect(keys).toEqual([{ key: 'session:1', type: 'string', value: 'ok', ttl: -1 }]);

    vi.mocked(apiClient.get).mockResolvedValueOnce({
      success: true,
      message: 'OK',
      data: [{ name: 'users', columns: [] }],
    });
    const schema = await databasesService.getSchemaNames('db-1');
    expect(schema).toEqual({ tables: ['users'] });

    vi.mocked(apiClient.get).mockResolvedValueOnce({
      success: true,
      message: 'OK',
      data: {
        columns: ['id'],
        rows: [{ id: 1 }],
        rowCount: 1,
        executionTimeMs: 4,
      },
    });
    const page = await databasesService.getTableDataPage('db-1', 'users', 2, 50);
    expect(apiClient.get).toHaveBeenCalledWith('/databases/db-1/data/users?limit=50&offset=50');
    expect(page).toEqual({ columns: ['id'], rows: [{ id: 1 }], rowCount: 1 });
  });

  it('polls deployment status and logs separately and stops on terminal status', async () => {
    vi.mocked(apiClient.get)
      .mockResolvedValueOnce({
        success: true,
        message: 'OK',
        data: { id: 'dep-1', status: 'READY' },
      })
      .mockResolvedValueOnce({
        success: true,
        message: 'OK',
        data: { deploymentId: 'dep-1', buildLogs: 'Build finished' },
      });

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    render(
      <QueryClientProvider client={queryClient}>
        <DeploymentProgress deploymentId="dep-1" />
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByText('Deployment: READY')).toBeTruthy();
      expect(screen.getByText('Build finished')).toBeTruthy();
    });
    expect(apiClient.get).toHaveBeenCalledWith('/deployments/dep-1');
    expect(apiClient.get).toHaveBeenCalledWith('/deployments/dep-1/logs');
    expect(screen.queryByRole('button', { name: 'Cancel deployment' })).toBeNull();
  });

  it('does not send unused stack form field on archive deploy', async () => {
    vi.mocked(apiClient.post).mockResolvedValueOnce({ success: true, message: 'Archive deployed' });
    const file = new File(['abc'], 'app.tar.gz', { type: 'application/gzip' });
    await libraryApi.deployArchive('proj-1', 'my-app', file);
    const [, body] = vi.mocked(apiClient.post).mock.calls[0];
    expect(body).toBeInstanceOf(FormData);
    expect((body as FormData).has('stack')).toBe(false);
    expect((body as FormData).get('projectId')).toBe('proj-1');
    expect((body as FormData).get('name')).toBe('my-app');
  });
});
