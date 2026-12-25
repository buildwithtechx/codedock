import { ChevronDown } from 'lucide-react';
import { NavigationMenu } from 'radix-ui';
import { navigationGroups } from '../../lib/navigation';
import { SiteLink } from '../site-link';

export function DesktopNavigation() {
  return (
    <NavigationMenu.Root className="relative hidden lg:block" aria-label="Main navigation">
      <NavigationMenu.List className="flex items-center gap-1">
        {navigationGroups.map((group) => (
          <NavigationMenu.Item key={group.label}>
            <NavigationMenu.Trigger className="group text-fog hover:text-snow focus-visible:outline-iris data-[state=open]:text-snow flex h-8 items-center gap-1 rounded-full px-3 text-[13px] transition-colors duration-100 hover:bg-white/8 focus-visible:outline-2 data-[state=open]:bg-white/8">
              {group.label}
              <ChevronDown className="size-3 transition-transform duration-300 group-data-[state=open]:rotate-180" />
            </NavigationMenu.Trigger>
            <NavigationMenu.Content className="w-[min(36rem,80vw)] p-3">
              <div className="grid gap-1 sm:grid-cols-2">
                {group.items.map((item) => (
                  <NavigationMenu.Link key={item.href} asChild>
                    <SiteLink
                      href={item.href}
                      className="focus-visible:outline-iris rounded-xl p-4 transition-colors hover:bg-white/6 focus-visible:outline-2"
                    >
                      <span className="text-snow block text-[13px] font-[510]">{item.label}</span>
                      <span className="text-fog mt-1 block text-xs leading-relaxed">
                        {item.description}
                      </span>
                    </SiteLink>
                  </NavigationMenu.Link>
                ))}
              </div>
            </NavigationMenu.Content>
          </NavigationMenu.Item>
        ))}
        <NavigationMenu.Item>
          <NavigationMenu.Link asChild>
            <SiteLink
              href="/pricing"
              className="text-fog hover:text-snow flex h-8 items-center rounded-full px-3 text-[13px] transition-colors duration-100 hover:bg-white/8"
            >
              Pricing
            </SiteLink>
          </NavigationMenu.Link>
        </NavigationMenu.Item>
      </NavigationMenu.List>
      <NavigationMenu.Viewport className="ease-glide data-[state=open]:animate-menu absolute top-full right-0 mt-3 h-[var(--radix-navigation-menu-viewport-height)] w-[var(--radix-navigation-menu-viewport-width)] origin-top overflow-hidden rounded-xl border border-white/10 bg-[#131415] shadow-[0_24px_60px_#000] transition-[width,height] duration-300" />
    </NavigationMenu.Root>
  );
}
