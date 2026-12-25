import { useEffect, useRef, useState } from 'react';
import { trackInstallCopy } from '../lib/analytics';
import { installCommand } from '../lib/product-links';

export function useInstallCopy(source: string) {
  const [status, setStatus] = useState<'idle' | 'copied' | 'failed'>('idle');
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);
  const copy = async () => {
    clearTimeout(timer.current);
    try {
      await navigator.clipboard.writeText(installCommand);
      setStatus('copied');
      trackInstallCopy(source, installCommand);
    } catch {
      setStatus('failed');
    }
    timer.current = setTimeout(() => setStatus('idle'), 3000);
  };
  return { status, copy };
}
