import { HeroActions } from '#/components/design/hero-actions';
import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';
import { StepTimeline } from '#/components/design/step-timeline';
import { featureContent } from '#/features/content/feature-content';
import { DeploymentWindow } from './deployment-window';
import { Journey } from './journey';

const content = featureContent['application-deployment'];

export function DeploymentPage() {
  return (
    <Page>
      <PageHero title={content.title} description={content.description}>
        <HeroActions content={content} />
      </PageHero>
      <DeploymentWindow />
      <Journey sections={content.sections} />
      <StepTimeline title="Your first deployment" steps={content.steps} />
    </Page>
  );
}
