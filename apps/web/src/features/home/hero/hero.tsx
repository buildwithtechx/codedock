import { ButtonLink } from '#/components/design/button-link';
import { useInView } from '#/hooks/use-in-view';
import { productLinks } from '#/lib/product-links';
import { DeployPanel } from './deploy-panel';
import { HeroHeadline } from './hero-headline';
import { InlineInstall } from './inline-install';
import { ProductWindow } from './product-window';
import { useDeploymentDemo } from './use-deployment-demo';

const backdrops = [
  'inset-x-[47px] -top-[18px] border-white/2 [animation-delay:900ms]',
  'inset-x-[27px] -top-[13px] border-white/4 [animation-delay:780ms]',
  'inset-x-3 -top-[7px] border-white/6 [animation-delay:660ms]',
];

export function Hero() {
  const [stageRef, inView] = useInView<HTMLDivElement>();
  const demo = useDeploymentDemo(inView);

  return (
    <section className="mx-auto max-w-[1392px] px-4 pt-16 md:px-6 md:pt-[clamp(90px,11vw,158px)]">
      <div className="px-2 md:px-[30px]">
        <HeroHeadline />
        <div className="animate-rise mt-8 flex flex-wrap items-center gap-3 [animation-delay:420ms] md:mt-10">
          <ButtonLink href={productLinks.installation}>Get started</ButtonLink>
          <ButtonLink href={productLinks.github} variant="quiet">
            View on GitHub
          </ButtonLink>
          <InlineInstall />
        </div>
      </div>
      <div ref={stageRef} className="relative mt-14 h-[740px] md:mx-3 md:mt-22 md:h-[720px]">
        {backdrops.map((position) => (
          <div
            key={position}
            aria-hidden="true"
            className={`animate-pop absolute h-[300px] rounded-[20px] border ${position}`}
          />
        ))}
        <ProductWindow state={demo.state} onRestore={demo.restore} />
        <div
          aria-hidden="true"
          className="to-night pointer-events-none absolute -inset-x-10 -bottom-0.5 h-[340px] bg-linear-to-b from-transparent to-88% md:h-[420px]"
        />
        <DeployPanel state={demo.state} working={demo.working} onDeploy={demo.deploy} />
      </div>
    </section>
  );
}
