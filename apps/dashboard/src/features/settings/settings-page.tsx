import { useNavigate, useRouterState } from '@tanstack/react-router';
import {
  Bell,
  Bot,
  Brain,
  GitBranch,
  Globe,
  Lock,
  MessageSquare,
  Network,
  Search,
  Server,
  Settings as SettingsIcon,
  User,
  Wrench,
} from 'lucide-react';
import { useEffect, useState } from 'react';
import { Input } from '@codedock/ui/input';
import { PageFrame } from '#/components/layout/page-frame';
import { PageHeader } from '#/components/layout/page-header';
import { DnsSettings } from '#/features/dns/dns-settings';
import { NotificationsSettings } from '#/features/notifications/notifications-settings';
import { GithubIntegration, GitProviders } from '#/features/sources';
import { OAuthProvidersList } from '#/features/users/oauth-providers-list';
import { useAiSidebarStore } from '#/stores/ai-sidebar-store';
import { AISettings } from './ai/ai-settings';
import { AppearanceEditor } from './appearance-editor/appearance-editor';
import { ChatAppsSettings } from './chat-apps/chat-apps-settings';
import { GeneralSettings } from './general-settings';
import { InstanceInfo } from './instance-info';
import { MaintenancePage } from './maintenance-settings';
import { McpSettings } from './mcp/mcp-settings';
import { MigrationSettings } from './migration-settings';
import { ProfileSettingsTab } from './profile-settings-tab';
import { ServerSettingsTab } from './server-settings-tab';
import { UpdatesPage } from './update-settings';

export type TabId =
  | 'profile'
  | 'general'
  | 'notifications'
  | 'dns'
  | 'git'
  | 'oauth'
  | 'chat-apps'
  | 'ai'
  | 'mcp'
  | 'server'
  | 'maintenance'
  | 'instance';

interface TabItem {
  id: TabId;
  label: string;
  icon: React.ReactNode;
}

interface TabGroup {
  label: string;
  tabs: TabItem[];
}

const TAB_GROUPS: TabGroup[] = [
  {
    label: 'Workspace & Preferences',
    tabs: [
      { id: 'general', label: 'General', icon: <SettingsIcon className="h-4 w-4" /> },
      { id: 'profile', label: 'Profile & Security', icon: <User className="h-4 w-4" /> },
      { id: 'notifications', label: 'Notifications', icon: <Bell className="h-4 w-4" /> },
    ],
  },
  {
    label: 'Integrations & Access',
    tabs: [
      { id: 'dns', label: 'DNS Providers', icon: <Globe className="h-4 w-4" /> },
      { id: 'git', label: 'Git', icon: <GitBranch className="h-4 w-4" /> },
      { id: 'oauth', label: 'OAuth & SSO', icon: <Lock className="h-4 w-4" /> },
      { id: 'chat-apps', label: 'Chat Apps', icon: <MessageSquare className="h-4 w-4" /> },
    ],
  },
  {
    label: 'AI & Automation',
    tabs: [
      { id: 'ai', label: 'AI Models', icon: <Bot className="h-4 w-4" /> },
      { id: 'mcp', label: 'MCP Servers', icon: <Brain className="h-4 w-4" /> },
    ],
  },
  {
    label: 'Instance & Fleet',
    tabs: [
      { id: 'server', label: 'Server & Routing', icon: <Network className="h-4 w-4" /> },
      { id: 'maintenance', label: 'Maintenance', icon: <Wrench className="h-4 w-4" /> },
      { id: 'instance', label: 'Instance & Updates', icon: <Server className="h-4 w-4" /> },
    ],
  },
];

const ALL_TABS = TAB_GROUPS.flatMap((g) => g.tabs);

