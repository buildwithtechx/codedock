import { Reveal } from '#/components/design/reveal';
import type { ComparisonContent } from './comparison-content';

interface Props {
  row: ComparisonContent['rows'][number];
  name: string;
}

export function Round({ row, name }: Props) {
  return (
    <Reveal className="border-t border-white/8">
      <section className="grid grid-cols-2 gap-x-6 gap-y-5 py-9 text-[15px] leading-6 md:text-[17px] md:leading-7 lg:grid-cols-[1fr_220px_1fr] lg:items-baseline lg:gap-x-10">
        <h2 className="text-fog col-span-2 text-[13px] lg:order-2 lg:col-span-1 lg:text-center">
          {row.criterion}
        </h2>
        <p className="text-snow lg:order-1 lg:text-right">
          <span className="text-haze mb-1 block text-[13px] lg:sr-only">Codedock</span>
          {row.codedock}
        </p>
        <p className="text-fog lg:order-3">
          <span className="text-haze mb-1 block text-[13px] lg:sr-only">{name}</span>
          {row.alternative}
        </p>
      </section>
    </Reveal>
  );
}
