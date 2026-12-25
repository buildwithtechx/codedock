import { Sparkles } from 'lucide-react';
import { WindowFrame } from '#/components/design/window-frame';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';

const suggestion =
  'The build cannot find ./checkout. The file is named Checkout.tsx, and Linux file names are case-sensitive. Rename the import, then deploy again.';
const words = suggestion.split(' ');
const waitingTicks = 14;
const restingTicks = 70;

export function DiagnosisWindow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const tick = useSequence(words.length + waitingTicks + restingTicks, 95, inView);
  const shown = tick - waitingTicks;

  return (
    <WindowFrame>
      <div ref={ref} aria-hidden="true">
        <div className="font-code border-b border-white/6 px-6 py-5 text-[13px] leading-7">
          <p className="text-fog">npm run build</p>
          <p className="text-[#ff8a7f]">Module not found: Can't resolve './checkout'</p>
        </div>
        <div className="min-h-[190px] px-6 py-6">
          <p className="text-fog flex items-center gap-2.5">
            <Sparkles className="text-iris size-4" />
            {shown < 0 ? 'Reading deployment output' : 'Suggested fix'}
          </p>
          <p className="mt-4 text-[15px] leading-7">
            {words.map((word, index) => (
              <span
                key={index}
                className={`transition-opacity duration-500 ${shown >= index ? '' : 'opacity-0'}`}
              >
                {word}{' '}
              </span>
            ))}
          </p>
        </div>
      </div>
    </WindowFrame>
  );
}
