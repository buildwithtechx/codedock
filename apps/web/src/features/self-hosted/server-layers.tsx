import { ScrollStory } from '#/components/design/scroll-story';
import type { PageSection } from '#/features/content/page-content';
import { LayerStack } from './layer-stack';

const highlighted = [[4], [3, 2, 1], [0]];
const inlineSection = 1;

export function ServerLayers({ sections }: { sections: PageSection[] }) {
  return (
    <ScrollStory
      sections={sections}
      visualSide="left"
      renderVisual={(active) => <LayerStack highlighted={highlighted[active]} />}
      renderInlineVisual={(index) =>
        index === inlineSection && <LayerStack highlighted={highlighted[index]} />
      }
    />
  );
}
