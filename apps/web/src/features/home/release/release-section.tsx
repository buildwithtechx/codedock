import { FeatureCell } from '#/components/design/feature-cell';
import { FeatureGrid } from '#/components/design/feature-grid';
import { SectionHeading } from '#/components/design/section-heading';
import { CutoverWindow } from './cutover-window';
import { PreviewWindow } from './preview-window';

export function ReleaseSection() {
  return (
    <section className="mx-auto max-w-[1392px] px-4 py-18 md:px-6 md:py-32">
      <SectionHeading
        title="Release with confidence."
        detail="Verify every change before it goes live."
      />
      <div className="mt-11 md:mt-20">
        <FeatureGrid className="lg:grid-cols-2">
          <FeatureCell
            title="Preview environments."
            detail="Every pull request deploys to its own ephemeral environment and URL."
            href="/features/application-deployment"
            size="medium"
          >
            <PreviewWindow />
          </FeatureCell>
          <FeatureCell
            title="Zero-downtime releases."
            detail="Traffic moves only after the new container passes its health checks."
            href="/features/application-deployment"
            size="medium"
          >
            <CutoverWindow />
          </FeatureCell>
        </FeatureGrid>
      </div>
    </section>
  );
}
