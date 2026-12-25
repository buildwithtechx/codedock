import { KeyRound } from 'lucide-react';
import { Reveal } from '#/components/design/reveal';
import { WindowFrame } from '#/components/design/window-frame';
import type { AppCatalogSecret } from './app-catalog.generated';

export function SecretsSection({ secrets }: { secrets: AppCatalogSecret[] }) {
  return (
    <section className="grid grid-cols-1 gap-x-24 gap-y-10 border-t border-white/8 px-2 py-16 md:px-8 md:py-28 lg:grid-cols-[1fr_1.6fr]">
      <div className="lg:sticky lg:top-32 lg:self-start">
        <h2 className="text-snow text-[26px] leading-8 font-[590] tracking-[-0.3px] md:text-[32px] md:leading-10">
          Secrets in this stack
        </h2>
        <p className="text-fog mt-4 max-w-[380px] text-[17px] leading-7">
          {secrets.length > 0
            ? 'Enter your own values, or leave them blank and Codedock generates them.'
            : 'No secrets required. Deploys with defaults.'}
        </p>
      </div>
      {secrets.length > 0 && (
        <Reveal>
          <WindowFrame className="px-6 py-2">
            <ul>
              {secrets.map(({ var: variable, label, length }) => (
                <li
                  key={variable}
                  className="flex min-h-[72px] items-center gap-4 border-t border-white/6 py-3 first:border-t-0"
                >
                  <KeyRound
                    aria-hidden="true"
                    strokeWidth={1.6}
                    className="text-fog size-4.5 shrink-0"
                  />
                  <div className="min-w-0 flex-1">
                    <p className="font-code text-snow text-[13px] break-all">{variable}</p>
                    <p className="text-fog mt-1 text-[13px]">{label}</p>
                  </div>
                  {length > 0 && (
                    <span className="text-fog shrink-0 text-[13px] tabular-nums">
                      {length} characters
                    </span>
                  )}
                </li>
              ))}
            </ul>
          </WindowFrame>
        </Reveal>
      )}
    </section>
  );
}
