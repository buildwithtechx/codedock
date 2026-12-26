import { ProxyErrorPageSettings } from './proxy-error-page-settings';
import { RoutingFlowCard } from './routing-flow-card';
import { ServerGeneralSettings } from './server-general-settings';

export function ServerSettingsTab() {
  return (
    <div className="space-y-6">
      <RoutingFlowCard />
      <ServerGeneralSettings />
      <ProxyErrorPageSettings />
    </div>
  );
}
