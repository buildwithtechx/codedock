import { Menu, X } from 'lucide-react';
import { Accordion, Dialog } from 'radix-ui';
import { useState } from 'react';
import { navigationGroups } from '../../lib/navigation';
import { productLinks } from '../../lib/product-links';
import { SiteLink } from '../site-link';
import { MobileNavigationGroup } from './mobile-navigation-group';

const firstDelay = 120;
const delayStep = 60;

function itemDelay(index: number) {
  return firstDelay + index * delayStep;
}

export function MobileNavigation() {
  const [open, setOpen] = useState(false);
  const close = () => setOpen(false);

  return (
    <Dialog.Root open={open} onOpenChange={setOpen}>
      <Dialog.Trigger asChild>
        <button
          type="button"
          aria-label="Open menu"
          className="tap-target ml-1 rounded-lg p-2 transition duration-300 hover:bg-white/8 active:scale-90 lg:hidden"
        >
          <Menu className="size-5" />
        </button>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className="data-[state=closed]:animate-fade-out data-[state=open]:animate-fade fixed inset-0 z-50 bg-black/60 motion-reduce:animate-none!" />
        <Dialog.Content
          data-lenis-prevent
          className="site-motion bg-night font-inter text-snow data-[state=closed]:animate-drawer-out data-[state=open]:animate-drawer-in fixed inset-y-0 right-0 z-50 flex w-full flex-col overflow-y-auto overscroll-contain border-white/8 px-6 pb-8 motion-reduce:animate-none! sm:w-[25rem] sm:border-l"
        >
          <div className="flex h-[73px] shrink-0 items-center justify-between">
            <Dialog.Title className="text-[17px] font-[590] tracking-[-0.3px]">
              Explore Codedock
            </Dialog.Title>
            <Dialog.Close asChild>
              <button
                type="button"
                aria-label="Close menu"
                className="tap-target rounded-lg p-2 transition duration-300 hover:bg-white/8 active:scale-90"
              >
                <X className="animate-turn-in size-5" />
              </button>
            </Dialog.Close>
          </div>
          <Dialog.Description className="sr-only">
            Features, solutions, and resources for deploying on your own infrastructure.
          </Dialog.Description>
          <nav aria-label="Mobile navigation" className="flex flex-1 flex-col">
            <Accordion.Root type="single" collapsible className="border-t border-white/8">
              {navigationGroups.map(({ label, items }, index) => (
                <MobileNavigationGroup
                  key={label}
                  label={label}
                  items={items}
                  delay={itemDelay(index)}
                  onNavigate={close}
                />
              ))}
            </Accordion.Root>
            <SiteLink
              href="/pricing"
              onClick={close}
              className="animate-menu-item flex h-16 shrink-0 items-center border-b border-white/8 text-xl font-[510] tracking-[-0.2px]"
              style={{ animationDelay: `${itemDelay(navigationGroups.length)}ms` }}
            >
              Pricing
            </SiteLink>
            <div
              className="animate-menu-item mt-auto pt-10"
              style={{ animationDelay: `${itemDelay(navigationGroups.length + 1)}ms` }}
            >
              <SiteLink
                href={productLinks.cloud}
                onClick={close}
                className="text-night flex h-12 items-center justify-center rounded-full bg-[#e5e5e6] text-[15px] font-[510] transition duration-300 hover:bg-white active:scale-98"
              >
                Open Cloud
              </SiteLink>
            </div>
          </nav>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
