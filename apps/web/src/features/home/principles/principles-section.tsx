import { AppLogo } from '#/components/design/app-logo';
import { StatementCard } from '#/components/design/statement-card';
import { StatementPair } from '#/components/design/statement-pair';
import { CodedockMark } from '#/components/icons/codedock-mark';
import { productLinks } from '#/lib/product-links';
import { CuriousMark } from './curious-mark';

export function PrinciplesSection() {
  return (
    <StatementPair className="lg:grid-cols-[minmax(0,1fr)_minmax(0,2.04fr)]">
      <StatementCard
        statement="The full source is open to read, audit and extend."
        title="Apache-2.0"
        detail="View the repository"
        href={productLinks.github}
        icon={<CodedockMark className="size-7" />}
        className="bg-white"
      />
      <StatementCard
        statement="Every service runs as a standard Docker container, so your workloads stay portable."
        title="Built on Docker"
        detail="No proprietary runtime"
        href="/features/application-deployment"
        icon={<AppLogo name="docker" className="animate-bob size-[30px]" />}
        className="bg-[#e6e4ff]"
      >
        <CuriousMark />
      </StatementCard>
    </StatementPair>
  );
}
