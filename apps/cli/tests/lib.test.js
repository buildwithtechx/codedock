import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { promises as fs } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import {
  artifactName,
  checksumsUrl,
  downloadUrl,
  mapPlatform,
  parseChecksums,
  releaseBaseUrl,
  releaseTag,
  sha256File,
} from '../lib.js';

test('maps node platforms to release artifacts', () => {
  assert.deepEqual(mapPlatform('darwin', 'arm64'), {
    os: 'darwin',
    arch: 'arm64',
    binary: 'codedock',
  });
  assert.deepEqual(mapPlatform('linux', 'x64'), { os: 'linux', arch: 'amd64', binary: 'codedock' });
  assert.deepEqual(mapPlatform('win32', 'x64'), {
    os: 'windows',
    arch: 'amd64',
    binary: 'codedock.exe',
  });
});

test('rejects unsupported platforms', () => {
  assert.throws(() => mapPlatform('freebsd', 'x64'), /Unsupported platform/);
  assert.throws(() => mapPlatform('linux', 'mips'), /Unsupported platform/);
});

test('builds artifact names and download urls', () => {
  assert.equal(artifactName('linux', 'amd64'), 'codedock_linux_amd64.tar.gz');
  assert.equal(releaseTag('0.1.0'), 'v0.1.0');
  assert.equal(
    downloadUrl('0.1.0', 'darwin', 'arm64'),
    'https://github.com/buildwithtechx/codedock/releases/download/v0.1.0/codedock_darwin_arm64.tar.gz'
  );
  assert.equal(
    downloadUrl('0.1.0', 'linux', 'amd64', 'https://mirror.example.com/releases///'),
    'https://mirror.example.com/releases/v0.1.0/codedock_linux_amd64.tar.gz'
  );
});

test('resolves release base url from env and builds checksums url', (t) => {
  const previous = process.env.CODEDOCK_RELEASE_BASE_URL;
  t.after(() => {
    if (previous === undefined) {
      delete process.env.CODEDOCK_RELEASE_BASE_URL;
    } else {
      process.env.CODEDOCK_RELEASE_BASE_URL = previous;
    }
  });

  delete process.env.CODEDOCK_RELEASE_BASE_URL;
  assert.equal(releaseBaseUrl(), 'https://github.com/buildwithtechx/codedock/releases/download');
  assert.equal(
    checksumsUrl('0.1.0'),
    'https://github.com/buildwithtechx/codedock/releases/download/v0.1.0/checksums.txt'
  );

  process.env.CODEDOCK_RELEASE_BASE_URL = 'http://127.0.0.1:8080/dl///';
  assert.equal(releaseBaseUrl(), 'http://127.0.0.1:8080/dl');
  assert.equal(checksumsUrl('0.1.0'), 'http://127.0.0.1:8080/dl/v0.1.0/checksums.txt');
  assert.equal(
    checksumsUrl('0.1.0', 'https://custom.example.com/r/'),
    'https://custom.example.com/r/v0.1.0/checksums.txt'
  );
});

test('parses sha256sum formatted checksum files', () => {
  const hashA = 'A'.repeat(64);
  const hashB = 'b'.repeat(64);
  const text = [
    '# generated checksums',
    `${hashA}  codedock_linux_amd64.tar.gz`,
    `${hashB} *codedock_darwin_arm64.tar.gz`,
    'not-a-valid-line',
    `${'c'.repeat(63)}  codedock_short.tar.gz`,
    `${'g'.repeat(64)}  codedock_nonhex.tar.gz`,
    '',
  ].join('\r\n');

  assert.equal(parseChecksums(text, 'codedock_linux_amd64.tar.gz'), 'a'.repeat(64));
  assert.equal(parseChecksums(text, 'codedock_darwin_arm64.tar.gz'), hashB);
  assert.equal(parseChecksums(text, 'codedock_windows_amd64.tar.gz'), null);
  assert.equal(parseChecksums(text, 'codedock_short.tar.gz'), null);
  assert.equal(parseChecksums(text, 'codedock_nonhex.tar.gz'), null);
});

test('computes sha256 digest of a file', async (t) => {
  const dir = await fs.mkdtemp(join(tmpdir(), 'codedock-lib-test-'));
  t.after(async () => {
    await fs.rm(dir, { recursive: true, force: true });
  });

  const payload = Buffer.from('codedock checksum payload\n');
  const filePath = join(dir, 'sample.bin');
  await fs.writeFile(filePath, payload);

  const expected = createHash('sha256').update(payload).digest('hex');
  assert.equal(await sha256File(filePath), expected);
});
