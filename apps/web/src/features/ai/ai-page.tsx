import { FeatureGrid } from '#/components/design/feature-grid';
import { HeroActions } from '#/components/design/hero-actions';
import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';
import { PointList } from '#/components/design/point-list';
import { StepTimeline } from '#/components/design/step-timeline';
import { featureContent } from '#/features/content/feature-content';
import { DiagnosisWindow } from './diagnosis-window';
import { ServiceTopology } from './service-topology';

const content = featureContent['ai-deployment'];
const [inference, retrieval, diagnosis] = content.sections;
const headingStyles = 'text-balance font-[590] text-2xl text-snow leading-8 tracking-[-0.2px]';

export function AiPage() {
  return (
    <Page>
      <PageHero align="center" title={content.title} description={content.description}>
        <HeroActions content={content} />
      </PageHero>
      <FeatureGrid className="lg:grid-cols-2">
        <div className="bg-night lg:col-span-2">
          <ServiceTopology />
        </div>
        {[inference, retrieval].map(({ title, body, points }) => (
          <section key={title} className="bg-night p-6 md:p-8">
            <h2 className={headingStyles}>{title}</h2>
            <p className="text-fog mt-3 text-[15px] leading-6">{body}</p>
            <PointList points={points} />
          </section>
        ))}
      </FeatureGrid>
      <section className="grid items-center gap-x-20 gap-y-10 px-2 py-24 md:px-8 md:pt-36 md:pb-16 lg:grid-cols-[1fr_1.25fr]">
        <div>
          <h2 className={headingStyles}>{diagnosis.title}</h2>
          <p className="text-fog mt-3 text-[15px] leading-6">{diagnosis.body}</p>
          <PointList points={diagnosis.points} />
        </div>
        <DiagnosisWindow />
      </section>
      <StepTimeline title="Your first AI service" steps={content.steps} />
    </Page>
  );
}
