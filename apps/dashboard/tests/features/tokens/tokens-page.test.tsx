import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, fireEvent } from '@testing-library/react';
import type * as React from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { TokensLayout } from '#/features/tokens/tokens-page';

const mockNavigate = vi.fn();
let currentSearch = { tab: 'private-keys' };
let mockCloudMode = false;

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => mockNavigate,
  useRouterState: ({
    select,
  }: {
    select: (s: { location: { search: typeof currentSearch } }) => unknown;
  }) => select({ location: { search: currentSearch } }),
  Link: ({ children, to, ...props }: { children: React.ReactNode; to: string }) => (
    <a href={to} {...props}>
      {children}
    </a>
  ),
}));

vi.mock('#/hooks/use-settings', () => ({
  useGetPublicSettings: () => ({ data: { data: { cloudMode: mockCloudMode } } }),
}));

vi.mock('#/hooks/use-managed', () => ({
  useManagedCredentials: () => ({ data: [], isLoading: false }),
  useCreateManagedCredential: () => ({ mutate: vi.fn(), isPending: false }),
  useDeleteManagedCredential: () => ({ mutate: vi.fn(), isPending: false }),
}));

vi.mock('#/hooks/use-profile', () => ({
  useListTokens: () => ({ data: { data: [] }, isLoading: false }),
  useCreateToken: () => ({ mutate: vi.fn(), isPending: false }),
  useDeleteToken: () => ({ mutate: vi.fn(), isPending: false }),
}));

vi.mock('#/hooks/use-canvas', () => ({
  useListCanvasSummaries: () => ({ data: { data: [] } }),
}));

vi.mock('#/hooks/use-organizations', () => ({
  useListOrganizations: () => ({
    data: [{ id: 'org-test-1', name: 'Solomon Team' }],
    isLoading: false,
  }),
}));

vi.mock('#/stores/organization-store', () => ({
  useOrganizationStore: (selector: (s: { activeOrganizationId: string }) => unknown) =>
    selector({ activeOrganizationId: 'org-test-1' }),
}));

describe('TokensLayout (Right Sidebar Navigation)', () => {
  let queryClient: QueryClient;

  beforeEach(() => {
    queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    vi.clearAllMocks();
    currentSearch = { tab: 'private-keys' };
    mockCloudMode = false;
  });

  const renderComponent = () =>
    render(
      <QueryClientProvider client={queryClient}>
        <TokensLayout />
      </QueryClientProvider>
    );

  it('hides Cloud Tokens in self-hosted mode and renders remaining four tabs', () => {
    renderComponent();

    expect(screen.getByText('Keys & Tokens')).toBeDefined();
    expect(screen.getAllByText('Private Keys').length).toBeGreaterThan(0);
    expect(screen.queryByText('Cloud Tokens')).toBeNull();
    expect(screen.getAllByText('Integration Tokens').length).toBeGreaterThan(0);
    expect(screen.getAllByText('Cloud-Init Scripts').length).toBeGreaterThan(0);
    expect(screen.getAllByText('API Tokens').length).toBeGreaterThan(0);
  });

  it('shows Cloud Tokens and navigates in cloud mode', () => {
    mockCloudMode = true;
    renderComponent();

    expect(screen.getAllByText('Cloud Tokens').length).toBeGreaterThan(0);
    const cloudTokensBtn = screen.getAllByRole('button', { name: /Cloud Tokens/i })[0];
    fireEvent.click(cloudTokensBtn);

    expect(mockNavigate).toHaveBeenCalledWith({
      to: '/tokens',
      search: { tab: 'cloud-tokens' },
      replace: true,
    });
  });

  it('renders private keys tab content by default', () => {
    renderComponent();

    expect(screen.getByText('New private key')).toBeDefined();
    expect(
      screen.getByText(
        'No private keys found. Add an SSH private key to connect to destination servers.'
      )
    ).toBeDefined();
  });

  it('navigates when clicking a right rail tab', () => {
    renderComponent();

    const integrationTokensBtn = screen.getAllByRole('button', { name: /Integration Tokens/i })[0];
    fireEvent.click(integrationTokensBtn);

    expect(mockNavigate).toHaveBeenCalledWith({
      to: '/tokens',
      search: { tab: 'integration-tokens' },
      replace: true,
    });
  });
});
