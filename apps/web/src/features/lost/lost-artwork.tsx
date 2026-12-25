import { SceneCanvas } from '#/components/design/scene-canvas';

const loadScene = () => import('./lost-scene').then((module) => module.createLostScene);

export function LostArtwork() {
  return <SceneCanvas loadScene={loadScene} className="absolute inset-0 size-full" />;
}
