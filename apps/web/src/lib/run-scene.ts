export interface ScenePointer {
  x: number;
  y: number;
  strength: number;
}

export type CreateScene = (
  canvas: HTMLCanvasElement,
  context: CanvasRenderingContext2D
) => { render: (time: number, pointer: ScenePointer) => void };

const stillTime = 6;

export function runScene(canvas: HTMLCanvasElement, createScene: CreateScene, animated: boolean) {
  const context = canvas.getContext('2d');
  if (!context) return () => {};

  const pointer = { x: 0, y: 0, strength: 0 };
  let hovering = false;
  let visible = false;
  let connected = true;
  let frame = 0;
  let previous = 0;
  let elapsed = animated ? 0 : stillTime;
  let scene = createScene(canvas, context);

  const tick = (now: number) => {
    frame = requestAnimationFrame(tick);
    const delta = now - previous;
    previous = now;
    elapsed += Math.min(delta, 100) / 1000;
    pointer.strength += ((hovering ? 1 : 0) - pointer.strength) * Math.min(delta / 200, 1);
    scene.render(elapsed, pointer);
  };

  const refresh = () => {
    if (!connected) return;
    cancelAnimationFrame(frame);
    if (animated && visible) frame = requestAnimationFrame(tick);
    else scene.render(elapsed, pointer);
  };
  const rebuild = () => {
    if (!connected) return;
    scene = createScene(canvas, context);
    refresh();
  };
  const follow = (event: PointerEvent) => {
    const { left, top } = canvas.getBoundingClientRect();
    pointer.x = event.clientX - left;
    pointer.y = event.clientY - top;
    hovering = true;
  };
  const release = () => {
    hovering = false;
  };

  const visibility = new IntersectionObserver(
    ([entry]) => {
      visible = entry.isIntersecting;
      refresh();
    },
    { threshold: 0.15 }
  );
  const size = new ResizeObserver(rebuild);
  visibility.observe(canvas);
  size.observe(canvas);
  document.fonts.load('600 100px Inter').then(rebuild, () => {});
  document.fonts.addEventListener('loadingdone', rebuild);
  canvas.addEventListener('pointermove', follow);
  canvas.addEventListener('pointerleave', release);
  canvas.addEventListener('pointercancel', release);

  return () => {
    connected = false;
    cancelAnimationFrame(frame);
    visibility.disconnect();
    size.disconnect();
    document.fonts.removeEventListener('loadingdone', rebuild);
    canvas.removeEventListener('pointermove', follow);
    canvas.removeEventListener('pointerleave', release);
    canvas.removeEventListener('pointercancel', release);
  };
}
