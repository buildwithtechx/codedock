import { HeroActions } from '#/components/design/hero-actions';
import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';
import { ProgressChecklist } from '#/components/design/progress-checklist';
import { Reveal } from '#/components/design/reveal';
import { StepTimeline } from '#/components/design/step-timeline';
import { InstallCommand } from '#/components/install-command';
import { solutionContent } from '#/features/content/solution-content';
import { ServerLayers } from './server-layers';

const content = solutionContent['self-hosted'];
const installation = [
  { name: 'Check the host', detail: 'Linux' },
  { name: 'Prepare Docker', detail: 'runtime' },
  { name: 'Generate private secrets', detail: 'local' },
  { name: 'Start the control plane', detail: 'port 8080' },
];

export function SelfHostedPage() {
  return (
    <Page>
      <div className="grid grid-cols-1 items-center gap-x-16 lg:grid-cols-[1.15fr_1fr] lg:py-14">
        <PageHero title={content.title} description={content.description}>
          <HeroActions content={content} />
        </PageHero>
        <Reveal delay={250} className="md:px-8 lg:px-0">
          <InstallCommand source="recipe_detail" />
          <div aria-hidden="true" className="mt-3 max-w-xl">
            <ProgressChecklist title="Codedock installer" items={installation} />
          </div>
        </Reveal>
      </div>
      <ServerLayers sections={content.sections} />
      <StepTimeline title="Your first server" steps={content.steps} />
    </Page>
  );
}
