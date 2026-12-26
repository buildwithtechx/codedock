import { Check, ChevronsUpDown, PanelLeft, PanelLeftClose, Plus, Search, X } from 'lucide-react';
import { useEffect, useState } from 'react';
import { Link } from '@tanstack/react-router';
import {
  Avatar,
  AvatarFallback,
  AvatarImage,
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@codedock/ui';
import { useListOrganizations } from '#/hooks/use-organizations';
import { cn } from '#/lib/utils';
import { useAuthStore } from '#/stores/auth-store';
import { useOrganizationStore } from '#/stores/organization-store';
import { CodedockLogo } from './codedock-logo';
import { NavItem } from './nav-item';
import { getSidebarSections } from './sidebar-items';
import { SidebarUserPopover } from './sidebar-user-popover';
import { useSidebarCounts } from './use-sidebar-counts';

interface AppSidebarProps {
  collapsed: boolean;
  onToggle: () => void;
  mobileOpen: boolean;
  onMobileClose: () => void;
  onOpenCommand: () => void;
}

function useSearchShortcut(): string {
  const [label, setLabel] = useState('Ctrl+K');
  useEffect(() => {
    const isMac = /mac/i.test(navigator.platform || navigator.userAgent);
    setLabel(isMac ? '⌘K' : 'Ctrl+K');
  }, []);
  return label;
}

export function AppSidebar({
  collapsed,
  onToggle,
  mobileOpen,
  onMobileClose,
  onOpenCommand,
}: AppSidebarProps) {
  const [autoCollapse, setAutoCollapse] = useState(() => {
    if (typeof window === 'undefined') return false;
    return localStorage.getItem('codedock_auto_collapse_sidebar') === 'true';
  });

  const counts = useSidebarCounts();
  const shortcutLabel = useSearchShortcut();
  const navCollapsed = collapsed && !mobileOpen;

  const user = useAuthStore((s) => s.user);
  const activeOrgId = useOrganizationStore((s) => s.activeOrganizationId);
  const setActiveOrgId = useOrganizationStore((s) => s.setActiveOrganizationId);
  const { data: orgs } = useListOrganizations();
  const activeOrg = orgs?.find((o) => o.id === activeOrgId) ?? orgs?.[0];
  const workspaceName = activeOrg?.name || user?.name || 'Workspace';

  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key.toLowerCase() === 'b' && (event.metaKey || event.ctrlKey)) {
        event.preventDefault();
        onToggle();
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [onToggle]);

  const handleToggleAutoCollapse = () => {
    const next = !autoCollapse;
    setAutoCollapse(next);
    localStorage.setItem('codedock_auto_collapse_sidebar', next ? 'true' : 'false');
    if (next !== collapsed) {
      onToggle();
    }
  };

  const { workspaceItems, infrastructureItems, manageItems } = getSidebarSections(counts);

  const sections = [
    { label: 'Workspace', items: workspaceItems },
    { label: 'Infrastructure', items: infrastructureItems },
    { label: 'Manage', items: manageItems },
  ];

  return (
    <TooltipProvider delayDuration={120}>
      <aside
        className={cn(
          'fixed inset-y-0 left-0 z-40 flex h-dvh max-h-dvh flex-col border-sidebar-border/60 border-r bg-sidebar text-sidebar-foreground transition-[width,transform] duration-200 ease-out md:static',
          navCollapsed ? 'w-[60px]' : 'w-60',
          mobileOpen ? 'translate-x-0 shadow-2xl' : '-translate-x-full md:translate-x-0'
        )}
      >
        {/* Top bar: brand + single collapse toggle */}
        <div
          className={cn(
            'flex h-13 shrink-0 items-center px-3',
            navCollapsed ? 'justify-center' : 'justify-between gap-2'
          )}
        >
          {!navCollapsed ? (
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <button
                  type="button"
                  className="group flex min-w-0 flex-1 items-center gap-2 rounded-lg px-1.5 py-1 text-left transition-colors hover:bg-sidebar-accent/70"
                  aria-label="Switch workspace"
                >
                  <Avatar size="sm" className="size-6 shrink-0 rounded-md">
                    <AvatarImage src="/favicon.svg" alt="Codedock" className="rounded-md" />
                    <AvatarFallback className="rounded-md bg-transparent p-0">
                      <CodedockLogo className="size-6 rounded-md" />
                    </AvatarFallback>
                  </Avatar>
                  <span className="truncate font-semibold text-[13px] text-sidebar-foreground tracking-tight">
                    {workspaceName}
                  </span>
                  <ChevronsUpDown className="ms-auto size-3.5 shrink-0 text-muted-foreground/70 group-hover:text-sidebar-foreground" />
                </button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="start" sideOffset={6} className="w-60 rounded-xl p-1">
                <DropdownMenuLabel className="px-2 py-1.5 font-medium text-muted-foreground text-xs">
                  Workspaces
                </DropdownMenuLabel>
                {orgs?.map((org) => (
                  <DropdownMenuItem
                    key={org.id}
                    onClick={() => setActiveOrgId(org.id)}
                    className="flex cursor-pointer items-center justify-between gap-2 rounded-lg px-2 py-1.5 text-sm"
                  >
                    <span className="truncate">{org.name}</span>
                    {org.id === activeOrg?.id && (
                      <Check className="size-3.5 shrink-0 text-primary" />
                    )}
                  </DropdownMenuItem>
                ))}
                <DropdownMenuSeparator className="my-1" />
                <DropdownMenuItem asChild>
                  <Link
                    to="/organizations"
                    className="flex cursor-pointer items-center gap-2 rounded-lg px-2 py-1.5 text-sm"
                  >
                    <Plus className="size-3.5 text-muted-foreground" />
                    <span>Manage workspaces</span>
                  </Link>
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          ) : (
            <div className="flex size-9 items-center justify-center" aria-hidden="true">
              <Avatar className="size-6 rounded-md">
                <AvatarImage src="/favicon.svg" alt="Codedock" className="rounded-md" />
                <AvatarFallback className="rounded-md bg-transparent p-0">
                  <CodedockLogo className="size-6 rounded-md" />
                </AvatarFallback>
              </Avatar>
            </div>
          )}

          {!navCollapsed && (
            <button
              type="button"
              onClick={onToggle}
              aria-label="Collapse sidebar"
              title="Collapse sidebar"
              className="hidden size-7 shrink-0 items-center justify-center rounded-lg text-muted-foreground/80 transition-colors hover:bg-sidebar-accent hover:text-sidebar-foreground md:flex"
            >
              <PanelLeftClose className="size-4" />
            </button>
          )}

          {mobileOpen && (
            <button
              type="button"
              onClick={onMobileClose}
              aria-label="Close navigation"
              className="flex size-7 shrink-0 items-center justify-center rounded-lg text-muted-foreground hover:bg-sidebar-accent md:hidden"
            >
              <X className="size-4" />
            </button>
          )}
        </div>

        {/* Search trigger */}
        <div className="px-2.5 pt-1 pb-2">
          {!navCollapsed ? (
            <button
              type="button"
              onClick={onOpenCommand}
              className="flex h-8 w-full items-center gap-2 rounded-lg bg-sidebar-accent/45 px-2.5 text-muted-foreground text-xs transition-colors hover:bg-sidebar-accent/80 hover:text-sidebar-foreground"
            >
              <Search className="size-3.5 shrink-0" />
              <span className="flex-1 text-left">Search</span>
              <kbd className="hidden rounded bg-background/70 px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground sm:inline-block">
                {shortcutLabel}
              </kbd>
            </button>
          ) : (
            <div className="flex flex-col items-center gap-1">
              <Tooltip>
                <TooltipTrigger asChild>
                  <button
                    type="button"
                    onClick={onOpenCommand}
                    aria-label="Search"
                    className="flex size-9 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-foreground"
                  >
                    <Search className="size-4" />
                  </button>
                </TooltipTrigger>
                <TooltipContent side="right">Search ({shortcutLabel})</TooltipContent>
              </Tooltip>
              <Tooltip>
                <TooltipTrigger asChild>
                  <button
                    type="button"
                    onClick={onToggle}
                    aria-label="Expand sidebar"
                    className="flex size-9 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-foreground"
                  >
                    <PanelLeft className="size-4" />
                  </button>
                </TooltipTrigger>
                <TooltipContent side="right">Expand sidebar</TooltipContent>
              </Tooltip>
            </div>
          )}
        </div>

        {/* Flat grouped navigation */}
        <nav
          aria-label="Primary navigation"
          className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-2.5 py-0.5"
        >
          <div className="space-y-3">
            {sections.map((section, idx) => (
              <div
                key={section.label}
                className={cn(
                  'space-y-0.5',
                  navCollapsed && idx > 0 && 'border-sidebar-border/50 border-t pt-1.5'
                )}
              >
                {!navCollapsed && (
                  <p className="px-2.5 pb-0.5 font-medium text-[11px] text-muted-foreground/70">
                    {section.label}
                  </p>
                )}
                {section.items.map((item) => (
                  <NavItem key={item.url + item.title} item={item} collapsed={navCollapsed} />
                ))}
              </div>
            ))}
          </div>
        </nav>

        {/* Clean user footer (single menu, no duplicate collapse button) */}
        <div className="shrink-0 border-sidebar-border/50 border-t px-2 py-2 pb-[max(0.625rem,env(safe-area-inset-bottom))]">
          <SidebarUserPopover
            collapsed={navCollapsed}
            autoCollapse={autoCollapse}
            onToggleAutoCollapse={handleToggleAutoCollapse}
          />
        </div>
      </aside>
    </TooltipProvider>
  );
}
