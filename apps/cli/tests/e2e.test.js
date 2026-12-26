import assert from 'node:assert/strict';
import { execFileSync, spawn } from 'node:child_process';
import { existsSync, promises as fs } from 'node:fs';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { artifactName, mapPlatform, releaseTag, sha256File } from '../lib.js';

const testsDir = dirname(fileURLToPath(import.meta.url));
const cliRoot = dirname(testsDir);
const wrapperBin = join(cliRoot, 'bin', 'codedock.js');

function runNode(args, options = {}) {
  return new Promise((resolve, reject) => {
    const child = spawn(process.execPath, args, {
      ...options,
      stdio: ['ignore', 'pipe', 'pipe'],
    });
    let stdout = '';
    let stderr = '';
    child.stdout.setEncoding('utf8');
    child.stderr.setEncoding('utf8');
    child.stdout.on('data', (chunk) => {
      stdout += chunk;
    });
    child.stderr.on('data', (chunk) => {
      stderr += chunk;
    });
    child.on('error', reject);
    child.on('close', (status, signal) => {
      resolve({ status, signal, stdout, stderr });
    });
  });
}

async function createTempDir(t, prefix) {
  const dir = await fs.mkdtemp(join(tmpdir(), prefix));
  t.after(async () => {
    await fs.rm(dir, { recursive: true, force: true });
  });
  return dir;
}

async function createIsolatedCliPackage(t) {
  const dir = await createTempDir(t, 'codedock-e2e-pkg-');
  await fs.copyFile(join(cliRoot, 'package.json'), join(dir, 'package.json'));
  await fs.copyFile(join(cliRoot, 'lib.js'), join(dir, 'lib.js'));
  await fs.copyFile(join(cliRoot, 'install.js'), join(dir, 'install.js'));
  return dir;
}

async function buildMockRelease(t, version, binaryContent) {
  const { os, arch, binary } = mapPlatform(process.platform, process.arch);
  const artifact = artifactName(os, arch);
  const staging = await createTempDir(t, 'codedock-e2e-release-');
  const binPath = join(staging, binary);
  await fs.writeFile(binPath, binaryContent);
  await fs.chmod(binPath, 0o755);

  const archivePath = join(staging, artifact);
  execFileSync('tar', ['-czf', archivePath, '-C', staging, binary]);
  const archiveBytes = await fs.readFile(archivePath);
  const digest = await sha256File(archivePath);
  const tag = releaseTag(version);
  return { os, arch, binary, artifact, tag, archiveBytes, digest };
}

async function startReleaseServer(t, routes) {
  const server = createServer((req, res) => {
    const handler = routes[req.url];
    if (!handler) {
      res.writeHead(404);
      res.end('not found');
      return;
    }
    handler(res);
  });
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  t.after(() => new Promise((resolve) => server.close(resolve)));
  const address = server.address();
  return `http://127.0.0.1:${address.port}`;
}

test('wrapper forwards stdout, args, and exit codes via CODEDOCK_BINARY_PATH', { skip: process.platform === 'win32' }, async (t) => {
  const dir = await createTempDir(t, 'codedock-e2e-bin-');
  const fakeBin = join(dir, 'fake-codedock');
  await fs.writeFile(
    fakeBin,
    '#!/bin/sh\necho "args:$@"\nif [ "$1" = "fail" ]; then exit 42; fi\n'
  );
  await fs.chmod(fakeBin, 0o755);

  const ok = await runNode([wrapperBin, 'status', '--json'], {
    env: { ...process.env, CODEDOCK_BINARY_PATH: fakeBin },
  });
  assert.equal(ok.status, 0);
  assert.equal(ok.stdout.trim(), 'args:status --json');

  const fail = await runNode([wrapperBin, 'fail'], {
    env: { ...process.env, CODEDOCK_BINARY_PATH: fakeBin },
  });
  assert.equal(fail.status, 42);
  assert.equal(fail.stdout.trim(), 'args:fail');
});

test('wrapper fails loudly when CODEDOCK_BINARY_PATH does not exist', async (t) => {
  const dir = await createTempDir(t, 'codedock-e2e-missing-');
  const missingPath = join(dir, 'does-not-exist');
  const result = await runNode([wrapperBin], {
    env: { ...process.env, CODEDOCK_BINARY_PATH: missingPath },
  });
  assert.equal(result.status, 1);
  assert.match(result.stderr, /CODEDOCK_BINARY_PATH does not exist/);
});