export const SettingsLayout = () => {
  const navigate = useNavigate();
  const aiSidebarOpen = useAiSidebarStore((s) => s.isOpen);
  const [navSearch, setNavSearch] = useState('');
  const search = useRouterState({
    select: (state) => state.location.search as { tab?: string; view?: string; code?: string },
  });

  const normalizedQuery = navSearch.trim().toLowerCase();
  const filteredGroups = normalizedQuery
    ? TAB_GROUPS.map((group) => ({
        ...group,
        tabs: group.tabs.filter(
          (tab) =>
            tab.label.toLowerCase().includes(normalizedQuery) ||
            group.label.toLowerCase().includes(normalizedQuery)
        ),
      })).filter((group) => group.tabs.length > 0)
    : TAB_GROUPS;

  const rawTab =
    search.tab === 'credentials' ? 'dns' : search.tab === 'assistant' ? 'ai' : search.tab;

  // Handle redirects for standalone pages
  useEffect(() => {
    if (rawTab === 'team') {
      void navigate({ to: '/team', replace: true });
    } else if (rawTab === 'tokens') {
      void navigate({ to: '/tokens', replace: true });
    }
  }, [rawTab, navigate]);

  const activeId: TabId = ALL_TABS.some((tab) => tab.id === rawTab) ? (rawTab as TabId) : 'general';
  const isAppearanceView = activeId === 'general' && search.view === 'appearance';

  const setActiveId = (tab: TabId) => {
    void navigate({
      to: '/settings',
      search: tab === 'general' ? {} : ({ tab } as never),
      replace: true,
    });
  };

  const content: Record<TabId, React.ReactNode> = {
    profile: <ProfileSettingsTab />,
    general: isAppearanceView ? <AppearanceEditor /> : <GeneralSettings />,
    notifications: <NotificationsSettings />,
    dns: <DnsSettings />,
    git: (
      <div className="space-y-6">
        <GithubIntegration />
        <GitProviders />
      </div>
    ),
    oauth: <OAuthProvidersList />,
    'chat-apps': <ChatAppsSettings />,
    ai: <AISettings />,
    mcp: <McpSettings />,
    server: <ServerSettingsTab />,
    maintenance: <MaintenancePage />,
    instance: (
      <div className="space-y-6">
        <InstanceInfo />
        <UpdatesPage />
        <MigrationSettings />
      </div>
    ),
  };

  return (
    <div className="space-y-5">
      <PageHeader
        title="Settings"
        description="Manage workspace preferences, developer integrations, AI tooling, and fleet configuration."
      />

      <div
        className={`flex gap-1 overflow-x-auto pb-1 ${aiSidebarOpen ? '2xl:hidden' : 'lg:hidden'}`}
      >
        {ALL_TABS.map((tab) => {
          const isActive = tab.id === activeId;
          return (
            <button
              key={tab.id}
              onClick={() => setActiveId(tab.id)}
              type="button"
              aria-current={isActive ? 'page' : undefined}
              className={`flex h-8 shrink-0 items-center gap-2 rounded-lg px-2.5 font-medium text-[13px] transition-colors ${
                isActive
                  ? 'bg-sidebar-accent text-sidebar-accent-foreground'
                  : 'text-sidebar-foreground/80 hover:bg-sidebar-accent/70 hover:text-sidebar-foreground'
              }`}
            >
              <span
                className={isActive ? 'text-sidebar-accent-foreground' : 'text-muted-foreground'}
              >
                {tab.icon}
              </span>
              {tab.label}
            </button>
          );
        })}
      </div>

      <PageFrame
        railPosition="left"
        hideRailWhenStacked
        rail={
          <nav aria-label="Settings navigation" className="space-y-4">
            <div className="relative">
              <Search className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground" />
              <Input
                type="search"
                id="settings-nav-search"
                name="settings-nav-search"
                autoComplete="off"
                data-1p-ignore="true"
                data-lpignore="true"
                data-form-type="other"
                role="searchbox"
                value={navSearch}
                onChange={(e) => setNavSearch(e.target.value)}
                placeholder="Search settings…"
                aria-label="Search settings"
                className="h-8 rounded-lg bg-sidebar-accent/45 pl-8 text-xs"
              />
            </div>

            {filteredGroups.length === 0 ? (
              <div className="px-2.5 py-4 text-center text-muted-foreground text-xs">
                <p>No matching settings.</p>
                <button
                  type="button"
                  onClick={() => setNavSearch('')}
                  className="mt-1.5 font-medium text-primary hover:underline"
                >
                  Clear search
                </button>
              </div>
            ) : (
              filteredGroups.map((group) => (
                <div key={group.label} className="space-y-0.5">
                  <p className="px-2.5 pb-1 font-medium text-[11px] text-muted-foreground">
                    {group.label}
                  </p>
                  {group.tabs.map((tab) => {
                    const isActive = tab.id === activeId;
                    return (
                      <button
                        key={tab.id}
                        onClick={() => setActiveId(tab.id)}
                        type="button"
                        aria-current={isActive ? 'page' : undefined}
                        className={`flex h-8 w-full items-center gap-2.5 rounded-lg px-2.5 text-left font-medium text-[13px] transition-colors ${
                          isActive
                            ? 'bg-sidebar-accent text-sidebar-accent-foreground'
                            : 'text-sidebar-foreground/80 hover:bg-sidebar-accent/70 hover:text-sidebar-foreground'
                        }`}
                      >
                        <span
                          className={`shrink-0 ${
                            isActive ? 'text-sidebar-accent-foreground' : 'text-muted-foreground'
                          }`}
                        >
                          {tab.icon}
                        </span>
                        <span className="truncate">{tab.label}</span>
                      </button>
                    );
                  })}
                </div>
              ))
            )}
          </nav>
        }
      >
        {content[activeId]}
      </PageFrame>
    </div>
  );
};
