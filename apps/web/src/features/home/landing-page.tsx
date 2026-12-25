import { ClosingSection } from '#/components/design/closing-section';
import { PricingSection } from './closing/pricing-section';
import { ControlPlaneSection } from './control-plane/control-plane-section';
import { Hero } from './hero/hero';
import { OperationsSection } from './operations/operations-section';
import { PipelineSection } from './pipeline/pipeline-section';
import { PlatformSection } from './platform-section';
import { PrinciplesSection } from './principles/principles-section';
import { ReleaseSection } from './release/release-section';
import { StackRow } from './stack-row';

export function LandingPage() {
  return (
    <div>
      <Hero />
      <StackRow />
      <PipelineSection />
      <ControlPlaneSection />
      <PrinciplesSection />
      <ReleaseSection />
      <OperationsSection />
      <PlatformSection />
      <PricingSection />
      <ClosingSection />
    </div>
  );
}
