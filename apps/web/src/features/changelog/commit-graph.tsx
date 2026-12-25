import { TextLink } from '#/components/design/text-link';
import { useScrollProgress } from '#/hooks/use-scroll-progress';
import { productLinks } from '#/lib/product-links';
import { CommitRow } from './commit-row';

const commits = [
  'Generate and persist the initial self-hosted secrets automatically.',
  'Create the first owner account through browser onboarding.',
  'Separate optional cloud billing, email and OAuth integrations from local setup.',
  'Improve deployment persistence and configuration validation.',
];

export function CommitGraph() {
  const ref = useScrollProgress<HTMLElement>();
  return (
    <section ref={ref} className="relative mt-20 pl-10 md:pl-16 lg:mt-0">
      <span aria-hidden="true" className="absolute inset-y-2 left-1 w-px bg-white/10">
        <span className="bg-iris block h-full origin-top scale-y-(--progress)" />
      </span>
      <h2 className="text-snow pb-10 text-[22px] leading-7 font-[590] tracking-[-0.2px]">
        Self-hosted setup and configuration
      </h2>
      <ol>
        {commits.map((commit) => (
          <CommitRow key={commit}>{commit}</CommitRow>
        ))}
      </ol>
      <div className="pt-4">
        <TextLink href={`${productLinks.github}/pull/25`}>Read the merged changes</TextLink>
      </div>
    </section>
  );
}
