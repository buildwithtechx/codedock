import { useEffect, useRef } from 'react';

type Range = 'through' | 'entering' | 'pinned';

const headerHeight = 73;

function measure(element: Element, range: Range) {
  const { top, height } = element.getBoundingClientRect();
  const viewport = window.innerHeight;
  if (range === 'pinned') {
    return (headerHeight - top) / Math.max(height - viewport + headerHeight, 1);
  }
  if (range === 'through') return (viewport - top) / (viewport * 0.8);

  const start = viewport * 0.75;
  const remaining = document.documentElement.scrollHeight - viewport - window.scrollY;
  const end = Math.max(viewport * 0.3, top - remaining + 40);
  return (start - top) / Math.max(start - end, 1);
}

export function useScrollProgress<T extends HTMLElement>(
  range: Range = 'through',
  onProgress?: (progress: number) => void
) {
  const ref = useRef<T>(null);

  useEffect(() => {
    const element = ref.current;
    if (!element) return;
    let frame = 0;
    const update = () => {
      frame = 0;
      const progress = Math.min(Math.max(measure(element, range), 0), 1);
      element.style.setProperty('--progress', progress.toFixed(4));
      onProgress?.(progress);
    };
    const schedule = () => {
      if (!frame) frame = requestAnimationFrame(update);
    };
    update();
    window.addEventListener('scroll', schedule, { passive: true });
    window.addEventListener('resize', schedule);
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener('scroll', schedule);
      window.removeEventListener('resize', schedule);
    };
  }, [range, onProgress]);

  return ref;
}
