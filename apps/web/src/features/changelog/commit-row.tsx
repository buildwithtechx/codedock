import type { ReactNode } from 'react';
import { Reveal } from '#/components/design/reveal';

export function CommitRow({ children }: { children: ReactNode }) {
  return (
    <li className="relative">
      <span
        aria-hidden="true"
        className="bg-iris ring-night absolute top-[42px] -left-10 size-[9px] rounded-full ring-4 md:-left-16"
      />
      <Reveal className="border-t border-white/8 py-8">
        <p className="text-mist max-w-[620px] text-[17px] leading-7 text-pretty md:text-xl md:leading-8">
          {children}
        </p>
      </Reveal>
    </li>
  );
}
