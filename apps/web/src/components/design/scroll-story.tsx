import { type ReactNode, useCallback, useState } from 'react';
import type { PageSection } from '#/features/content/page-content';
import { useScrollProgress } from '#/hooks/use-scroll-progress';
import { StorySection } from './story-section';

interface Props {
  sections: PageSection[];
  renderVisual: (active: number) => ReactNode;
  renderInlineVisual?: (index: number) => ReactNode;
  visualSide?: 'left' | 'right';
}

const chapterLength = 1.4;
const panelStyles = 'lg:sticky lg:top-[73px] lg:flex lg:h-[calc(100vh-73px)] lg:items-center';

function activeSection(progress: number, count: number) {
  const travelled = progress * (count * chapterLength - 1);
  return Math.min(Math.floor((travelled + 0.5) / chapterLength), count - 1);
}

export function ScrollStory({
  sections,
  renderVisual,
  renderInlineVisual,
  visualSide = 'right',
}: Props) {
  const [active, setActive] = useState(0);
  const track = useCallback(
    (progress: number) => setActive(activeSection(progress, sections.length)),
    [sections.length]
  );
  const ref = useScrollProgress<HTMLElement>('pinned', track);

  return (
    <section
      ref={ref}
      className="grid grid-cols-1 gap-x-24 px-2 pt-16 md:px-8 lg:grid-cols-2 lg:pt-0"
    >
      <div className={`grid gap-20 lg:block ${visualSide === 'left' ? 'lg:order-2' : ''}`}>
        {sections.map((section, index) => (
          <div key={section.title} className="lg:h-[calc((100vh-73px)*1.4)]">
            <div className={panelStyles}>
              <div
                className={`w-full transition-opacity duration-700 ${index === active ? '' : 'lg:opacity-30'}`}
              >
                <StorySection section={section} />
                <div aria-hidden="true" className="mt-8 empty:hidden lg:hidden">
                  {renderInlineVisual?.(index)}
                </div>
              </div>
            </div>
          </div>
        ))}
      </div>
      <div aria-hidden="true" className="hidden lg:block">
        <div className={panelStyles}>
          <div className="w-full">{renderVisual(active)}</div>
        </div>
      </div>
    </section>
  );
}
