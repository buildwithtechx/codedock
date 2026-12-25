import { useEffect, useRef, useState } from 'react';
import { trackInstallCopy } from '../lib/analytics';
import { installCommand } from '../lib/product-links';

async function writeCommand() {
  try {
    await navigator.clipboard.writeText(installCommand);
    return true;
  } catch {
    return false;
  }
}

export function useInstallCopy(source: string) {
  const [status, setStatus] = useState<'idle' | 'copied' | 'failed'>('idle');
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const attempt = useRef(0);

  useEffect(
    () => () => {
      attempt.current += 1;
      clearTimeout(timer.current);
    },
    []
  );

  const copy = async () => {
    attempt.current += 1;
    const current = attempt.current;
    clearTimeout(timer.current);
    const copied = await writeCommand();
    if (copied) trackInstallCopy(source, installCommand);
    if (current !== attempt.current) return;
    setStatus(copied ? 'copied' : 'failed');
    timer.current = setTimeout(() => setStatus('idle'), 3000);
  };
  return { status, copy };
}
