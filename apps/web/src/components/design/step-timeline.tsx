import { useCallback, useState } from 'react';
import { useScrollProgress } from '#/hooks/use-scroll-progress';

interface Props {
  title: string;
  steps: string[];
}

export function StepTimeline({ title, steps }: Props) {
  const [reached, setReached] = useState(0);
  const lastStep = steps.length - 1;
  const track = useCallback(
    (progress: number) => setReached(Math.floor(progress * lastStep + 0.02)),
    [lastStep]
  );
  const ref = useScrollProgress<HTMLElement>('entering', track);

  return (
    <section ref={ref} className="px-2 pt-20 pb-28 md:px-8 md:pt-28 md:pb-40">
      <h2 className="text-snow text-[26px] leading-8 font-[590] tracking-[-0.3px] md:text-[32px] md:leading-10">
        {title}
      </h2>
      <div className="relative mt-12">
        <span
          aria-hidden="true"
          className="absolute top-1 bottom-10 left-1 w-px bg-white/12 lg:right-[calc(25%-9px)] lg:bottom-auto lg:h-px lg:w-auto"
        >
          <span className="bg-iris block size-full origin-top scale-y-(--progress) lg:origin-left lg:scale-x-(--progress) lg:scale-y-100" />
        </span>
        <ol className="grid gap-10 lg:grid-cols-4 lg:gap-0">
          {steps.map((step, index) => {
            const passed = index <= reached;
            return (
              <li key={step} className="relative pl-9 lg:pt-9 lg:pr-10 lg:pl-0">
                <span
                  aria-hidden="true"
                  className={`ring-night absolute top-1.5 left-0 size-[9px] rounded-full ring-4 transition-colors duration-500 lg:top-0 ${passed ? 'bg-iris' : 'bg-[#3a3c42]'}`}
                />
                <p
                  className={`max-w-[270px] text-[15px] leading-6 transition-colors duration-700 ${passed ? 'text-mist' : 'text-haze'}`}
                >
                  {step}
                </p>
              </li>
            );
          })}
        </ol>
      </div>
    </section>
  );
}
