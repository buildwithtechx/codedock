import { HeroActions } from '#/components/design/hero-actions';
import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';
import { PointList } from '#/components/design/point-list';
import { ProgressChecklist } from '#/components/design/progress-checklist';
import { Reveal } from '#/components/design/reveal';
import { solutionContent } from '#/features/content/solution-content';
import { ProjectBoard } from './project-board';

const content = solutionContent.agencies;
const handover = content.steps.map((name) => ({ name }));

export function AgenciesPage() {
  return (
    <Page>
      <PageHero title={content.title} description={content.description}>
        <HeroActions content={content} />
      </PageHero>
      <ProjectBoard />
      <div className="grid gap-x-24 px-2 py-20 md:px-8 md:py-36 lg:grid-cols-[1fr_1.2fr]">
        <div className="lg:sticky lg:top-32 lg:self-start">
          <h2 className="text-snow mb-8 max-w-[380px] text-[26px] leading-8 font-[590] tracking-[-0.3px] text-balance md:text-[32px] md:leading-10">
            From first project <span className="text-fog">to final handover.</span>
          </h2>
          <ProgressChecklist title="Handover" items={handover} />
        </div>
        <div className="mt-16 lg:mt-0">
          {content.sections.map(({ title, body, points }) => (
            <Reveal key={title} className="mb-16 last:mb-0 md:mb-24">
              <h3 className="text-snow text-[22px] leading-7 font-[510] text-balance">{title}</h3>
              <p className="text-fog mt-3 text-[17px] leading-7">{body}</p>
              <PointList points={points} />
            </Reveal>
          ))}
        </div>
      </div>
    </Page>
  );
}
