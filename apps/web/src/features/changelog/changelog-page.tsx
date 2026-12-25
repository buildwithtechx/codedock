import { TextLink } from '#/components/design/text-link';
import { productLinks } from '#/lib/product-links';
import { CommitGraph } from './commit-graph';

export function ChangelogPage() {
  return (
    <div className="mx-auto grid max-w-[1392px] gap-x-16 px-5 pt-14 pb-28 md:px-14 md:pt-20 md:pb-44 lg:grid-cols-[1fr_1.5fr]">
      <header className="lg:sticky lg:top-32 lg:self-start">
        <h1 className="animate-rise text-snow text-[clamp(36px,4vw,48px)] leading-none font-[590] tracking-[-0.6px] text-balance">
          Follow what is changing.
        </h1>
        <p className="animate-rise text-fog mt-6 max-w-[420px] text-[17px] leading-7 [animation-delay:120ms]">
          Published releases and their notes live in the GitHub repository. The highlights here
          describe development changes, rather than a versioned release.
        </p>
        <div className="animate-rise mt-8 flex flex-col items-start gap-6 [animation-delay:220ms] md:gap-3">
          <TextLink href={`${productLinks.github}/releases`}>Published releases</TextLink>
          <TextLink href={`${productLinks.github}/commits/main/`}>Development history</TextLink>
        </div>
      </header>
      <CommitGraph />
    </div>
  );
}
