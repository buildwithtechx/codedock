import * as assert from 'node:assert';
import { describe, test } from 'vitest';
import { DatabasesApi, DeploymentsApi, InfrastructureApi, WorkloadsApi } from '../src/api';

const E2E_URL = process.env.CODEDOCK_E2E_URL?.trim();
const E2E_TOKEN = process.env.CODEDOCK_E2E_TOKEN?.trim();

describe.skipIf(!E2E_URL || !E2E_TOKEN)('Codedock Extension Live E2E Suite', () => {
  const url = E2E_URL || '';
  const token = E2E_TOKEN || '';

  test('InfrastructureApi.getMeta returns daemon metadata', async () => {
    const meta = await InfrastructureApi.getMeta(url);
    assert.strictEqual(typeof meta.name, 'string');
    assert.ok(meta.name.length > 0, 'Expected non-empty meta.name');
    assert.strictEqual(typeof meta.version, 'string');
    assert.ok(meta.version.length > 0, 'Expected non-empty meta.version');
    assert.strictEqual(typeof meta.capabilities, 'object');
  });

  test('InfrastructureApi.getMe returns authenticated user profile', async () => {
    const me = await InfrastructureApi.getMe(url, token);
    assert.strictEqual(typeof me.id, 'string');
    assert.ok(me.id.length > 0, 'Expected non-empty me.id');
    assert.strictEqual(typeof me.email, 'string');
    assert.ok(me.email.includes('@'), 'Expected valid me.email');
  });

  test('InfrastructureApi.listOrganizations returns organizations array', async () => {
    const orgs = await InfrastructureApi.listOrganizations(url, token);
    assert.ok(Array.isArray(orgs), 'Expected organizations to be an array');
    for (const org of orgs) {
      assert.strictEqual(typeof org.id, 'string');
      assert.strictEqual(typeof org.name, 'string');
    }
  });

  test('InfrastructureApi.listServers returns servers array', async () => {
    const servers = await InfrastructureApi.listServers(url, token);
    assert.ok(Array.isArray(servers), 'Expected servers to be an array');
  });

  test('InfrastructureApi.getSystemStats returns system metrics', async () => {
    const stats = await InfrastructureApi.getSystemStats(url, token);
    assert.strictEqual(typeof stats, 'object');
    assert.ok(stats !== null, 'Expected non-null stats object');
    assert.ok(
      stats.cpu !== undefined || stats.memory !== undefined || stats.uptimeSeconds !== undefined,
      'Expected stats to include cpu, memory, or uptimeSeconds'
    );
  }, 15_000);

  test('WorkloadsApi.listProjects returns projects array', async () => {
    const projects = await WorkloadsApi.listProjects(url, token);
    assert.ok(Array.isArray(projects), 'Expected projects to be an array');
  });

  test('WorkloadsApi.listApps returns apps array', async () => {
    const apps = await WorkloadsApi.listApps(url, token);
    assert.ok(Array.isArray(apps), 'Expected apps to be an array');
  });

  test('DatabasesApi.listDatabases returns databases array with normalized type', async () => {
    const databases = await DatabasesApi.listDatabases(url, token);
    assert.ok(Array.isArray(databases), 'Expected databases to be an array');
    for (const db of databases) {
      assert.strictEqual(typeof db.id, 'string');
      assert.strictEqual(typeof db.type, 'string');
    }
  });

  test('DeploymentsApi.listDeployments resolves organizationId and returns deployments array', async () => {
    const deployments = await DeploymentsApi.listDeployments(url, token, 10);
    assert.ok(Array.isArray(deployments), 'Expected deployments to be an array');

    const orgs = await InfrastructureApi.listOrganizations(url, token);
    if (orgs.length > 0) {
      const explicit = await DeploymentsApi.listDeployments(url, token, 10, orgs[0].id);
      assert.ok(Array.isArray(explicit), 'Expected explicit org deployments to be an array');
    }
  });
});
