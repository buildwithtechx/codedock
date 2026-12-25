import axios from 'axios';
import { MobileApi } from '@/services/api';

jest.mock('axios');

const mockedAxios = axios as jest.Mocked<typeof axios>;

type MockClient = {
  get: jest.Mock;
  post: jest.Mock;
};

describe('MobileApi contracts & envelope unwrapping', () => {
  let mockClient: MockClient;
  const baseUrl = 'https://codedock.example.com/';
  const token = ' pat_secret_123 ';

  beforeEach(() => {
    jest.clearAllMocks();
    mockClient = {
      get: jest.fn(),
      post: jest.fn(),
    };
    mockedAxios.create.mockReturnValue(mockClient as unknown as ReturnType<typeof axios.create>);
  });

  test('creates axios client with trimmed URL and Bearer token', async () => {
    mockClient.get.mockResolvedValueOnce({
      data: { status: 'success', message: 'Profile retrieved', data: { id: 'u1', email: 'a@b.co' } },
    });

    await MobileApi.getMe(baseUrl, token);

    expect(mockedAxios.create).toHaveBeenCalledWith(
      expect.objectContaining({
        baseURL: 'https://codedock.example.com',
        headers: {
          Accept: 'application/json',
          Authorization: 'Bearer pat_secret_123',
        },
        timeout: 15000,
      })
    );
  });

  test('getMeta handles raw backend response and enveloped response', async () => {
    const rawMeta = {
      name: 'codedock',
      version: '1.2.3',
      capabilities: { sseLogs: true, push: true, actions: true, apps: true, mcp: true, ai: true },
    };

    mockClient.get.mockResolvedValueOnce({ data: rawMeta });
    await expect(MobileApi.getMeta(baseUrl)).resolves.toEqual(rawMeta);
    expect(mockClient.get).toHaveBeenLastCalledWith('/api/meta');

    mockClient.get.mockResolvedValueOnce({
      data: { status: 'success', message: 'OK', data: rawMeta },
    });
    await expect(MobileApi.getMeta(baseUrl)).resolves.toEqual(rawMeta);
  });

  test('getMe unwraps standard API envelope to UserProfile', async () => {
    const user = { id: 'user-1', email: 'dev@codedock.dev', name: 'Dev', role: 'owner' };
    mockClient.get.mockResolvedValueOnce({
      data: { status: 'success', message: 'Profile retrieved', data: user },
    });

    await expect(MobileApi.getMe(baseUrl, token)).resolves.toEqual(user);
    expect(mockClient.get).toHaveBeenCalledWith('/api/auth/me');
  });

  test('startDeviceAuth and pollDeviceToken unwrap envelope payloads', async () => {
    const session = {
      deviceCode: 'dev-code-1',
      userCode: 'ABCD-1234',
      verificationUri: '/auth/device',
      verificationUriComplete: '/auth/device?code=ABCD-1234',
      expiresIn: 900,
      interval: 2,
    };
    mockClient.post.mockResolvedValueOnce({
      data: { status: 'success', message: 'Device code generated', data: session },
    });
    await expect(MobileApi.startDeviceAuth(baseUrl, 'Codedock Mobile')).resolves.toEqual(session);
    expect(mockClient.post).toHaveBeenLastCalledWith('/api/auth/device/code', {
      clientName: 'Codedock Mobile',
    });

    const approved = { status: 'approved' as const, token: 'pat_new', email: 'u@x.com', name: 'U' };
    mockClient.post.mockResolvedValueOnce({
      data: { status: 'success', message: 'Device authorized', data: approved },
    });
    await expect(MobileApi.pollDeviceToken(baseUrl, 'dev-code-1')).resolves.toEqual(approved);
    expect(mockClient.post).toHaveBeenLastCalledWith('/api/auth/device/token', {
      deviceCode: 'dev-code-1',
    });
  });

  test('listOrganizations handles raw array, null, and enveloped array', async () => {
    const orgs = [{ id: 'org-1', name: 'Acme' }];
    mockClient.get.mockResolvedValueOnce({ data: orgs });
    await expect(MobileApi.listOrganizations(baseUrl, token)).resolves.toEqual(orgs);
    expect(mockClient.get).toHaveBeenLastCalledWith('/api/organizations');

    mockClient.get.mockResolvedValueOnce({ data: null });
    await expect(MobileApi.listOrganizations(baseUrl, token)).resolves.toEqual([]);

    mockClient.get.mockResolvedValueOnce({
      data: { status: 'success', message: 'OK', data: orgs },
    });
    await expect(MobileApi.listOrganizations(baseUrl, token)).resolves.toEqual(orgs);
  });

  test('listProjects unwraps paginated envelope data.records and fallbacks', async () => {
    const projects = [{ id: 'proj-1', name: 'Web App' }];

    // Real backend paginated shape
    mockClient.get.mockResolvedValueOnce({
      data: {
        status: 'success',
        message: 'Operation successful',
        data: { records: projects, total: 1, page: 1, totalPages: 1 },
      },
    });
    await expect(MobileApi.listProjects(baseUrl, token)).resolves.toEqual(projects);
    expect(mockClient.get).toHaveBeenLastCalledWith('/api/projects');

    // Empty/null records in paginated envelope
    mockClient.get.mockResolvedValueOnce({
      data: {
        status: 'success',
        message: 'Operation successful',
        data: { records: null, total: 0, page: 1, totalPages: 0 },
      },
    });
    await expect(MobileApi.listProjects(baseUrl, token)).resolves.toEqual([]);

    // Non-paginated envelope
    mockClient.get.mockResolvedValueOnce({
      data: { status: 'success', message: 'OK', data: projects },
    });
    await expect(MobileApi.listProjects(baseUrl, token)).resolves.toEqual(projects);

    // Legacy { projects } shape
    mockClient.get.mockResolvedValueOnce({ data: { projects } });
    await expect(MobileApi.listProjects(baseUrl, token)).resolves.toEqual(projects);

    // Raw array shape
    mockClient.get.mockResolvedValueOnce({ data: projects });
    await expect(MobileApi.listProjects(baseUrl, token)).resolves.toEqual(projects);
  });

  test('listApps unwraps envelope array for all services and project-scoped services', async () => {
    const apps = [{ id: 'app-1', name: 'api', status: 'running' }];

    mockClient.get.mockResolvedValueOnce({
      data: { status: 'success', message: 'Operation successful', data: apps },
    });
    await expect(MobileApi.listApps(baseUrl, token)).resolves.toEqual(apps);
    expect(mockClient.get).toHaveBeenLastCalledWith('/api/services');

    mockClient.get.mockResolvedValueOnce({
      data: { status: 'success', message: 'Operation successful', data: apps },
    });
    await expect(MobileApi.listApps(baseUrl, token, 'proj/1')).resolves.toEqual(apps);
    expect(mockClient.get).toHaveBeenLastCalledWith('/api/projects/proj%2F1/services');

    // Omitted data (Go nil slice with omitempty)
    mockClient.get.mockResolvedValueOnce({
      data: { status: 'success', message: 'Operation successful' },
    });
    await expect(MobileApi.listApps(baseUrl, token)).resolves.toEqual([]);

    // Legacy { services }
    mockClient.get.mockResolvedValueOnce({ data: { services: apps } });
    await expect(MobileApi.listApps(baseUrl, token)).resolves.toEqual(apps);
  });

  test('app lifecycle actions hit expected endpoints', async () => {
    mockClient.post.mockResolvedValue({ data: { status: 'success' } });

    await MobileApi.redeployApp(baseUrl, token, 'app 1');
    expect(mockClient.post).toHaveBeenLastCalledWith('/api/services/app%201/redeploy');

    await MobileApi.restartApp(baseUrl, token, 'app 1');
    expect(mockClient.post).toHaveBeenLastCalledWith('/api/services/app%201/restart');

    await MobileApi.stopApp(baseUrl, token, 'app 1');
    expect(mockClient.post).toHaveBeenLastCalledWith('/api/services/app%201/stop');
  });

  test('listDatabases unwraps envelope array and handles null/raw shapes', async () => {
    const dbs = [{ id: 'db-1', name: 'main-pg', engine: 'postgres', status: 'running' }];

    mockClient.get.mockResolvedValueOnce({
      data: { status: 'success', message: 'Operation successful', data: dbs },
    });
    await expect(MobileApi.listDatabases(baseUrl, token)).resolves.toEqual(dbs);
    expect(mockClient.get).toHaveBeenLastCalledWith('/api/databases');

    mockClient.get.mockResolvedValueOnce({
      data: { status: 'success', message: 'Operation successful', data: null },
    });
    await expect(MobileApi.listDatabases(baseUrl, token)).resolves.toEqual([]);

    mockClient.get.mockResolvedValueOnce({ data: dbs });
    await expect(MobileApi.listDatabases(baseUrl, token)).resolves.toEqual(dbs);
  });

  test('database lifecycle actions hit expected endpoints', async () => {
    mockClient.post.mockResolvedValue({ data: { status: 'success' } });

    await MobileApi.startDatabase(baseUrl, token, 'db/1');
    expect(mockClient.post).toHaveBeenLastCalledWith('/api/databases/db%2F1/start');

    await MobileApi.stopDatabase(baseUrl, token, 'db/1');
    expect(mockClient.post).toHaveBeenLastCalledWith('/api/databases/db%2F1/stop');

    await MobileApi.restartDatabase(baseUrl, token, 'db/1');
    expect(mockClient.post).toHaveBeenLastCalledWith('/api/databases/db%2F1/restart');
  });

  test('revealDatabaseCredentials unwraps envelope data.password', async () => {
    mockClient.post.mockResolvedValueOnce({
      data: {
        status: 'success',
        message: 'Credentials retrieved successfully',
        data: { password: 'super-secret-password' },
      },
    });

    await expect(MobileApi.revealDatabaseCredentials(baseUrl, token, 'db-1')).resolves.toEqual({
      password: 'super-secret-password',
    });
    expect(mockClient.post).toHaveBeenCalledWith('/api/databases/db-1/credentials/reveal');

    // Empty envelope data fallback
    mockClient.post.mockResolvedValueOnce({
      data: { status: 'success', message: 'OK', data: null },
    });
    await expect(MobileApi.revealDatabaseCredentials(baseUrl, token, 'db-1')).resolves.toEqual({});
  });

  test('listServers unwraps envelope array and handles null/raw shapes', async () => {
    const servers = [{ id: 'srv-1', name: 'local', status: 'online' }];

    mockClient.get.mockResolvedValueOnce({
      data: { status: 'success', message: 'Servers retrieved', data: servers },
    });
    await expect(MobileApi.listServers(baseUrl, token)).resolves.toEqual(servers);
    expect(mockClient.get).toHaveBeenLastCalledWith('/api/servers');

    mockClient.get.mockResolvedValueOnce({
      data: { status: 'success', message: 'Servers retrieved', data: null },
    });
    await expect(MobileApi.listServers(baseUrl, token)).resolves.toEqual([]);

    mockClient.get.mockResolvedValueOnce({ data: servers });
    await expect(MobileApi.listServers(baseUrl, token)).resolves.toEqual(servers);
  });

  test('listDeployments resolves organizationId via /api/organizations and unwraps data.items', async () => {
    const deployments = [{ id: 'dep-1', serviceName: 'api', status: 'active' }];

    mockClient.get
      .mockResolvedValueOnce({ data: [{ id: 'org-123', name: 'Primary Org' }] })
      .mockResolvedValueOnce({
        data: {
          status: 'success',
          message: 'Deployments retrieved',
          data: { items: deployments, total: 1 },
        },
      });

    await expect(MobileApi.listDeployments(baseUrl, token, 15)).resolves.toEqual(deployments);
    expect(mockClient.get).toHaveBeenNthCalledWith(1, '/api/organizations');
    expect(mockClient.get).toHaveBeenNthCalledWith(2, '/api/deployments', {
      params: { organizationId: 'org-123', limit: 15 },
    });
  });

  test('listDeployments uses explicit organizationId without fetching organizations', async () => {
    const deployments = [{ id: 'dep-2', serviceName: 'web', status: 'failed' }];

    mockClient.get.mockResolvedValueOnce({
      data: {
        status: 'success',
        message: 'Deployments retrieved',
        data: { items: deployments, total: 1 },
      },
    });

    await expect(MobileApi.listDeployments(baseUrl, token, 5, 'org-explicit')).resolves.toEqual(
      deployments
    );
    expect(mockClient.get).toHaveBeenCalledTimes(1);
    expect(mockClient.get).toHaveBeenCalledWith('/api/deployments', {
      params: { organizationId: 'org-explicit', limit: 5 },
    });
  });

  test('listDeployments returns empty array when user has no organizations or items is null', async () => {
    mockClient.get.mockResolvedValueOnce({ data: [] });
    await expect(MobileApi.listDeployments(baseUrl, token, 20)).resolves.toEqual([]);
    expect(mockClient.get).toHaveBeenCalledTimes(1);

    mockClient.get.mockResolvedValueOnce({
      data: {
        status: 'success',
        message: 'Deployments retrieved',
        data: { items: null, total: 0 },
      },
    });
    await expect(MobileApi.listDeployments(baseUrl, token, 20, 'org-1')).resolves.toEqual([]);
  });

  test('getDeploymentLogs unwraps envelope data.buildLogs and avoids returning raw JSON', async () => {
    // Real backend envelope
    mockClient.get.mockResolvedValueOnce({
      data: {
        status: 'success',
        message: 'Logs retrieved',
        data: { deploymentId: 'dep-1', buildLogs: 'Step 1: build\nStep 2: done' },
      },
    });
    await expect(MobileApi.getDeploymentLogs(baseUrl, token, 'dep-1')).resolves.toBe(
      'Step 1: build\nStep 2: done'
    );
    expect(mockClient.get).toHaveBeenLastCalledWith('/api/deployments/dep-1/logs');

    // Empty buildLogs string should return '' (not JSON)
    mockClient.get.mockResolvedValueOnce({
      data: {
        status: 'success',
        message: 'Logs retrieved',
        data: { deploymentId: 'dep-1', buildLogs: '' },
      },
    });
    await expect(MobileApi.getDeploymentLogs(baseUrl, token, 'dep-1')).resolves.toBe('');

    // Raw string
    mockClient.get.mockResolvedValueOnce({ data: 'plain text log output' });
    await expect(MobileApi.getDeploymentLogs(baseUrl, token, 'dep-1')).resolves.toBe(
      'plain text log output'
    );

    // Unexpected object shape returns '' rather than stringifying envelope
    mockClient.get.mockResolvedValueOnce({
      data: { status: 'success', message: 'Logs retrieved', data: {} },
    });
    await expect(MobileApi.getDeploymentLogs(baseUrl, token, 'dep-1')).resolves.toBe('');
  });

  test('registerDeviceToken posts { token, platform } to /api/notifications/devices', async () => {
    mockClient.post.mockResolvedValueOnce({
      data: {
        status: 'success',
        message: 'Device token registered successfully',
        data: { id: 'dt-1', token: 'ExponentPushToken[abc]', platform: 'ios' },
      },
    });

    await MobileApi.registerDeviceToken(baseUrl, token, 'ExponentPushToken[abc]', 'ios');

    expect(mockClient.post).toHaveBeenCalledWith('/api/notifications/devices', {
      token: 'ExponentPushToken[abc]',
      platform: 'ios',
    });
  });

  test('askAiCopilot posts to /api/ai/chat and unwraps reply', async () => {
    mockClient.post.mockResolvedValueOnce({
      data: {
        status: 'success',
        message: 'OK',
        data: { reply: 'Everything looks healthy.', provider: 'openai', model: 'gpt-4o', configured: true },
      },
    });

    await expect(MobileApi.askAiCopilot(baseUrl, token, 'Check status')).resolves.toBe(
      'Everything looks healthy.'
    );
    expect(mockClient.post).toHaveBeenLastCalledWith('/api/ai/chat', {
      messages: [{ role: 'user', content: 'Check status' }],
      mode: 'agent',
      currentPath: '/mobile',
    });

    // Fallback when reply is missing
    mockClient.post.mockResolvedValueOnce({
      data: { status: 'success', message: 'OK', data: {} },
    });
    await expect(MobileApi.askAiCopilot(baseUrl, token, 'Hi')).resolves.toBe(
      'No response returned from Codedock Copilot.'
    );
  });
});
