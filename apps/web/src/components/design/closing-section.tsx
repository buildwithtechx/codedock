import { productLinks } from '#/lib/product-links';
import { ButtonLink } from './button-link';
import { HoppingText } from './hopping-text';
import { Reveal } from './reveal';

export function ClosingSection() {
  return (
    <section className="px-5 py-[clamp(110px,13vw,176px)] text-center">
      <h2 className="text-snow text-[clamp(38px,5.2vw,72px)] leading-none font-[510] tracking-[-0.02em]">
        <HoppingText text="Your servers." />
        <HoppingText text="Production ready." delay={260} />
      </h2>
      <Reveal delay={500} className="mt-9 flex flex-wrap justify-center gap-3">
        <ButtonLink href={productLinks.installation}>Get started</ButtonLink>
        <ButtonLink href={productLinks.github} variant="quiet">
          View on GitHub
        </ButtonLink>
      </Reveal>
    </section>
  );
}
