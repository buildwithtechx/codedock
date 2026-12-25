import { useState } from 'react';
import { FeatureGrid } from '#/components/design/feature-grid';
import { RollingText } from '#/components/design/rolling-text';
import { SectionHeading } from '#/components/design/section-heading';
import { useInView } from '#/hooks/use-in-view';
import { EngineOption } from './engine-option';
import { connections, engines } from './engines';

export function EnginePicker() {
  const [ref, inView] = useInView<HTMLElement>();
  const [selected, setSelected] = useState(0);
  const [autoplay, setAutoplay] = useState(true);

  const choose = (index: number) => {
    setSelected(index);
    setAutoplay(false);
  };

  return (
    <section ref={ref} className="pt-16 md:pt-24">
      <SectionHeading title="Six engines," detail="one way to connect." />
      <div className="mt-10 md:mt-14">
        <FeatureGrid className="grid-cols-2 sm:grid-cols-3 lg:grid-cols-6">
          {engines.map(({ name, logo }, index) => (
            <EngineOption
              key={name}
              name={name}
              logo={logo}
              selected={index === selected}
              timed={autoplay}
              paused={!inView}
              onSelect={() => choose(index)}
              onTimeUp={() => setSelected((selected + 1) % engines.length)}
            />
          ))}
          <div className="bg-night col-span-full flex flex-wrap items-center justify-between gap-x-8 gap-y-2 px-5 py-6 md:px-8">
            <p className="font-code text-mist max-w-full text-xs wrap-anywhere md:text-[15px] max-md:[&_span]:whitespace-normal">
              <RollingText options={connections} active={selected} />
            </p>
            <p className="text-fog text-[13px]">Example connection on the private network</p>
          </div>
        </FeatureGrid>
      </div>
    </section>
  );
}
