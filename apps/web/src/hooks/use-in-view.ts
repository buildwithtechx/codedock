import { useEffect, useRef, useState } from 'react';

interface InViewOptions {
  once?: boolean;
  margin?: string;
}

export function useInView<T extends Element>({
  once = false,
  margin = '0px 0px -12% 0px',
}: InViewOptions = {}) {
  const ref = useRef<T>(null);
  const [inView, setInView] = useState(false);

  useEffect(() => {
    const element = ref.current;
    if (!element) return;
    const observer = new IntersectionObserver(
      ([entry]) => {
        setInView(entry.isIntersecting);
        if (entry.isIntersecting && once) observer.disconnect();
      },
      { rootMargin: margin }
    );
    observer.observe(element);
    return () => observer.disconnect();
  }, [once, margin]);

  return [ref, inView] as const;
}
