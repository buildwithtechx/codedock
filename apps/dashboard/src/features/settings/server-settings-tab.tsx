import { ProxyErrorPageSettings } from './proxy-error-page-settings';
import { ServerGeneralSettings } from './server-general-settings';

export function ServerSettingsTab() {
  return (
    <div className="space-y-6">
      <ServerGeneralSettings />
      <ProxyErrorPageSettings />
    </div>
  );
}
