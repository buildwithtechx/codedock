import { useEffect, useState } from 'react';
import { useReducedMotion } from './use-reduced-motion';

export function useSequence(length: number, interval: number, active: boolean) {
  const reducedMotion = useReducedMotion();
  const [step, setStep] = useState(0);

  useEffect(() => {
    if (!active || reducedMotion) return;
    const timer = setInterval(() => setStep((current) => (current + 1) % length), interval);
    return () => clearInterval(timer);
  }, [active, interval, length, reducedMotion]);

  return reducedMotion ? length - 1 : step;
}
