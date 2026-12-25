import * as assert from 'node:assert';
import * as fs from 'node:fs';
import * as path from 'node:path';
import * as vscode from 'vscode';

interface ExtensionManifest {
  publisher: string;
  name: string;
  contributes: {
    commands: Array<{ command: string }>;
    views: Record<string, Array<{ id: string }>>;
  };
}

suite('Extension Test Suite', () => {
  const packageJsonPath = path.resolve(__dirname, '../../package.json');
  const manifest = JSON.parse(fs.readFileSync(packageJsonPath, 'utf8')) as ExtensionManifest;
  const extensionId = `${manifest.publisher}.${manifest.name}`;

  test('Extension activates cleanly', async () => {
    const ext = vscode.extensions.getExtension(extensionId);
    assert.ok(ext, `Extension ${extensionId} should be discoverable`);
    await ext.activate();
    assert.strictEqual(ext.isActive, true, `Extension ${extensionId} should be active`);
  });

  test('All contributed commands are registered', async () => {
    const ext = vscode.extensions.getExtension(extensionId);
    assert.ok(ext, `Extension ${extensionId} should be discoverable`);
    if (!ext.isActive) {
      await ext.activate();
    }

    const registeredCommands = new Set(await vscode.commands.getCommands(true));
    for (const cmd of manifest.contributes.commands) {
      assert.ok(
        registeredCommands.has(cmd.command),
        `Expected command "${cmd.command}" to be registered`
      );
    }
  });

  test('Expected sidebar views are declared in package.json', () => {
    const sidebarViews = (manifest.contributes.views['codedock-sidebar'] || []).map((v) => v.id);
    assert.deepStrictEqual(sidebarViews, [
      'codedock.views.workloads',
      'codedock.views.servers',
      'codedock.views.deployments',
    ]);
  });
});
