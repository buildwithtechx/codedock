import { ArtWindow } from '#/components/design/art-window';
import { useInView } from '#/hooks/use-in-view';
import { useReducedMotion } from '#/hooks/use-reduced-motion';
import { useSequence } from '#/hooks/use-sequence';
import { terminalFrame, totalTicks } from './terminal-script';

export function TerminalWindow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const reducedMotion = useReducedMotion();
  const { visible, fading } = terminalFrame(useSequence(totalTicks, 50, inView));

  return (
    <ArtWindow className="font-code text-fog h-[400px] w-[420px] max-w-[calc(100%-40px)] p-5 md:top-[72px] md:left-10! md:p-6">
      <div
        ref={ref}
        className={`min-h-[330px] text-[13px] leading-[30px] whitespace-nowrap transition-opacity duration-500 md:text-sm ${fading && !reducedMotion ? 'opacity-0' : ''}`}
      >
        {visible.map(({ text, typed, command, live }, index) => (
          <p key={text} className={command ? 'text-mist not-first:mt-3' : 'animate-line-in'}>
            {command && <span className="text-haze">$ </span>}
            {live && <span className="text-live">Live </span>}
            {typed}
            {index === visible.length - 1 && (
              <span className="animate-caret bg-fog ml-1 inline-block h-4 w-2 align-[-2px]" />
            )}
          </p>
        ))}
      </div>
    </ArtWindow>
  );
}
