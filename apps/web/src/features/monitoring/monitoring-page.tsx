import { HeroActions } from '#/components/design/hero-actions';
import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';
import { Reveal } from '#/components/design/reveal';
import { featureContent } from '#/features/content/feature-content';
import { MonitoringWindow } from '../home/control-plane/monitoring-window';
import { FailureWindow } from './failure-window';
import { NotificationFeed } from './notification-feed';
import { ResourceTable } from './resource-table';
import { SignalSection } from './signal-section';

const content = featureContent.monitoring;
const visuals = [FailureWindow, ResourceTable, NotificationFeed];

export function MonitoringPage() {
  return (
    <Page>
      <PageHero align="center" title={content.title} description={content.description}>
        <HeroActions content={content} />
      </PageHero>
      <Reveal delay={250}>
        <div
          aria-hidden="true"
          className="relative mx-auto h-[500px] max-w-[884px] overflow-hidden md:h-[520px] md:[&>*]:left-10"
        >
          <MonitoringWindow />
        </div>
      </Reveal>
      <div className="space-y-24 py-16 md:space-y-36 md:py-28">
        {content.sections.map((section, index) => {
          const Visual = visuals[index];
          return (
            <SignalSection key={section.title} section={section} flipped={index % 2 === 1}>
              <Visual />
            </SignalSection>
          );
        })}
      </div>
    </Page>
  );
}
