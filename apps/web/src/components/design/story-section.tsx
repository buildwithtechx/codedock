import type { PageSection } from '#/features/content/page-content';
import { PointList } from './point-list';

export function StorySection({ section }: { section: PageSection }) {
  return (
    <>
      <h2 className="text-snow text-[26px] leading-8 font-[590] tracking-[-0.3px] text-balance md:text-[32px] md:leading-10">
        {section.title}
      </h2>
      <p className="text-fog mt-4 text-[17px] leading-7">{section.body}</p>
      <PointList points={section.points} />
    </>
  );
}
