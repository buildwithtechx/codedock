import { WindowFrame } from '#/components/design/window-frame';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';

const lines = [
  { text: 'Cloning acme/storefront' },
  { text: 'Installing dependencies' },
  { text: 'npm run build' },
  { text: 'Module not found: ./checkout', failed: true },
  { text: 'Build failed at step 3', failed: true },
  { text: 'Previous version is still serving' },
];
const failureStep = 4;
const restingSteps = 6;

export function FailureWindow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const step = useSequence(lines.length + restingSteps, 1000, inView);
  const failed = step >= failureStep;

  return (
    <WindowFrame>
      <div ref={ref}>
        <div className="flex justify-between border-b border-white/6 px-6 py-4.5">
          <span className="font-[510]">Build output</span>
          <span
            className={`transition-colors duration-500 ${failed ? 'text-[#ff8a7f]' : 'text-fog'}`}
          >
            {failed ? 'Failed' : 'Building'}
          </span>
        </div>
        <div className="font-code py-4 text-[13px] leading-9">
          {lines.map(({ text, failed: isError }, index) => (
            <p
              key={text}
              className={`flex gap-5 px-6 transition-opacity duration-500 ${step >= index ? '' : 'opacity-0'} ${isError ? 'bg-[#ff8a7f]/7 text-[#ff8a7f]' : ''}`}
            >
              <span className="text-haze">{index + 1}</span>
              {text}
            </p>
          ))}
        </div>
      </div>
    </WindowFrame>
  );
}
