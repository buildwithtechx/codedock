import { useEffect, useState } from 'react';
import type { AppLogoName } from '#/components/design/app-logo-names';
import { CodedockMark } from '#/components/icons/codedock-mark';
import { useInView } from '#/hooks/use-in-view';
import { useReducedMotion } from '#/hooks/use-reduced-motion';
import { TemplateKey } from './template-key';

const rows: (AppLogoName | null)[][] = [
  ['ghost', 'gitea', 'supabase', 'n8n', 'plausible'],
  ['grafana', 'nextcloud', null, 'wordpress', 'immich'],
  ['umami', 'jellyfin', 'appwrite', 'uptimekuma', 'metabase'],
];

export function TemplateKeys() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const reducedMotion = useReducedMotion();
  const [wave, setWave] = useState(0);

  useEffect(() => {
    if (!inView || reducedMotion) return;
    const timer = setTimeout(() => setWave((current) => current + 1), 3800);
    return () => clearTimeout(timer);
  }, [inView, reducedMotion, wave]);

  return (
    <div ref={ref} className="flex flex-col items-center gap-2 pt-[52px] sm:gap-3">
      {rows.map((row, rowIndex) => (
        <div key={rowIndex} className="flex items-center gap-2 sm:gap-3">
          {row.map((logo, columnIndex) => {
            const distance = Math.hypot(rowIndex - 1, columnIndex - 2);
            return logo ? (
              <TemplateKey key={logo} logo={logo} wave={wave} delay={distance * 110} />
            ) : (
              <button
                key="codedock"
                type="button"
                aria-label="Send a wave through the template keys"
                onClick={() => setWave((current) => current + 1)}
                className="text-snow ease-spring focus-visible:outline-iris pointer-events-auto relative z-10 mx-0.5 -my-3.5 grid size-19 place-items-center rounded-[18px] bg-linear-to-b from-[#232427] to-[#131416] shadow-[inset_0_1px_0_rgb(255_255_255/0.18),0_12px_30px_#000] transition duration-500 hover:scale-105 focus-visible:outline-2 active:translate-y-1.5 active:scale-92 active:duration-75 sm:size-24"
              >
                <CodedockMark className="size-8 sm:size-[42px]" />
              </button>
            );
          })}
        </div>
      ))}
    </div>
  );
}
