import { useNavigate, useRouterState } from '@tanstack/react-router';
import { Blocks, Cloud, KeyRound, ScrollText, ShieldCheck } from 'lucide-react';
import type * as React from 'react';
import { PageFrame } from '#/components/layout/page-frame';
import { PageHeader } from '#/components/layout/page-header';
import { ApiKeysList } from '#/features/users/api-keys-list';
import { useGetPublicSettings } from '#/hooks/use-settings';
import { useAiSidebarStore } from '#/stores/ai-sidebar-store';
import { CloudInitTab } from './cloud-init-tab';
import { CloudTokensTab } from './cloud-tokens-tab';
import { IntegrationTokensTab } from './integration-tokens-tab';
import { PrivateKeysTab } from './private-keys-tab';

export type TokensTabId =
  'private-keys' | 'cloud-tokens' | 'integration-tokens' | 'cloud-init' | 'api-tokens';

interface TokensTabItem {
  id: TokensTabId;
  label: string;
  icon: React.ReactNode;
}

const TOKEN_TABS: TokensTabItem[] = [
  { id: 'private-keys', label: 'Private Keys', icon: <KeyRound className="h-4 w-4" /> },
  { id: 'cloud-tokens', label: 'Cloud Tokens', icon: <Cloud className="h-4 w-4" /> },
  { id: 'integration-tokens', label: 'Integration Tokens', icon: <Blocks className="h-4 w-4" /> },
  { id: 'cloud-init', label: 'Cloud-Init Scripts', icon: <ScrollText className="h-4 w-4" /> },
  { id: 'api-tokens', label: 'API Tokens', icon: <ShieldCheck className="h-4 w-4" /> },
];

export function TokensLayout() {
  const navigate = useNavigate();
  const aiSidebarOpen = useAiSidebarStore((s) => s.isOpen);
  const { data: publicRes } = useGetPublicSettings();
  const isCloud = publicRes?.data?.cloudMode ?? false;
  const search = useRouterState({
    select: (state) => state.location.search as { tab?: string },
  });

  const visibleTabs = isCloud ? TOKEN_TABS : TOKEN_TABS.filter((t) => t.id !== 'cloud-tokens');
  const rawTab = search.tab as TokensTabId;
  const activeTab: TokensTabId = visibleTabs.some((t) => t.id === rawTab) ? rawTab : 'private-keys';

  const setActiveTab = (tab: TokensTabId) => {
    void navigate({
      to: '/tokens',
      search: { tab },
      replace: true,
    });
  };

  const content: Record<TokensTabId, React.ReactNode> = {
    'private-keys': <PrivateKeysTab />,
    'cloud-tokens': <CloudTokensTab />,
    'integration-tokens': <IntegrationTokensTab />,
    'cloud-init': <CloudInitTab />,
    'api-tokens': <ApiKeysList />,
  };

  return (
    <div className="space-y-5">
      <PageHeader
        title="Keys & Tokens"
        description={
          isCloud
            ? 'Manage SSH keys, cloud provider credentials, integration tokens, bootstrap scripts, and API access.'
            : 'Manage SSH keys, integration tokens, bootstrap scripts, and API access.'
        }
      />

      {/* Mobile / Stacked Tab Scroller */}
      <div
        className={`flex gap-1 overflow-x-auto pb-1 ${aiSidebarOpen ? '2xl:hidden' : 'lg:hidden'}`}
      >
        {visibleTabs.map((tab) => {
          const isActive = tab.id === activeTab;
          return (
            <button
              key={tab.id}
              onClick={() => setActiveTab(tab.id)}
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
          <nav aria-label="Keys and tokens navigation" className="space-y-0.5">
            <p className="px-2.5 pb-1 font-medium text-[11px] text-muted-foreground">Credentials</p>
            {visibleTabs.map((tab) => {
              const isActive = tab.id === activeTab;
              return (
                <button
                  key={tab.id}
                  onClick={() => setActiveTab(tab.id)}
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
          </nav>
        }
      >
        {content[activeTab]}
      </PageFrame>
    </div>
  );
}
