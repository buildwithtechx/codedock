import { ButtonLink } from '#/components/design/button-link';
import { productLinks } from '#/lib/product-links';

export function CloudPlan() {
  return (
    <section className="bg-panel text-fog flex flex-col items-start rounded-lg p-6 text-[15px] leading-6 md:p-8">
      <h2 className="text-snow text-[17px] font-[510]">Codedock Cloud</h2>
      <p className="text-snow mt-10 text-[36px] leading-10 font-[510] tracking-[-0.03em] text-balance md:mt-16 md:text-[48px] md:leading-[52px]">
        Check current plans
      </p>
      <p className="mt-8">
        Cloud account plans and availability are shown in the hosted application. Review the current
        offer, limits and terms before subscribing.
      </p>
      <p className="mt-4 mb-10">
        Cloud billing and account configuration are separate from self-hosted installation.
        Connecting a worker server still requires SSH access and compatible infrastructure.
      </p>
      <div className="mt-auto">
        <ButtonLink href={productLinks.cloud}>Open Codedock Cloud</ButtonLink>
      </div>
    </section>
  );
}
