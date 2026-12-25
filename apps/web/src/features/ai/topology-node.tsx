import type { LucideIcon } from 'lucide-react';

interface Props {
  icon: LucideIcon;
  name: string;
  detail: string;
  active: boolean;
  className: string;
}

export function TopologyNode({ icon: Icon, name, detail, active, className }: Props) {
  return (
    <div
      className={`bg-panel flex h-[68px] items-center gap-3.5 rounded-xl px-4 text-sm ring-1 transition-shadow duration-700 ring-inset lg:absolute lg:w-[20.6%] lg:min-w-[190px] ${active ? 'ring-iris/60 delay-700' : 'ring-white/8'} ${className}`}
    >
      <Icon
        strokeWidth={1.6}
        className={`size-5 shrink-0 transition-colors duration-700 ${active ? 'text-iris delay-700' : 'text-fog'}`}
      />
      <div className="min-w-0">
        <p className="text-mist truncate">{name}</p>
        <p className="font-code text-fog truncate text-xs">{detail}</p>
      </div>
    </div>
  );
}
