import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';
import { Reveal } from '#/components/design/reveal';
import { CloudPlan } from './cloud-plan';
import { SelfHostedPlan } from './self-hosted-plan';

export function PricingPage() {
  return (
    <Page>
      <PageHero
        align="center"
        title="Your infrastructure. Your choice."
        description="Choose where you run Codedock. Your hosting and external service costs are separate from the software."
      />
      <Reveal delay={200}>
        <div className="grid grid-cols-1 gap-2 rounded-xl p-3 ring-1 ring-white/6 ring-inset lg:grid-cols-[1.35fr_1fr]">
          <SelfHostedPlan />
          <CloudPlan />
        </div>
      </Reveal>
      <p className="text-fog mx-auto max-w-[680px] pt-10 pb-28 text-center text-[13px] leading-5 md:pb-40">
        Budget separately for servers, domains, object storage and any AI or email providers you
        enable. Self-hosting gives you control and responsibility for operating the stack.
      </p>
    </Page>
  );
}
