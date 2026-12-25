import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const { listenMock } = vi.hoisted(() => ({
  listenMock: vi.fn(),
}));

vi.mock('@tauri-apps/api/event', () => ({
  listen: listenMock,
}));

import { DESKTOP_APP_ID } from '../src/index';
import {
  onSidecarStatus,
  SIDECAR_STATUS_EVENT,
  type SidecarStatus,
} from '../src/sidecar-client';
import {
  onUpdateStatus,
  UPDATE_STATUS_EVENT,
  type UpdateProgress,
} from '../src/update-client';

const e2eUrl = process.env.CODEDOCK_E2E_URL?.trim().replace(/\/+$/, '');

describe('desktop config contract', () => {
  it('matches the Tauri identifier and has no legacy v1 updater flags', () => {
    const confPath = resolve(import.meta.dirname, '../src-tauri/tauri.conf.json');
    const conf = JSON.parse(readFileSync(confPath, 'utf8')) as {
      identifier: string;
      plugins?: { updater?: Record<string, unknown>; store?: Record<string, unknown> };
    };

    expect(DESKTOP_APP_ID).toBe(conf.identifier);
    expect(conf.plugins?.updater?.active).toBeUndefined();
    expect(conf.plugins?.store).toBeUndefined();
  });
});

describe('tauri event listeners', () => {
  beforeEach(() => {
    listenMock.mockReset();
  });

  it('subscribes to sidecar status events and unwraps payloads', async () => {
    const unlisten = vi.fn();
    let captured: ((event: { payload: SidecarStatus }) => void) | undefined;
    listenMock.mockImplementation(async (_event: string, cb: typeof captured) => {
      captured = cb;
      return unlisten;
    });

    const handler = vi.fn();
    const stop = await onSidecarStatus(handler);
    const payload: SidecarStatus = {
      running: true,
      healthy: true,
      restarts: 0,
      pid: 1001,
      lastError: null,
      port: 8080,
    };

    captured?.({ payload });
    expect(listenMock).toHaveBeenCalledWith(SIDECAR_STATUS_EVENT, expect.any(Function));
    expect(handler).toHaveBeenCalledWith(payload);

    stop();
    expect(unlisten).toHaveBeenCalledOnce();
  });

  it('subscribes to update status events including null ready progress fields', async () => {
    const unlisten = vi.fn();
    let captured: ((event: { payload: UpdateProgress }) => void) | undefined;
    listenMock.mockImplementation(async (_event: string, cb: typeof captured) => {
      captured = cb;
      return unlisten;
    });

    const handler = vi.fn();
    const stop = await onUpdateStatus(handler);
    const ready: UpdateProgress = { state: 'ready', chunk: null, total: null };

    captured?.({ payload: ready });
    expect(listenMock).toHaveBeenCalledWith(UPDATE_STATUS_EVENT, expect.any(Function));
    expect(handler).toHaveBeenCalledWith(ready);

    stop();
    expect(unlisten).toHaveBeenCalledOnce();
  });
});

describe.skipIf(!e2eUrl)('live daemon health E2E', () => {
  it('reaches GET /healthz and receives ok status', async () => {
    const response = await fetch(`${e2eUrl}/healthz`, {
      signal: AbortSignal.timeout(5000),
    });

    expect(response.status).toBe(200);
    const body = (await response.json()) as { status?: string };
    expect(body.status).toBe('ok');
  });
});
