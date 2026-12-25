import { HeroActions } from '#/components/design/hero-actions';
import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';
import { StepTimeline } from '#/components/design/step-timeline';
import { solutionContent } from '#/features/content/solution-content';
import { CapabilityTabs } from './capability-tabs';
import { ServerInventory } from './server-inventory';

const content = solutionContent.enterprise;

export function FleetPage() {
  return (
    <Page>
      <PageHero title={content.title} description={content.description}>
        <HeroActions content={content} />
      </PageHero>
      <ServerInventory />
      <CapabilityTabs sections={content.sections} />
      <StepTimeline title="Your first rollout" steps={content.steps} />
    </Page>
  );
}
