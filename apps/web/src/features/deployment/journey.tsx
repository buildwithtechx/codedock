import { ScrollStory } from '#/components/design/scroll-story';
import type { PageSection } from '#/features/content/page-content';
import { BuilderWindow } from './builder-window';
import { EnvironmentWindow } from './environment-window';
import { ServiceWindow } from './service-window';

const visuals = [BuilderWindow, EnvironmentWindow, ServiceWindow];

function visualState(index: number, active: number) {
  if (index === active) return '';
  return index < active ? '-translate-y-6 opacity-0' : 'translate-y-6 opacity-0';
}

export function Journey({ sections }: { sections: PageSection[] }) {
  return (
    <ScrollStory
      sections={sections}
      renderVisual={(active) => (
        <div className="grid items-center">
          {visuals.map((Visual, index) => (
            <div
              key={sections[index].title}
              className={`ease-glide col-start-1 row-start-1 transition-[opacity,transform] duration-700 ${visualState(index, active)}`}
            >
              <Visual />
            </div>
          ))}
        </div>
      )}
      renderInlineVisual={(index) => {
        const Visual = visuals[index];
        return <Visual />;
      }}
    />
  );
}
