#!/usr/bin/env node
import { spawnSync } from 'node:child_process';
import { existsSync } from 'node:fs';
import { constants as osConstants } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { mapPlatform } from '../lib.js';

const root = dirname(dirname(fileURLToPath(import.meta.url)));
const binDir = join(root, 'bin');

function fail(message) {
  console.error(`codedock: ${message}`);
  process.exit(1);
}

let binary;
if (process.env.CODEDOCK_BINARY_PATH) {
  binary = resolve(process.env.CODEDOCK_BINARY_PATH);
  if (!existsSync(binary)) {
    fail(`CODEDOCK_BINARY_PATH does not exist: ${binary}`);
  }
} else {
  try {
    binary = join(binDir, mapPlatform(process.platform, process.arch).binary);
  } catch {
    fail(`unsupported platform ${process.platform}/${process.arch}`);
  }
  if (!existsSync(binary)) {
    fail(
      'binary is missing (postinstall download did not run or failed). ' +
        'Reinstall with network access, or download a release from https://github.com/buildwithtechx/codedock/releases'
    );
  }
}

const result = spawnSync(binary, process.argv.slice(2), { stdio: 'inherit' });
if (result.error) {
  fail(`failed to execute ${binary}: ${result.error.message}`);
}
if (result.signal) {
  const signalNumber = osConstants.signals[result.signal];
  process.exit(signalNumber ? 128 + signalNumber : 1);
}
process.exit(result.status ?? 1);
