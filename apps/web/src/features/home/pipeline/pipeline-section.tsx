import { FeatureCell } from '#/components/design/feature-cell';
import { FeatureGrid } from '#/components/design/feature-grid';
import { SectionHeading } from '#/components/design/section-heading';
import { PipelineFlow } from './pipeline-flow';
import { ProjectTree } from './project-tree';
import { ReleaseDeck } from './release-deck';
import { TemplateKeys } from './template-keys';

export function PipelineSection() {
  return (
    <section className="mx-auto max-w-[1392px] px-4 py-18 md:px-6 md:py-32">
      <SectionHeading
        title="From commit to production."
        detail="One pipeline for build, release and TLS."
      />
      <PipelineFlow />
      <FeatureGrid className="lg:grid-cols-3">
        <FeatureCell
          title="Templates."
          bleeds
          detail="Deploy open-source software with secrets preconfigured."
          href="/templates"
        >
          <TemplateKeys />
        </FeatureCell>
        <FeatureCell
          title="Rollbacks."
          detail="Restore the exact image from a previous release."
          href="/features/application-deployment"
        >
          <ReleaseDeck />
        </FeatureCell>
        <FeatureCell
          title="Projects, environments, services."
          detail="A clear structure for everything you run."
        >
          <ProjectTree />
        </FeatureCell>
      </FeatureGrid>
    </section>
  );
}
