import { fireEvent, render, screen } from '@testing-library/react';
import type * as React from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AppSidebar } from '#/components/layout/app-sidebar';

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children: React.ReactNode; to: string }) => (
    <a href={to}>{children}</a>
  ),
  useRouterState: () => ({
    location: { pathname: '/', search: {} },
  }),
}));

vi.mock('#/stores/auth-store', () => ({
  useAuthStore: Object.assign(
    (selector: (s: { user: { id: string; email: string; name: string } }) => unknown) =>
      selector({ user: { id: 'user-1', email: 'daniel@takentrade.com', name: 'Daniel Uko' } }),
    {
      getState: () => ({ user: { id: 'user-1', email: 'daniel@takentrade.com', name: 'Daniel Uko' } }),
      subscribe: () => () => {},
    }
  ),
}));

vi.mock('#/stores/organization-store', () => ({
  useOrganizationStore: (
    selector: (s: {
      activeOrganizationId: string;
      setActiveOrganizationId: (id: string) => void;
    }) => unknown
  ) =>
    selector({
      activeOrganizationId: 'org-1',
      setActiveOrganizationId: vi.fn(),
    }),
}));

vi.mock('#/hooks/use-organizations', () => ({
  useListOrganizations: () => ({
    data: [{ id: 'org-1', name: 'Daniel Workspace' }],
  }),
}));

vi.mock('#/stores/dock-store', () => ({
  useDockStore: () => vi.fn(),
}));

vi.mock('#/components/layout/use-sidebar-counts', () => ({
  useSidebarCounts: () => ({
    projects: 5,
    servers: 2,
    runningApps: 3,
    serverStatus: 'healthy',
    hasIssues: false,
  }),
}));

describe('AppSidebar (Openship-style clean rail)', () => {
  const onToggle = vi.fn();
  const onMobileClose = vi.fn();
  const onOpenCommand = vi.fn();

  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders workspace switcher header and quick search trigger', () => {
    render(
      <AppSidebar
        collapsed={false}
        onToggle={onToggle}
        mobileOpen={false}
        onMobileClose={onMobileClose}
        onOpenCommand={onOpenCommand}
      />
    );

    expect(screen.getByText('Daniel Workspace')).toBeDefined();
    expect(screen.getByText('Search')).toBeDefined();
    expect(screen.getByText('Ctrl+K')).toBeDefined();
    expect(screen.getAllByRole('button', { name: /Collapse sidebar/i }).length).toBe(1);
  });

  it('renders Workspace, Infrastructure, and Manage navigation groups', () => {
    render(
      <AppSidebar
        collapsed={false}
        onToggle={onToggle}
        mobileOpen={false}
        onMobileClose={onMobileClose}
        onOpenCommand={onOpenCommand}
      />
    );

    // Workspace
    expect(screen.getByText('Workspace')).toBeDefined();
    expect(screen.getByText('Dashboard')).toBeDefined();
    expect(screen.getByText('Projects')).toBeDefined();
    expect(screen.getByText('Apps')).toBeDefined();
    expect(screen.getByText('Deployments')).toBeDefined();
    expect(screen.getByText('Actions')).toBeDefined();
    expect(screen.getByText('Monitoring')).toBeDefined();
    expect(screen.getByText('AI Agents')).toBeDefined();
    expect(screen.queryByText('Terminal')).toBeNull();

    // Infrastructure
    expect(screen.getByText('Infrastructure')).toBeDefined();
    expect(screen.getByText('Servers')).toBeDefined();
    expect(screen.getByText('Domains')).toBeDefined();
    expect(screen.getByText('Emails')).toBeDefined();
    expect(screen.getByText('Backups')).toBeDefined();
    expect(screen.getByText('Jobs')).toBeDefined();

    // Manage
    expect(screen.getByText('Manage')).toBeDefined();
    expect(screen.getByText('Team')).toBeDefined();
    expect(screen.getByText('Keys & Tokens')).toBeDefined();
    expect(screen.queryByText('Audit Logs')).toBeNull();
    expect(screen.getByText('Settings')).toBeDefined();
  });

  it('renders expand button when collapsed', () => {
    render(
      <AppSidebar
        collapsed={true}
        onToggle={onToggle}
        mobileOpen={false}
        onMobileClose={onMobileClose}
        onOpenCommand={onOpenCommand}
      />
    );

    const expandBtns = screen.getAllByRole('button', { name: /Expand sidebar/i });
    expect(expandBtns.length).toBeGreaterThan(0);
    fireEvent.click(expandBtns[0]);
    expect(onToggle).toHaveBeenCalledOnce();
  });

  it('renders user profile row with name and email', () => {
    render(
      <AppSidebar
        collapsed={false}
        onToggle={onToggle}
        mobileOpen={false}
        onMobileClose={onMobileClose}
        onOpenCommand={onOpenCommand}
      />
    );

    expect(screen.getByText('Daniel Uko')).toBeDefined();
    expect(screen.getByText('daniel@takentrade.com')).toBeDefined();
  });

  it('clicking search trigger triggers onOpenCommand', () => {
    render(
      <AppSidebar
        collapsed={false}
        onToggle={onToggle}
        mobileOpen={false}
        onMobileClose={onMobileClose}
        onOpenCommand={onOpenCommand}
      />
    );

    const searchBtn = screen.getByText('Search');
    fireEvent.click(searchBtn);
    expect(onOpenCommand).toHaveBeenCalled();
  });
});
