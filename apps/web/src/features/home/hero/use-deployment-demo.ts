import { useEffect, useReducer } from 'react';
import { useReducedMotion } from '#/hooks/use-reduced-motion';
import { deploymentReducer, initialDeployment, phaseDelay } from './deployment-demo';

export function useDeploymentDemo(active: boolean) {
  const reducedMotion = useReducedMotion();
  const [state, dispatch] = useReducer(deploymentReducer, initialDeployment);
  const working = state.phase === 'typing' || state.phase === 'running';
  const playing = active && (working || (state.autoplay && !reducedMotion));

  useEffect(() => {
    if (!playing) return;
    const timer = setTimeout(() => dispatch({ type: 'tick' }), phaseDelay[state.phase]);
    return () => clearTimeout(timer);
  }, [playing, state]);

  return {
    state,
    working,
    deploy: () => dispatch({ type: 'deploy' }),
    restore: (sha: string) => dispatch({ type: 'restore', sha }),
  };
}
