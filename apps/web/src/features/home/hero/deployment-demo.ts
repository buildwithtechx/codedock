export interface Release {
  message: string;
  sha: string;
}

type Phase = 'idle' | 'typing' | 'running' | 'live';

export interface DeploymentState {
  phase: Phase;
  typed: number;
  step: number;
  releases: Release[];
  currentSha: string;
  launches: number;
  autoplay: boolean;
}

export type DeploymentAction =
  { type: 'tick' } | { type: 'deploy' } | { type: 'restore'; sha: string };

export const deployCommand = 'git push origin main';

export const stages = [
  { name: 'Inspect', time: '1s' },
  { name: 'Build', time: '24s' },
  { name: 'Launch', time: '6s' },
  { name: 'Expose', time: '2s' },
  { name: 'Live', time: '33s' },
];

const history: Release[] = [
  { message: 'Add checkout page', sha: '9f2c1ab' },
  { message: 'Speed up uploads', sha: '4be07d3' },
  { message: 'Update pricing', sha: '1a88e5c' },
  { message: 'Improve product search', sha: 'c70d4f2' },
  { message: 'Add order emails', sha: 'e31b96a' },
];

const visibleReleases = 3;

export const initialDeployment: DeploymentState = {
  phase: 'idle',
  typed: deployCommand.length,
  step: stages.length,
  releases: history.slice(0, visibleReleases),
  currentSha: history[0].sha,
  launches: 0,
  autoplay: true,
};

export const phaseDelay: Record<Phase, number> = {
  idle: 1400,
  typing: 55,
  running: 850,
  live: 6500,
};

function release(state: DeploymentState): DeploymentState {
  const next = history[(visibleReleases + state.launches) % history.length];
  return {
    ...state,
    phase: 'live',
    step: stages.length,
    releases: [next, ...state.releases].slice(0, visibleReleases),
    currentSha: next.sha,
    launches: state.launches + 1,
  };
}

function advance(state: DeploymentState): DeploymentState {
  if (state.phase === 'typing') {
    return state.typed < deployCommand.length
      ? { ...state, typed: state.typed + 1 }
      : { ...state, phase: 'running' };
  }
  if (state.phase === 'running') {
    return state.step + 1 < stages.length ? { ...state, step: state.step + 1 } : release(state);
  }
  return { ...state, phase: 'typing', typed: 0, step: 0 };
}

export function deploymentReducer(
  state: DeploymentState,
  action: DeploymentAction
): DeploymentState {
  switch (action.type) {
    case 'tick':
      return advance(state);
    case 'deploy':
      return { ...state, phase: 'typing', typed: 0, step: 0, autoplay: true };
    case 'restore':
      return {
        ...state,
        phase: 'idle',
        typed: deployCommand.length,
        step: stages.length,
        currentSha: action.sha,
        autoplay: false,
      };
  }
}
