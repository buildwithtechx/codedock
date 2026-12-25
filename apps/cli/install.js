import { execFileSync } from 'node:child_process';
import { createWriteStream, promises as fs } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { pipeline } from 'node:stream/promises';
import { fileURLToPath, pathToFileURL } from 'node:url';
import {
  artifactName,
  checksumsUrl,
  downloadUrl,
  mapPlatform,
  parseChecksums,
  releaseBaseUrl,
  sha256File,
} from './lib.js';

const root = dirname(fileURLToPath(import.meta.url));
const binDir = join(root, 'bin');

export async function install() {
  if (process.env.CODEDOCK_SKIP_POSTINSTALL === '1') {
    console.log('codedock: skipping binary download (CODEDOCK_SKIP_POSTINSTALL=1)');
    return;
  }

  const { version } = JSON.parse(await fs.readFile(join(root, 'package.json'), 'utf8'));
  const { os, arch, binary } = mapPlatform(process.platform, process.arch);
  const artifact = artifactName(os, arch);
  const baseUrl = releaseBaseUrl();
  const url = downloadUrl(version, os, arch, baseUrl);
  const allowUnverified = process.env.CODEDOCK_ALLOW_UNVERIFIED === '1';

  let expectedDigest = null;
  if (allowUnverified) {
    console.warn('codedock: WARNING: skipping checksum verification (CODEDOCK_ALLOW_UNVERIFIED=1)');
  } else {
    const sumUrl = checksumsUrl(version, baseUrl);
    console.log(`codedock: downloading ${sumUrl}`);
    const sumResponse = await fetch(sumUrl, { redirect: 'follow' });
    if (!sumResponse.ok) {
      throw new Error(`checksum download failed with status ${sumResponse.status}`);
    }
    const checksumsText = await sumResponse.text();
    expectedDigest = parseChecksums(checksumsText, artifact);
    if (!expectedDigest) {
      throw new Error(`missing checksum entry for ${artifact}`);
    }
  }

  console.log(`codedock: downloading ${url}`);
  const tmpDir = await fs.mkdtemp(join(tmpdir(), 'codedock-install-'));
  const archive = join(tmpDir, artifact);
  try {
    const response = await fetch(url, { redirect: 'follow' });
    if (!response.ok || !response.body) {
      throw new Error(`download failed with status ${response.status}`);
    }
    await pipeline(response.body, createWriteStream(archive));

    if (expectedDigest !== null) {
      const actualDigest = await sha256File(archive);
      if (actualDigest !== expectedDigest) {
        await fs.unlink(archive);
        throw new Error(
          `checksum mismatch for ${artifact}: expected ${expectedDigest}, got ${actualDigest}`
        );
      }
      console.log(`codedock: verified sha256 checksum for ${artifact}`);
    }

    await fs.mkdir(binDir, { recursive: true });
    execFileSync('tar', ['-xzf', archive, '-C', binDir], { stdio: 'inherit' });
    if (os !== 'windows') {
      await fs.chmod(join(binDir, binary), 0o755);
    }
    console.log(`codedock: installed ${binary} ${version} (${os}/${arch})`);
  } finally {
    await fs.rm(tmpDir, { recursive: true, force: true });
  }
}

const isEntrypoint =
  process.argv[1] && pathToFileURL(resolve(process.argv[1])).href === import.meta.url;

if (isEntrypoint) {
  try {
    await install();
  } catch (error) {
    console.warn(`codedock: WARNING: binary download failed (${error.message}).`);
    console.warn('codedock: the CLI will not run until a binary is installed.');
    console.warn(
      'codedock: check your network, then reinstall, or install from https://github.com/buildwithtechx/codedock/releases'
    );
  }
}
