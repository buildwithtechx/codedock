import { createHash } from 'node:crypto';
import { createReadStream } from 'node:fs';

const DEFAULT_RELEASE_BASE_URL = 'https://github.com/buildwithtechx/codedock/releases/download';

export function mapPlatform(platform, arch) {
  const os = { darwin: 'darwin', linux: 'linux', win32: 'windows' }[platform];
  const cpu = { x64: 'amd64', arm64: 'arm64' }[arch];
  if (!os || !cpu) {
    throw new Error(`Unsupported platform: ${platform}/${arch}`);
  }
  return { os, arch: cpu, binary: os === 'windows' ? 'codedock.exe' : 'codedock' };
}

export function artifactName(os, arch) {
  return `codedock_${os}_${arch}.tar.gz`;
}

export function releaseTag(version) {
  return `v${version}`;
}

export function releaseBaseUrl() {
  return (process.env.CODEDOCK_RELEASE_BASE_URL || DEFAULT_RELEASE_BASE_URL).replace(/\/+$/, '');
}

export function downloadUrl(version, os, arch, baseUrl) {
  const base = (baseUrl ?? releaseBaseUrl()).replace(/\/+$/, '');
  return `${base}/${releaseTag(version)}/${artifactName(os, arch)}`;
}

export function checksumsUrl(version, baseUrl) {
  const base = (baseUrl ?? releaseBaseUrl()).replace(/\/+$/, '');
  return `${base}/${releaseTag(version)}/checksums.txt`;
}

export function parseChecksums(text, targetArtifact) {
  for (const rawLine of text.split(/\r?\n/)) {
    const line = rawLine.trim();
    if (!line || line.startsWith('#')) {
      continue;
    }
    const match = /^([0-9a-fA-F]{64})\s+\*?(.+)$/.exec(line);
    if (!match) {
      continue;
    }
    const [, digest, filename] = match;
    if (filename.trim() === targetArtifact) {
      return digest.toLowerCase();
    }
  }
  return null;
}

export async function sha256File(filePath) {
  const hash = createHash('sha256');
  for await (const chunk of createReadStream(filePath)) {
    hash.update(chunk);
  }
  return hash.digest('hex');
}
