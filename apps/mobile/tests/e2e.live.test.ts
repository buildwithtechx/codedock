/**
 * @jest-environment node
 *
 * Live end-to-end tests against a running codedockd daemon.
 * Automatically skipped unless both CODEDOCK_E2E_URL and CODEDOCK_E2E_TOKEN are set.
 *
 * Example:
 *   CODEDOCK_E2E_URL=http://127.0.0.1:8080 CODEDOCK_E2E_TOKEN=pat_... npm run test:mobile
 */
import { MobileApi } from '@/services/api';

const E2E_URL = process.env.CODEDOCK_E2E_URL?.trim() || '';
const E2E_TOKEN = process.env.CODEDOCK_E2E_TOKEN?.trim() || '';
const describeLive = E2E_URL && E2E_TOKEN ? describe : describe.skip;

describeLive('MobileApi live E2E against codedockd', () => {
  jest.setTimeout(30_000);

  test('getMeta returns daemon metadata', async () => {
    const meta = await MobileApi.getMeta(E2E_URL);
    expect(meta).toBeTruthy();
    expect(meta.name).toBe('codedock');
    expect(typeof meta.version).toBe('string');
    expect(meta.version.length).toBeGreaterThan(0);
    expect(meta.capabilities).toBeDefined();
  });

  test('getMe returns unwrapped authenticated user profile', async () => {
    const me = await MobileApi.getMe(E2E_URL, E2E_TOKEN);
    expect(me).toBeTruthy();
    expect(typeof me.id).toBe('string');
    expect(me.id.length).toBeGreaterThan(0);
    expect(typeof me.email).toBe('string');
    expect(me.email).toContain('@');
    expect((me as unknown as Record<string, unknown>).data).toBeUndefined();
  });

  test('listOrganizations returns an array', async () => {
    const orgs = await MobileApi.listOrganizations(E2E_URL, E2E_TOKEN);
    expect(Array.isArray(orgs)).toBe(true);
    for (const org of orgs) {
      expect(typeof org.id).toBe('string');
      expect(typeof org.name).toBe('string');
    }
  });

  test('listProjects returns unwrapped records array', async () => {
    const projects = await MobileApi.listProjects(E2E_URL, E2E_TOKEN);
    expect(Array.isArray(projects)).toBe(true);
    for (const project of projects) {
      expect(typeof project.id).toBe('string');
      expect(typeof project.name).toBe('string');
    }
  });

  test('listApps returns unwrapped services array', async () => {
    const apps = await MobileApi.listApps(E2E_URL, E2E_TOKEN);
    expect(Array.isArray(apps)).toBe(true);
    for (const app of apps) {
      expect(typeof app.id).toBe('string');
      expect(typeof app.name).toBe('string');
    }
  });

  test('listDatabases returns unwrapped databases array', async () => {
    const databases = await MobileApi.listDatabases(E2E_URL, E2E_TOKEN);
    expect(Array.isArray(databases)).toBe(true);
    for (const db of databases) {
      expect(typeof db.id).toBe('string');
      expect(typeof db.name).toBe('string');
    }
  });

  test('listServers returns unwrapped servers array', async () => {
    const servers = await MobileApi.listServers(E2E_URL, E2E_TOKEN);
    expect(Array.isArray(servers)).toBe(true);
    for (const server of servers) {
      expect(typeof server.id).toBe('string');
      expect(typeof server.name).toBe('string');
    }
  });

  test('listDeployments resolves organizationId automatically and unwraps items', async () => {
    const deployments = await MobileApi.listDeployments(E2E_URL, E2E_TOKEN, 10);
    expect(Array.isArray(deployments)).toBe(true);

    if (deployments.length > 0) {
      const logs = await MobileApi.getDeploymentLogs(E2E_URL, E2E_TOKEN, deployments[0].id);
      expect(typeof logs).toBe('string');
      expect(logs.startsWith('{"status":"success"')).toBe(false);
    }

    const orgs = await MobileApi.listOrganizations(E2E_URL, E2E_TOKEN);
    if (orgs.length > 0) {
      const explicitDeps = await MobileApi.listDeployments(E2E_URL, E2E_TOKEN, 10, orgs[0].id);
      expect(Array.isArray(explicitDeps)).toBe(true);
    }
  });
});