test('install verifies sha256 checksum, extracts binary, sets +x, and executes cleanly', { skip: process.platform === 'win32' }, async (t) => {
  const pkgDir = await createIsolatedCliPackage(t);
  const { version } = JSON.parse(await fs.readFile(join(pkgDir, 'package.json'), 'utf8'));
  const release = await buildMockRelease(t, version, '#!/bin/sh\necho "mock-cli:$@"\n');
  const checksumsBody = `${release.digest}  ${release.artifact}\n`;

  const baseUrl = await startReleaseServer(t, {
    [`/${release.tag}/checksums.txt`]: (res) => {
      res.writeHead(200, { 'content-type': 'text/plain' });
      res.end(checksumsBody);
    },
    [`/${release.tag}/${release.artifact}`]: (res) => {
      res.writeHead(200, { 'content-type': 'application/gzip' });
      res.end(release.archiveBytes);
    },
  });

  const installResult = await runNode([join(pkgDir, 'install.js')], {
    cwd: pkgDir,
    env: {
      ...process.env,
      CODEDOCK_RELEASE_BASE_URL: baseUrl,
      CODEDOCK_SKIP_POSTINSTALL: '',
      CODEDOCK_ALLOW_UNVERIFIED: '',
    },
  });
  assert.equal(installResult.status, 0);
  assert.match(installResult.stdout, /verified sha256 checksum/);
  assert.match(installResult.stdout, new RegExp(`installed ${release.binary}`));

  const installedBin = join(pkgDir, 'bin', release.binary);
  assert.equal(existsSync(installedBin), true);
  if (release.os !== 'windows') {
    const stat = await fs.stat(installedBin);
    assert.ok((stat.mode & 0o111) !== 0, 'installed binary must be executable');
  }

  const runResult = await runNode([wrapperBin, 'version'], {
    env: { ...process.env, CODEDOCK_BINARY_PATH: installedBin },
  });
  assert.equal(runResult.status, 0);
  assert.equal(runResult.stdout.trim(), 'mock-cli:version');
});

test('install refuses to extract binary when checksum does not match', { skip: process.platform === 'win32' }, async (t) => {
  const pkgDir = await createIsolatedCliPackage(t);
  const { version } = JSON.parse(await fs.readFile(join(pkgDir, 'package.json'), 'utf8'));
  const release = await buildMockRelease(t, version, '#!/bin/sh\necho "tampered"\n');
  const badDigest = '0'.repeat(64);

  const baseUrl = await startReleaseServer(t, {
    [`/${release.tag}/checksums.txt`]: (res) => {
      res.writeHead(200, { 'content-type': 'text/plain' });
      res.end(`${badDigest}  ${release.artifact}\n`);
    },
    [`/${release.tag}/${release.artifact}`]: (res) => {
      res.writeHead(200, { 'content-type': 'application/gzip' });
      res.end(release.archiveBytes);
    },
  });

  const installResult = await runNode([join(pkgDir, 'install.js')], {
    cwd: pkgDir,
    env: {
      ...process.env,
      CODEDOCK_RELEASE_BASE_URL: baseUrl,
      CODEDOCK_SKIP_POSTINSTALL: '',
      CODEDOCK_ALLOW_UNVERIFIED: '',
    },
  });
  assert.match(installResult.stderr, /checksum mismatch/);
  assert.equal(existsSync(join(pkgDir, 'bin', release.binary)), false);
});

test('install refuses to extract binary when checksum entry is missing', { skip: process.platform === 'win32' }, async (t) => {
  const pkgDir = await createIsolatedCliPackage(t);
  const { version } = JSON.parse(await fs.readFile(join(pkgDir, 'package.json'), 'utf8'));
  const release = await buildMockRelease(t, version, '#!/bin/sh\necho "unlisted"\n');
  let archiveRequested = false;

  const baseUrl = await startReleaseServer(t, {
    [`/${release.tag}/checksums.txt`]: (res) => {
      res.writeHead(200, { 'content-type': 'text/plain' });
      res.end(`${'a'.repeat(64)}  codedock_other_arch.tar.gz\n`);
    },
    [`/${release.tag}/${release.artifact}`]: (res) => {
      archiveRequested = true;
      res.writeHead(200, { 'content-type': 'application/gzip' });
      res.end(release.archiveBytes);
    },
  });

  const installResult = await runNode([join(pkgDir, 'install.js')], {
    cwd: pkgDir,
    env: {
      ...process.env,
      CODEDOCK_RELEASE_BASE_URL: baseUrl,
      CODEDOCK_SKIP_POSTINSTALL: '',
      CODEDOCK_ALLOW_UNVERIFIED: '',
    },
  });
  assert.match(installResult.stderr, /missing checksum entry/);
  assert.equal(archiveRequested, false);
  assert.equal(existsSync(join(pkgDir, 'bin', release.binary)), false);
});
