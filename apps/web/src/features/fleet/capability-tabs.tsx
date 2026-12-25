import { type KeyboardEvent, useRef, useState } from 'react';
import { PointList } from '#/components/design/point-list';
import type { PageSection } from '#/features/content/page-content';

export function CapabilityTabs({ sections }: { sections: PageSection[] }) {
  const [active, setActive] = useState(0);
  const tabs = useRef<(HTMLButtonElement | null)[]>([]);

  const moveFocus = (event: KeyboardEvent) => {
    const last = sections.length - 1;
    const target = {
      ArrowDown: active === last ? 0 : active + 1,
      ArrowUp: active === 0 ? last : active - 1,
      Home: 0,
      End: last,
    }[event.key];
    if (target === undefined) return;
    event.preventDefault();
    setActive(target);
    tabs.current[target]?.focus();
  };

  return (
    <div className="grid gap-x-24 px-2 py-20 md:px-8 md:py-36 lg:grid-cols-2">
      <div
        role="tablist"
        aria-label="Fleet capabilities"
        aria-orientation="vertical"
        onKeyDown={moveFocus}
      >
        {sections.map(({ title }, index) => (
          <button
            key={title}
            ref={(tab) => {
              tabs.current[index] = tab;
            }}
            type="button"
            role="tab"
            id={`capability-tab-${index}`}
            aria-selected={index === active}
            tabIndex={index === active ? 0 : -1}
            aria-controls={`capability-panel-${index}`}
            onClick={() => setActive(index)}
            className={`focus-visible:outline-iris block w-full border-t border-white/8 py-6 text-left text-[24px] leading-8 font-[590] tracking-[-0.3px] transition-colors duration-300 last:border-b focus-visible:outline-2 md:text-[32px] md:leading-10 ${index === active ? 'text-snow' : 'text-haze hover:text-mist'}`}
          >
            {title}
          </button>
        ))}
      </div>
      <div className="grid pt-10 lg:pt-6">
        {sections.map(({ title, body, points }, index) => (
          <div
            key={title}
            role="tabpanel"
            id={`capability-panel-${index}`}
            aria-labelledby={`capability-tab-${index}`}
            className={`ease-glide col-start-1 row-start-1 transition-[opacity,transform] duration-500 ${index === active ? '' : 'invisible translate-y-2 opacity-0'}`}
          >
            <p className="text-fog text-[17px] leading-7">{body}</p>
            <PointList points={points} />
          </div>
        ))}
      </div>
    </div>
  );
}
