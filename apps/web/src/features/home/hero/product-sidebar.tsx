import {
  Box,
  ChartNoAxesColumn,
  Database,
  Globe,
  House,
  type LucideIcon,
  MoreHorizontal,
  Rocket,
  Search,
  Server,
  Settings,
  Users,
} from 'lucide-react';
import { AppLogo } from '#/components/design/app-logo';
import type { AppLogoName } from '#/components/design/app-logo-names';
import { CodedockMark } from '#/components/icons/codedock-mark';

interface SidebarItem {
  label: string;
  icon?: LucideIcon;
  logo?: AppLogoName;
}

const railIcons = [House, Box, Rocket, Server, Search];

const groups: { label?: string; items: SidebarItem[] }[] = [
  {
    items: [
      { label: 'Dashboard', icon: ChartNoAxesColumn },
      { label: 'Deployments', icon: Rocket },
      { label: 'Domains', icon: Globe },
    ],
  },
  {
    label: 'Services',
    items: [
      { label: 'storefront', logo: 'next' },
      { label: 'api', logo: 'go' },
      { label: 'worker', logo: 'node' },
    ],
  },
  {
    label: 'Data',
    items: [
      { label: 'postgres', logo: 'postgres' },
      { label: 'redis', logo: 'redis' },
    ],
  },
  {
    label: 'Workspace',
    items: [
      { label: 'Projects', icon: Box },
      { label: 'Servers', icon: Server },
      { label: 'Backups', icon: Database },
      { label: 'Team', icon: Users },
      { label: 'Settings', icon: Settings },
    ],
  },
];

export function ProductSidebar() {
  return (
    <aside aria-hidden="true" className="hidden shrink-0 lg:flex">
      <div className="text-fog flex w-12 flex-col items-center gap-2 px-2 py-3.5">
        <CodedockMark className="text-snow mt-1.5 mb-2.5 size-[18px]" />
        {railIcons.map((Icon, index) => (
          <span
            key={index}
            className={`grid size-8 place-items-center rounded-lg ${index === 0 ? 'bg-white/7' : ''}`}
          >
            <Icon className="size-4" />
          </span>
        ))}
      </div>
      <div className="w-[232px] py-5 pr-2.5 pl-1">
        <div className="text-snow flex items-center justify-between px-2.5 pb-3.5 font-[510]">
          Acme
          <MoreHorizontal className="text-fog size-4" />
        </div>
        {groups.map((group, groupIndex) => (
          <div key={group.label ?? 'main'}>
            {group.label && (
              <p className="text-haze px-[9px] pt-4 pb-[7px] text-[13px]">{group.label}</p>
            )}
            {group.items.map(({ label, icon: Icon, logo }, index) => (
              <div
                key={label}
                className={`animate-line-in flex h-7 items-center gap-[9px] rounded-md px-[9px] ${label === 'storefront' ? 'text-snow bg-white/6' : 'text-[#9da2ab]'}`}
                style={{ animationDelay: `${900 + groupIndex * 130 + index * 45}ms` }}
              >
                {Icon && <Icon className="size-4" />}
                {logo && <AppLogo name={logo} />}
                {label}
              </div>
            ))}
          </div>
        ))}
      </div>
    </aside>
  );
}
