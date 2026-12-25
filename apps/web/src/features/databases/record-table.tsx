import { Reveal } from '#/components/design/reveal';
import type { PageSection } from '#/features/content/page-content';

export function RecordTable({ sections }: { sections: PageSection[] }) {
  return (
    <section className="px-2 pt-20 md:px-8 md:pt-32">
      {sections.map(({ title, body, points }, index) => (
        <Reveal key={title} delay={index * 100}>
          <article className="grid gap-x-12 gap-y-5 border-t border-white/8 py-10 md:py-12 lg:grid-cols-[1fr_1.3fr_1.1fr]">
            <h2 className="text-snow max-w-[280px] text-xl leading-7 font-[510] text-balance">
              {title}
            </h2>
            <p className="text-fog max-w-[460px] text-[15px] leading-6">{body}</p>
            <ul className="text-mist space-y-2.5 text-[15px] leading-6">
              {points.map((point) => (
                <li key={point}>{point}</li>
              ))}
            </ul>
          </article>
        </Reveal>
      ))}
    </section>
  );
}
