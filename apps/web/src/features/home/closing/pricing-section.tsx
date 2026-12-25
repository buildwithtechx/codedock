import { StatementCard } from '#/components/design/statement-card';
import { StatementPair } from '#/components/design/statement-pair';
import { CodedockMark } from '#/components/icons/codedock-mark';
import { SiteLink } from '#/components/site-link';
import { productLinks } from '#/lib/product-links';
import { DriftingClouds } from './drifting-clouds';
import { ServerRack } from './server-rack';

export function PricingSection() {
  return (
    <section id="pricing" className="scroll-mt-28">
      <StatementPair className="lg:grid-cols-[minmax(0,2.04fr)_minmax(0,1fr)]">
        <StatementCard
          statement="Self-hosted is free. Run Codedock on your own servers."
          title="Self-hosted, $0"
          detail="Read the install guide"
          href={productLinks.installation}
          icon={<CodedockMark className="size-7" />}
          className="bg-snow"
        >
          <ServerRack />
        </StatementCard>
        <StatementCard
          statement="Prefer not to operate it? Use Codedock Cloud."
          title="Codedock Cloud"
          detail="View current plans"
          href={productLinks.cloud}
          icon={<CodedockMark className="size-7" />}
          className="bg-[#c9f26b]"
        >
          <DriftingClouds />
        </StatementCard>
      </StatementPair>
      <div className="text-fog mx-auto flex max-w-[1392px] flex-wrap justify-between gap-3 px-6 pt-7 text-[15px] md:px-14">
        <span>You provide the server and manage updates and networking</span>
        <SiteLink href="/pricing" className="tap-target hover:text-snow transition-colors">
          Compare options <span aria-hidden="true">→</span>
        </SiteLink>
      </div>
    </section>
  );
}
