import { Table2 } from 'lucide-react';
import { AppLogo } from '#/components/design/app-logo';
import { Reveal } from '#/components/design/reveal';
import { WindowFrame } from '#/components/design/window-frame';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';

const tables = ['orders', 'products', 'customers', 'sessions'];
const query = 'SELECT id, status, total FROM orders LIMIT 6;';
const rows = [
  ['1042', 'paid', '84.00'],
  ['1041', 'paid', '32.50'],
  ['1040', 'pending', '120.00'],
  ['1039', 'paid', '18.75'],
  ['1038', 'refunded', '64.00'],
  ['1037', 'paid', '47.20'],
];
const pauseTicks = 8;
const restingTicks = 110;
const totalTicks = query.length + pauseTicks + restingTicks;

export function QueryWindow() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const tick = useSequence(totalTicks, 60, inView);
  const returned = tick >= query.length + pauseTicks;

  return (
    <Reveal delay={250}>
      <WindowFrame>
        <div ref={ref} aria-hidden="true" className="flex">
          <div className="hidden w-[170px] shrink-0 border-r border-white/6 p-4 sm:block">
            <p className="mb-4 flex h-7 items-center gap-2 px-2 font-[510]">
              <AppLogo name="postgres" />
              postgres
            </p>
            {tables.map((table, index) => (
              <p
                key={table}
                className={`flex h-8 items-center gap-2 rounded-md px-2 ${index === 0 ? 'text-snow bg-white/6' : 'text-fog'}`}
              >
                <Table2 className="size-3.5" />
                {table}
              </p>
            ))}
          </div>
          <div className="min-w-0 flex-1 p-5">
            <p className="flex h-7 items-center font-[510]">SQL Studio</p>
            <p className="font-code mt-3 min-h-[68px] rounded-lg bg-white/3 p-3.5 text-[13px] leading-5">
              {query.slice(0, tick)}
              <span className="animate-caret bg-snow ml-0.5 inline-block h-3.5 w-px align-[-2px]" />
            </p>
            <div className="text-haze mt-5 grid h-8 grid-cols-3 border-b border-white/8 text-xs">
              <span>id</span>
              <span>status</span>
              <span className="text-right">total</span>
            </div>
            {rows.map(([id, status, total], index) => (
              <div
                key={id}
                className={`font-code ease-glide grid h-10 grid-cols-3 items-center border-b border-white/5 text-[13px] transition-[opacity,transform] duration-600 last:border-0 ${returned ? '' : 'translate-y-1.5 opacity-0'}`}
                style={{ transitionDelay: returned ? `${index * 60}ms` : '0ms' }}
              >
                <span>{id}</span>
                <span className="text-fog">{status}</span>
                <span className="text-right">{total}</span>
              </div>
            ))}
          </div>
        </div>
      </WindowFrame>
    </Reveal>
  );
}
