import { TextLink } from '#/components/design/text-link';
import { InstallCommand } from '#/components/install-command';
import { productLinks } from '#/lib/product-links';

const included = [
  'Applications and database workflows',
  'SSH worker servers and team access',
  'Logs, metrics and backup configuration',
  'No Stripe or email provider required for initial setup',
];

export function SelfHostedPlan() {
  return (
    <section className="bg-snow text-night rounded-lg p-6 md:p-8">
      <h2 className="text-[17px] font-[510]">Self-hosted</h2>
      <p className="text-night/65 mt-10 flex items-baseline gap-4 text-[15px] md:mt-16">
        <span className="text-night text-[72px] leading-none font-[510] tracking-[-0.05em] md:text-[112px]">
          $0
        </span>
        software licence cost
      </p>
      <p className="mt-8 max-w-[520px] text-[17px] leading-7">
        Run the Apache-2.0 licensed code on your Linux servers. You maintain the host, Docker,
        networking, updates and backups.
      </p>
      <ul className="mt-8 grid text-[15px] leading-6 sm:grid-cols-2 sm:gap-x-8">
        {included.map((item) => (
          <li key={item} className="border-night/12 border-t py-3.5">
            {item}
          </li>
        ))}
      </ul>
      <div className="bg-night mt-6 rounded-xl p-3 pb-4 md:p-5">
        <InstallCommand source="pricing_page" />
        <div className="mt-2">
          <TextLink href={productLinks.installation}>Installation guide</TextLink>
        </div>
      </div>
    </section>
  );
}
