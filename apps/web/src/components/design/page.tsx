import type { ReactNode } from 'react';

export function Page({ children }: { children: ReactNode }) {
  return <div className="mx-auto max-w-[1392px] px-4 md:px-6">{children}</div>;
}
