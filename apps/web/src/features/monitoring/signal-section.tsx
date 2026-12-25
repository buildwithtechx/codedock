import type { ReactNode } from 'react';
import { Reveal } from '#/components/design/reveal';
import { StorySection } from '#/components/design/story-section';
import type { PageSection } from '#/features/content/page-content';

interface Props {
  section: PageSection;
  flipped: boolean;
  children: ReactNode;
}

export function SignalSection({ section, flipped, children }: Props) {
  return (
    <section className="grid grid-cols-1 items-center gap-x-24 gap-y-10 px-2 md:px-8 lg:grid-cols-2">
      <Reveal className={flipped ? 'lg:order-2' : ''}>
        <StorySection section={section} />
      </Reveal>
      <Reveal delay={120}>
        <div aria-hidden="true">{children}</div>
      </Reveal>
    </section>
  );
}
