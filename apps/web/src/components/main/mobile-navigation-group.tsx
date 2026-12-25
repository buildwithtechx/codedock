import { ChevronDown } from 'lucide-react';
import { Accordion } from 'radix-ui';
import type { NavigationItem } from '../../lib/navigation';
import { SiteLink } from '../site-link';

interface Props {
  label: string;
  items: NavigationItem[];
  delay: number;
  onNavigate: () => void;
}

export function MobileNavigationGroup({ label, items, delay, onNavigate }: Props) {
  return (
    <Accordion.Item
      value={label}
      className="animate-menu-item border-b border-white/8"
      style={{ animationDelay: `${delay}ms` }}
    >
      <Accordion.Header>
        <Accordion.Trigger className="group focus-visible:outline-iris flex h-16 w-full items-center justify-between text-xl font-[510] tracking-[-0.2px] focus-visible:outline-2">
          {label}
          <ChevronDown
            aria-hidden="true"
            className="text-fog ease-glide group-data-[state=open]:text-snow size-5 transition-[transform,color] duration-400 group-data-[state=open]:rotate-180"
          />
        </Accordion.Trigger>
      </Accordion.Header>
      <Accordion.Content className="data-[state=closed]:animate-collapse data-[state=open]:animate-expand overflow-hidden">
        <ul className="pb-4">
          {items.map((item, index) => (
            <li
              key={item.href}
              className="animate-menu-item"
              style={{ animationDelay: `${60 + index * 45}ms` }}
            >
              <SiteLink
                href={item.href}
                aria-label={item.label}
                onClick={onNavigate}
                className="-mx-3 block rounded-lg px-3 py-2.5 transition-colors duration-200 active:bg-white/6"
              >
                <span className="text-mist block text-[15px] leading-6">{item.label}</span>
                <span className="text-fog block text-[13px] leading-5">{item.description}</span>
              </SiteLink>
            </li>
          ))}
        </ul>
      </Accordion.Content>
    </Accordion.Item>
  );
}
