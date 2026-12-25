import { FeatureCell } from '#/components/design/feature-cell';
import { FeatureGrid } from '#/components/design/feature-grid';
import { SectionHeading } from '#/components/design/section-heading';
import { productLinks } from '#/lib/product-links';
import { MonitoringWindow } from './monitoring-window';
import { TerminalWindow } from './terminal-window';

export function ControlPlaneSection() {
  return (
    <section className="mx-auto max-w-[1392px] px-4 py-18 md:px-6 md:py-32">
      <SectionHeading
        title="One control plane for your stack."
        detail="Applications, databases and servers together."
      />
      <div className="mt-11 md:mt-20">
        <FeatureGrid className="lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
          <FeatureCell
            title="Observability."
            detail="Streaming logs, container metrics and HTTP traffic for every service you deploy."
            href="/features/monitoring"
            size="large"
          >
            <MonitoringWindow />
          </FeatureCell>
          <FeatureCell
            title="Command line."
            bleeds
            detail="Deploy from your terminal or any CI pipeline."
            href={productLinks.docs}
            size="large"
          >
            <TerminalWindow />
          </FeatureCell>
        </FeatureGrid>
      </div>
    </section>
  );
}
