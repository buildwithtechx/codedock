import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { ActionRun, ActionRunner, ActionWorkflow } from '#/interfaces/actions';
import { actionsService } from '#/services/actions';
import { ActionsHome } from '#/features/actions/actions-home';

function renderWithClient(ui: ReactNode) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(<QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>);
}

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to, ...props }: { children?: ReactNode; to?: string }) => (
    <a href={to} {...props}>
      {children}
    </a>
  ),
}));

const mockWorkflows: ActionWorkflow[] = [
  {
    id: 'wf-build',
    name: 'Build and Verify',
    description: 'Unit and end-to-end tests',
    trigger: 'push',
    yaml: 'name: CI\non: [push]\njobs:\n  test:\n    runs-on: ubuntu-latest\n',
    enabled: true,
    createdAt: '2026-10-16T10:00:00Z',
    updatedAt: '2026-10-16T10:00:00Z',
  },
];

const mockRuns: ActionRun[] = [
  {
    id: 'run-1',
    workflowId: 'wf-build',
    name: 'Build and Verify',
    number: 1,
    status: 'ready',
    triggeredBy: 'admin',
    runnerId: 'runner-1',
    logs: 'Done',
    durationSeconds: 12,
    createdAt: '2026-10-16T10:00:00Z',
    updatedAt: '2026-10-16T10:00:12Z',
  },
];

const mockRunners: ActionRunner[] = [
  {
    id: 'runner-1',
    name: 'Ubuntu 22.04 Fast',
    mode: 'container',
    image: 'catthehacker/ubuntu:act-22.04',
    status: 'online',
    labels: ['ubuntu-latest'],
    enabled: true,
    createdAt: '2026-10-16T10:00:00Z',
    updatedAt: '2026-10-16T10:00:00Z',
  },
];

describe('ActionsHome', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders actions dashboard with runs, workflows, and runners count', () => {
    renderWithClient(
      <ActionsHome
        initialWorkflows={mockWorkflows}
        initialRuns={mockRuns}
        initialRunners={mockRunners}
      />
    );

    expect(screen.getByRole('heading', { name: /^Actions$/i })).toBeDefined();
    expect(screen.getByRole('tab', { name: /workflows/i })).toBeDefined();
    expect(screen.getByRole('tab', { name: /^runs/i })).toBeDefined();
    expect(screen.getByRole('tab', { name: /^runners/i })).toBeDefined();
  });

  it('navigates to run workspace on run click', async () => {
    renderWithClient(
      <ActionsHome
        initialWorkflows={mockWorkflows}
        initialRuns={mockRuns}
        initialRunners={mockRunners}
      />
    );

    const runsTabButton = screen.getByRole('tab', { name: /^runs/i });
    fireEvent.mouseDown(runsTabButton);

    const runCard = await screen.findByText('Build and Verify');
    fireEvent.click(runCard);

    expect(await screen.findByText('Back to Actions Overview')).toBeDefined();
    expect(screen.getByText('#1')).toBeDefined();
  });

  it('renders link to create new workflow', () => {
    renderWithClient(
      <ActionsHome
        initialWorkflows={mockWorkflows}
        initialRuns={mockRuns}
        initialRunners={mockRunners}
      />
    );

    const newLink = screen.getByRole('link', { name: /new workflow/i });
    expect(newLink.getAttribute('href')).toBe('/actions/new');
  });

  it('allows deleting a workflow', async () => {
    vi.spyOn(actionsService, 'deleteWorkflow').mockResolvedValue();
    renderWithClient(
      <ActionsHome
        initialWorkflows={mockWorkflows}
        initialRuns={mockRuns}
        initialRunners={mockRunners}
      />
    );

    const deleteBtn = screen.getByRole('button', { name: /delete workflow build and verify/i });
    fireEvent.click(deleteBtn);

    await waitFor(() => {
      expect(actionsService.deleteWorkflow).toHaveBeenCalledWith('wf-build');
    });
  });

  it('allows deleting a runner', async () => {
    vi.spyOn(actionsService, 'deleteRunner').mockResolvedValue();
    renderWithClient(
      <ActionsHome
        initialWorkflows={mockWorkflows}
        initialRuns={mockRuns}
        initialRunners={mockRunners}
      />
    );

    const runnersTabButton = screen.getByRole('tab', { name: /^runners/i });
    fireEvent.mouseDown(runnersTabButton);

    const deleteBtn = await screen.findByRole('button', {
      name: /delete runner ubuntu 22\.04 fast/i,
    });
    fireEvent.click(deleteBtn);

    await waitFor(() => {
      expect(actionsService.deleteRunner).toHaveBeenCalledWith('runner-1');
    });
  });
});
