import { useServiceRuntime } from '#/hooks/use-apps';
import { RuntimeStatus } from './runtime-status';
import type { ServiceRuntime } from './runtime-types';
import { ServiceMetricsPage } from './service-metrics';
export function RuntimeMetrics({ serviceId }: { serviceId: string }) {
  const runtime = useServiceRuntime<ServiceRuntime>(serviceId);
  if (runtime.error) return <p role="alert">{runtime.error.message}</p>;
  if (!runtime.data) return <p role="status">Loading deployment destination?</p>;
  return runtime.data.data.target.kind !== 'docker' ? (
    <RuntimeStatus serviceId={serviceId} />
  ) : (
    <ServiceMetricsPage serviceId={serviceId} />
  );
}
