import { SceneCanvas } from '#/components/design/scene-canvas';

const loadScene = () => import('./harbor-scene').then((module) => module.createHarborScene);

export function HarborArtwork() {
  return <SceneCanvas loadScene={loadScene} className="block aspect-[100/29] w-full" />;
}
