import { fireEvent, render, screen } from '@testing-library/react';
import type * as React from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AssistantPage } from '#/features/assistant/assistant-page';

const mockOpenSidebar = vi.fn();
const mockSetPersona = vi.fn();
const mockSelectThread = vi.fn();

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children: React.ReactNode; to: string }) => (
    <a href={to}>{children}</a>
  ),
}));

vi.mock('#/hooks/use-ai', () => ({
  useAiProviderStatus: () => ({
    status: { activeProviderId: null, activeModel: '' },
  }),
}));

vi.mock('#/stores/ai-sidebar-store', () => ({
  useAiSidebarStore: (
    selector: (s: {
      isOpen: boolean;
      openSidebar: () => void;
      setPersona: (id: string) => void;
      selectThread: (id: string) => void;
      threads: Array<{ id: string; title: string; messages: unknown[] }>;
    }) => unknown
  ) =>
    selector({
      isOpen: false,
      openSidebar: mockOpenSidebar,
      setPersona: mockSetPersona,
      selectThread: mockSelectThread,
      threads: [],
    }),
}));

describe('AssistantPage (AI Agents Workspace)', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders single page header, specialist agents, and right rail cards', () => {
    render(<AssistantPage />);

    expect(screen.getByRole('heading', { level: 1, name: 'AI Agents' })).toBeDefined();
    expect(screen.queryByRole('heading', { name: /Put your agents/i })).toBeNull();
    expect(screen.getByText('General Assistant')).toBeDefined();
    expect(screen.getByText('Logs Investigator')).toBeDefined();
    expect(screen.getByText('Security Reviewer')).toBeDefined();
    expect(screen.getByText('DevOps Co-pilot')).toBeDefined();
    expect(screen.getByText('Model provider')).toBeDefined();
    expect(screen.getByText('Recent conversations')).toBeDefined();
    expect(screen.getByText('Quick links')).toBeDefined();
  });

  it('opens co-pilot pre-selected on clicked specialist persona', () => {
    render(<AssistantPage />);

    fireEvent.click(screen.getByRole('button', { name: /Logs Investigator/i }));

    expect(mockSetPersona).toHaveBeenCalledWith('logs');
    expect(mockOpenSidebar).toHaveBeenCalledTimes(1);
  });

  it('triggers assistant co-pilot drawer on header button click', () => {
    render(<AssistantPage />);

    fireEvent.click(screen.getByRole('button', { name: /Open co-pilot/i }));

    expect(mockOpenSidebar).toHaveBeenCalledTimes(1);
  });

  it('renders interactive preview examples with tab switching', () => {
    render(<AssistantPage />);

    expect(screen.getByText('Explore an example')).toBeDefined();
    expect(screen.getByRole('tab', { name: /Deploy/i })).toBeDefined();
    expect(screen.getByRole('tab', { name: /Investigate/i })).toBeDefined();
    expect(screen.getByRole('tab', { name: /Automate/i })).toBeDefined();

    fireEvent.click(screen.getByRole('tab', { name: /Investigate/i }));
    expect(screen.getByText('The latest deploy failed. Find the cause and fix it.')).toBeDefined();

    fireEvent.click(screen.getByRole('tab', { name: /Automate/i }));
    expect(
      screen.getByText('When my app goes down, investigate and send me a report.')
    ).toBeDefined();
  });
});
