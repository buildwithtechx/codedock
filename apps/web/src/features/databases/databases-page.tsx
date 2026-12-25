import { HeroActions } from '#/components/design/hero-actions';
import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';
import { StepTimeline } from '#/components/design/step-timeline';
import { featureContent } from '#/features/content/feature-content';
import { EnginePicker } from './engine-picker';
import { QueryWindow } from './query-window';
import { RecordTable } from './record-table';

const content = featureContent.databases;

export function DatabasesPage() {
  return (
    <Page>
      <div className="grid grid-cols-1 items-center gap-x-10 lg:grid-cols-[1fr_1.15fr] lg:py-14">
        <PageHero title={content.title} description={content.description}>
          <HeroActions content={content} />
        </PageHero>
        <QueryWindow />
      </div>
      <EnginePicker />
      <RecordTable sections={content.sections} />
      <StepTimeline title="Your first database" steps={content.steps} />
    </Page>
  );
}
