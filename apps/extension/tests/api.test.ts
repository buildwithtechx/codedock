import * as assert from 'node:assert';
import { afterEach, describe, test } from 'vitest';
import {
  DatabasesApi,
  DeploymentsApi,
  InfrastructureApi,
  streamRuntimeLogs,
  WorkloadsApi,
} from '../src/api';

const jsonResponse = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

describe('Codedock API Client Suite', () => {
  const originalFetch = globalThis.fetch;

  afterEach(() => {
    globalThis.fetch = originalFetch;
  });

  test('getMeta returns raw metadata', async () => {
    globalThis.fetch = (async (url: string | URL | Request) => {
      assert.strictEqual(url.toString(), 'http://localhost:8080/api/meta');
      return jsonResponse({
        name: 'codedock',
        version: 'v1.0.0',
        capabilities: { sseLogs: true, push: true, actions: true, apps: true },
      });
    }) as typeof fetch;

    const meta = await InfrastructureApi.getMeta('http://localhost:8080/');
    assert.strictEqual(meta.name, 'codedock');
    assert.strictEqual(meta.version, 'v1.0.0');
    assert.strictEqual(meta.capabilities.sseLogs, true);
  });

  test('getMeta unwraps data envelope when present', async () => {
    globalThis.fetch = (async () =>
      jsonResponse({
        status: 'success',
        message: 'OK',
        data: {
          name: 'codedock',
          version: 'v2.0.0',
          capabilities: { sseLogs: true, push: false, actions: true, apps: true },
        },
      })) as typeof fetch;

    const meta = await InfrastructureApi.getMeta('http://localhost:8080');
    assert.strictEqual(meta.version, 'v2.0.0');
  });

  test('getMe unwraps { status, message, data } envelope', async () => {
    globalThis.fetch = (async (url: string | URL | Request, init?: RequestInit) => {
      assert.strictEqual(url.toString(), 'http://localhost:8080/api/auth/me');
      assert.strictEqual(
        init?.headers && (init.headers as Headers).get?.('Authorization'),
        'Bearer test-pat'
      );
      return jsonResponse({
        status: 'success',
        message: 'Profile retrieved',
        data: {
          id: 'user-env-1',
          email: 'env@codedock.io',
          name: 'Env User',
          role: 'admin',
        },
      });
    }) as typeof fetch;

    const me = await InfrastructureApi.getMe('http://localhost:8080', 'test-pat');
    assert.strictEqual(me.id, 'user-env-1');
    assert.strictEqual(me.email, 'env@codedock.io');
    assert.strictEqual(me.role, 'admin');
  });

  test('getMe falls back to raw user profile object', async () => {
    globalThis.fetch = (async () =>
      jsonResponse({
        id: 'user-1',
        email: 'admin@codedock.io',
        name: 'Admin',
      })) as typeof fetch;

    const me = await InfrastructureApi.getMe('http://localhost:8080', 'test-pat');
    assert.strictEqual(me.id, 'user-1');
    assert.strictEqual(me.email, 'admin@codedock.io');
  });

  test('listOrganizations handles raw array and enveloped array', async () => {
    globalThis.fetch = (async (url: string | URL | Request) => {
      assert.strictEqual(url.toString(), 'http://localhost:8080/api/organizations');
      return jsonResponse([{ id: 'org-1', name: 'Acme' }]);
    }) as typeof fetch;

    const rawOrgs = await InfrastructureApi.listOrganizations('http://localhost:8080', 'test-pat');
    assert.strictEqual(rawOrgs.length, 1);
    assert.strictEqual(rawOrgs[0].id, 'org-1');

    globalThis.fetch = (async () =>
      jsonResponse({
        status: 'success',
        message: 'OK',
        data: [{ id: 'org-2', name: 'Beta' }],
      })) as typeof fetch;

    const envOrgs = await InfrastructureApi.listOrganizations('http://localhost:8080', 'test-pat');
    assert.strictEqual(envOrgs.length, 1);
    assert.strictEqual(envOrgs[0].id, 'org-2');
  });

  test('listProjects unwraps paginated data.records envelope across pages', async () => {
    const requested: string[] = [];
    globalThis.fetch = (async (url: string | URL | Request) => {
      const target = url.toString();
      requested.push(target);
      if (target === 'http://localhost:8080/api/projects?page=1&limit=100') {
        return jsonResponse({
          status: 'success',
          message: 'Operation successful',
          data: {
            records: [{ id: 'proj-1', name: 'Core API' }],
            total: 2,
            page: 1,
            totalPages: 2,
          },
        });
      }
      assert.strictEqual(target, 'http://localhost:8080/api/projects?page=2&limit=100');
      return jsonResponse({
        status: 'success',
        message: 'Operation successful',
        data: {
          records: [{ id: 'proj-2', name: 'Web App' }],
          total: 2,
          page: 2,
          totalPages: 2,
        },
      });
    }) as typeof fetch;

    const projects = await WorkloadsApi.listProjects('http://localhost:8080', 'test-pat');
    assert.strictEqual(requested.length, 2);
    assert.strictEqual(projects.length, 2);
    assert.strictEqual(projects[0].id, 'proj-1');
    assert.strictEqual(projects[1].name, 'Web App');
  });

  test('listProjects handles plain array and null records safely', async () => {
    globalThis.fetch = (async () =>
      jsonResponse([{ id: 'proj-raw', name: 'Raw Project' }])) as typeof fetch;
    const rawProjects = await WorkloadsApi.listProjects('http://localhost:8080', 'test-pat');
    assert.strictEqual(rawProjects.length, 1);
    assert.strictEqual(rawProjects[0].id, 'proj-raw');

    globalThis.fetch = (async () =>
      jsonResponse({
        status: 'success',
        data: { records: null, total: 0, page: 1, totalPages: 0 },
      })) as typeof fetch;
    const emptyProjects = await WorkloadsApi.listProjects('http://localhost:8080', 'test-pat');
    assert.deepStrictEqual(emptyProjects, []);
  });

  test('listApps returns array of apps from raw array and envelope', async () => {
    globalThis.fetch = (async () =>
      jsonResponse([
        { id: 'app-1', name: 'web-service', status: 'running' },
        { id: 'app-2', name: 'api-service', status: 'stopped' },
      ])) as typeof fetch;

    const apps = await WorkloadsApi.listApps('http://localhost:8080', 'test-pat');
    assert.strictEqual(apps.length, 2);
    assert.strictEqual(apps[0].name, 'web-service');
    assert.strictEqual(apps[1].status, 'stopped');

    globalThis.fetch = (async (url: string | URL | Request) => {
      assert.strictEqual(url.toString(), 'http://localhost:8080/api/services');
      return jsonResponse({
        status: 'success',
        message: 'Operation successful',
        data: [{ id: 'app-env-1', name: 'envelope-app', status: 'running' }],
      });
    }) as typeof fetch;

    const envApps = await WorkloadsApi.listApps('http://localhost:8080', 'test-pat');
    assert.strictEqual(envApps.length, 1);
    assert.strictEqual(envApps[0].id, 'app-env-1');
    assert.strictEqual(envApps[0].name, 'envelope-app');
  });

  test('getAppVariables unwraps data envelope and plain array', async () => {
    globalThis.fetch = (async (url: string | URL | Request) => {
      assert.strictEqual(url.toString(), 'http://localhost:8080/api/services/svc-1/variables');
      return jsonResponse({
        status: 'success',
        message: 'Operation successful',
        data: [{ id: 'var-1', key: 'NODE_ENV', value: 'production', isSecret: false }],
      });
    }) as typeof fetch;

    const envVars = await WorkloadsApi.getAppVariables('http://localhost:8080', 'test-pat', 'svc-1');
    assert.strictEqual(envVars.length, 1);
    assert.strictEqual(envVars[0].key, 'NODE_ENV');
    assert.strictEqual(envVars[0].value, 'production');

    globalThis.fetch = (async () =>
      jsonResponse([{ id: 'var-2', key: 'PORT', value: '3000' }])) as typeof fetch;

    const rawVars = await WorkloadsApi.getAppVariables('http://localhost:8080', 'test-pat', 'svc-1');
    assert.strictEqual(rawVars.length, 1);
    assert.strictEqual(rawVars[0].key, 'PORT');
  });

  test('redeployApp triggers deployment', async () => {
    let called = false;
    globalThis.fetch = (async (url: string | URL | Request) => {
      if (url.toString().includes('/api/services/app-1/redeploy')) {
        called = true;
        return jsonResponse({ status: 'success' });
      }
      return new Response(null, { status: 404 });
    }) as typeof fetch;

    await WorkloadsApi.redeployApp('http://localhost:8080', 'test-pat', 'app-1');
    assert.strictEqual(called, true);
  });

  test('listDatabases unwraps envelope and normalizes backend engine field', async () => {
    globalThis.fetch = (async (url: string | URL | Request) => {
      assert.strictEqual(url.toString(), 'http://localhost:8080/api/databases');
      return jsonResponse({
        status: 'success',
        message: 'Operation successful',
        data: [{ id: 'db-1', name: 'pg-main', engine: 'postgres', status: 'running' }],
      });
    }) as typeof fetch;

    const dbs = await DatabasesApi.listDatabases('http://localhost:8080', 'test-pat');
    assert.strictEqual(dbs.length, 1);
    assert.strictEqual(dbs[0].name, 'pg-main');
    assert.strictEqual(dbs[0].type, 'postgres');
    assert.strictEqual(dbs[0].engine, 'postgres');

    globalThis.fetch = (async () =>
      jsonResponse([{ id: 'db-2', name: 'redis-1', type: 'redis', status: 'running' }])) as typeof fetch;

    const rawDbs = await DatabasesApi.listDatabases('http://localhost:8080', 'test-pat');
    assert.strictEqual(rawDbs.length, 1);
    assert.strictEqual(rawDbs[0].type, 'redis');
  });

  test('revealCredentials unwraps data envelope and raw object', async () => {
    globalThis.fetch = (async (url: string | URL | Request) => {
      assert.strictEqual(
        url.toString(),
        'http://localhost:8080/api/databases/db-1/credentials/reveal'
      );
      return jsonResponse({
        status: 'success',
        message: 'Credentials retrieved successfully',
        data: { password: 'secret-password' },
      });
    }) as typeof fetch;

    const creds = await DatabasesApi.revealCredentials('http://localhost:8080', 'test-pat', 'db-1');
    assert.strictEqual(creds.password, 'secret-password');

    globalThis.fetch = (async () =>
      jsonResponse({ username: 'admin', password: 'raw-password' })) as typeof fetch;

    const rawCreds = await DatabasesApi.revealCredentials(
      'http://localhost:8080',
      'test-pat',
      'db-1'
    );
    assert.strictEqual(rawCreds.password, 'raw-password');
    assert.strictEqual(rawCreds.username, 'admin');
  });

  test('listDeployments resolves organizationId via /api/organizations and unwraps data.items', async () => {
    const requestedUrls: string[] = [];
    globalThis.fetch = (async (url: string | URL | Request) => {
      const target = url.toString();
      requestedUrls.push(target);
      if (target === 'http://localhost:8080/api/organizations') {
        return jsonResponse([{ id: 'org-123', name: 'Default Org' }]);
      }
      if (target === 'http://localhost:8080/api/deployments?organizationId=org-123&limit=20') {
        return jsonResponse({
          status: 'success',
          message: 'Deployments retrieved',
          data: {
            items: [{ id: 'dep-1', serviceName: 'web', status: 'succeeded' }],
            total: 1,
          },
        });
      }
      return new Response(null, { status: 404 });
    }) as typeof fetch;

    const deps = await DeploymentsApi.listDeployments('http://localhost:8080', 'test-pat');
    assert.deepStrictEqual(requestedUrls, [
      'http://localhost:8080/api/organizations',
      'http://localhost:8080/api/deployments?organizationId=org-123&limit=20',
    ]);
    assert.strictEqual(deps.length, 1);
    assert.strictEqual(deps[0].status, 'succeeded');
  });

  test('listDeployments uses explicit organizationId without fetching organizations', async () => {
    const requestedUrls: string[] = [];
    globalThis.fetch = (async (url: string | URL | Request) => {
      requestedUrls.push(url.toString());
      return jsonResponse({
        status: 'success',
        message: 'Deployments retrieved',
        data: {
          items: [{ id: 'dep-2', serviceName: 'api', status: 'running' }],
          total: 1,
        },
      });
    }) as typeof fetch;

    const deps = await DeploymentsApi.listDeployments(
      'http://localhost:8080',
      'test-pat',
      15,
      'org-explicit'
    );
    assert.deepStrictEqual(requestedUrls, [
      'http://localhost:8080/api/deployments?organizationId=org-explicit&limit=15',
    ]);
    assert.strictEqual(deps.length, 1);
    assert.strictEqual(deps[0].id, 'dep-2');
  });

  test('listDeployments returns empty array when no organizations exist or items is null', async () => {
    globalThis.fetch = (async () => jsonResponse([])) as typeof fetch;
    const noOrgDeps = await DeploymentsApi.listDeployments('http://localhost:8080', 'test-pat');
    assert.deepStrictEqual(noOrgDeps, []);

    globalThis.fetch = (async () =>
      jsonResponse({
        status: 'success',
        data: { items: null, total: 0 },
      })) as typeof fetch;
    const nullItemsDeps = await DeploymentsApi.listDeployments(
      'http://localhost:8080',
      'test-pat',
      10,
      'org-1'
    );
    assert.deepStrictEqual(nullItemsDeps, []);

    globalThis.fetch = (async () =>
      jsonResponse([{ id: 'dep-raw', status: 'failed' }])) as typeof fetch;
    const rawDeps = await DeploymentsApi.listDeployments(
      'http://localhost:8080',
      'test-pat',
      10,
      'org-1'
    );
    assert.strictEqual(rawDeps.length, 1);
    assert.strictEqual(rawDeps[0].id, 'dep-raw');
  });

  test('getDeploymentLogs unwraps data.buildLogs, raw buildLogs, and plain text', async () => {
    globalThis.fetch = (async (url: string | URL | Request) => {
      assert.strictEqual(url.toString(), 'http://localhost:8080/api/deployments/dep-1/logs');
      return jsonResponse({
        status: 'success',
        message: 'Logs retrieved',
        data: { deploymentId: 'dep-1', buildLogs: 'line 1\nline 2' },
      });
    }) as typeof fetch;

    const envLogs = await DeploymentsApi.getDeploymentLogs(
      'http://localhost:8080',
      'test-pat',
      'dep-1'
    );
    assert.strictEqual(envLogs, 'line 1\nline 2');

    globalThis.fetch = (async () =>
      jsonResponse({ buildLogs: 'raw json log' })) as typeof fetch;
    const rawJsonLogs = await DeploymentsApi.getDeploymentLogs(
      'http://localhost:8080',
      'test-pat',
      'dep-1'
    );
    assert.strictEqual(rawJsonLogs, 'raw json log');

    globalThis.fetch = (async () =>
      new Response('plain text log', {
        status: 200,
        headers: { 'Content-Type': 'text/plain' },
      })) as typeof fetch;
    const textLogs = await DeploymentsApi.getDeploymentLogs(
      'http://localhost:8080',
      'test-pat',
      'dep-1'
    );
    assert.strictEqual(textLogs, 'plain text log');
  });

  test('listServers unwraps data envelope and plain array', async () => {
    globalThis.fetch = (async (url: string | URL | Request) => {
      assert.strictEqual(url.toString(), 'http://localhost:8080/api/servers');
      return jsonResponse({
        status: 'success',
        message: 'Servers retrieved',
        data: [{ id: 'srv-1', name: 'prod-1', ipAddress: '10.0.0.1', status: 'online' }],
      });
    }) as typeof fetch;

    const servers = await InfrastructureApi.listServers('http://localhost:8080', 'test-pat');
    assert.strictEqual(servers.length, 1);
    assert.strictEqual(servers[0].name, 'prod-1');

    globalThis.fetch = (async () =>
      jsonResponse([{ id: 'srv-2', name: 'raw-1', ipAddress: '10.0.0.2', status: 'offline' }])) as typeof fetch;

    const rawServers = await InfrastructureApi.listServers('http://localhost:8080', 'test-pat');
    assert.strictEqual(rawServers.length, 1);
    assert.strictEqual(rawServers[0].id, 'srv-2');
  });

  test('testServerSSH normalizes status=success envelope and explicit success boolean', async () => {
    globalThis.fetch = (async () =>
      jsonResponse({
        status: 'success',
        message: 'SSH connection successful',
      })) as typeof fetch;

    const okRes = await InfrastructureApi.testServerSSH(
      'http://localhost:8080',
      'test-pat',
      'srv-1'
    );
    assert.strictEqual(okRes.success, true);
    assert.strictEqual(okRes.message, 'SSH connection successful');

    globalThis.fetch = (async () =>
      jsonResponse({ success: false, message: 'Auth failed' })) as typeof fetch;

    const failRes = await InfrastructureApi.testServerSSH(
      'http://localhost:8080',
      'test-pat',
      'srv-1'
    );
    assert.strictEqual(failRes.success, false);
    assert.strictEqual(failRes.message, 'Auth failed');
  });

  test('getSystemStats unwraps data envelope and raw stats', async () => {
    globalThis.fetch = (async (url: string | URL | Request) => {
      assert.strictEqual(url.toString(), 'http://localhost:8080/api/system/stats');
      return jsonResponse({
        status: 'success',
        message: 'System stats',
        data: {
          cpu: { percent: 12.5, cores: 4 },
          memory: { totalMb: 8192, usedMb: 2048, percent: 25 },
          disk: { totalGb: 100, usedGb: 40, percent: 40 },
          uptimeSeconds: 3600,
        },
      });
    }) as typeof fetch;

    const stats = await InfrastructureApi.getSystemStats('http://localhost:8080', 'test-pat');
    assert.strictEqual(stats.cpu?.percent, 12.5);
    assert.strictEqual(stats.memory?.percent, 25);
    assert.strictEqual(stats.uptimeSeconds, 3600);

    globalThis.fetch = (async () =>
      jsonResponse({ cpu: { percent: 5, cores: 2 }, uptimeSeconds: 120 })) as typeof fetch;

    const rawStats = await InfrastructureApi.getSystemStats('http://localhost:8080', 'test-pat');
    assert.strictEqual(rawStats.cpu?.percent, 5);
    assert.strictEqual(rawStats.uptimeSeconds, 120);
  });

  test('streamRuntimeLogs handles JSON envelope and trailing SSE lines', async () => {
    const jsonLines: string[] = [];
    globalThis.fetch = (async () =>
      jsonResponse({
        status: 'success',
        message: 'Runtime logs',
        data: { logs: 'booting\nready' },
      })) as typeof fetch;

    await new Promise<void>((resolve, reject) => {
      streamRuntimeLogs(
        'http://localhost:8080',
        'test-pat',
        'app-1',
        (line) => {
          jsonLines.push(line);
          if (jsonLines.length === 2) resolve();
        },
        reject
      );
    });
    assert.deepStrictEqual(jsonLines, ['booting', 'ready']);

    const sseLines: string[] = [];
    globalThis.fetch = (async () =>
      new Response('data: first\ndata: second-no-newline', {
        status: 200,
        headers: { 'Content-Type': 'text/event-stream' },
      })) as typeof fetch;

    await new Promise<void>((resolve, reject) => {
      streamRuntimeLogs(
        'http://localhost:8080',
        'test-pat',
        'app-1',
        (line) => {
          sseLines.push(line);
          if (sseLines.length === 2) resolve();
        },
        reject
      );
    });
    assert.deepStrictEqual(sseLines, ['first', 'second-no-newline']);
  });
});
