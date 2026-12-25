import { Box, GitBranch, Globe, Link2, MoreHorizontal, Server } from 'lucide-react';
import { AppLogo } from '#/components/design/app-logo';
import { Pill } from '#/components/design/pill';
import type { DeploymentState } from './deployment-demo';
import { ProductSidebar } from './product-sidebar';
import { ReleaseList } from './release-list';

const properties = [
  { icon: GitBranch, label: 'main' },
  { icon: Globe, label: 'shop.example.com' },
  { icon: Server, label: 'fra-1' },
];

interface Props {
  state: DeploymentState;
  onRestore: (sha: string) => void;
}

export function ProductWindow({ state, onRestore }: Props) {
  return (
    <div className="animate-rise text-mist absolute inset-0 flex overflow-hidden rounded-[20px] border border-white/8 bg-[#101112] p-1.5 text-sm shadow-[0_12px_64px_#08090a] [animation-delay:560ms] md:p-2">
      <ProductSidebar />
      <div className="min-w-0 flex-1 rounded-xl border border-white/8 bg-[#0f1011] bg-[radial-gradient(300px_at_0_0,rgb(255_255_255/0.03),transparent)]">
        <div className="text-fog flex h-12 items-center justify-between border-b border-white/5 px-4.5">
          <span className="text-mist flex items-center gap-2.5">
            <Box className="text-fog size-[15px]" />
            Production
            <span className="text-haze">›</span>
            <AppLogo name="next" />
            <span className="text-snow">storefront</span>
          </span>
          <span className="flex gap-3.5">
            <Link2 className="size-[15px]" />
            <MoreHorizontal className="size-[15px]" />
          </span>
        </div>
        <div className="flex justify-between gap-2.5 px-3 py-[9px]">
          <span className="flex gap-1.5">
            <Pill active>Overview</Pill>
            <Pill>Deployments</Pill>
            <Pill>Logs</Pill>
            <Pill className="max-md:hidden">Metrics</Pill>
          </span>
          <span className="hidden gap-1.5 lg:flex">
            <Pill>Open site</Pill>
            <Pill>Terminal</Pill>
          </span>
        </div>
        <div className="max-w-[840px] px-5 pt-8 text-[15px] md:pt-[42px] md:pr-6 md:pl-[clamp(24px,9vw,138px)]">
          <span className="grid size-11 place-items-center rounded-[9px] bg-white/7">
            <AppLogo name="next" className="size-6" />
          </span>
          <h2 className="text-snow mt-4.5 text-2xl font-[590]">storefront</h2>
          <p className="mt-1.5">Next.js application, built from the main branch</p>
          <div className="mt-5 flex flex-wrap gap-x-5.5 gap-y-2.5 text-sm">
            <span className="flex items-center gap-2">
              <span className="bg-live before:bg-live relative size-2 rounded-full before:absolute before:inset-0 before:animate-ping before:rounded-full" />
              Running
            </span>
            {properties.map(({ icon: Icon, label }) => (
              <span key={label} className="flex items-center gap-2">
                <Icon className="text-fog size-[15px]" />
                {label}
              </span>
            ))}
          </div>
          <p className="text-fog mt-6.5 text-[13px]">Connected services</p>
          <div className="mt-3 flex gap-5.5 text-sm">
            <span className="flex items-center gap-2">
              <AppLogo name="postgres" className="size-[15px]" />
              postgres
            </span>
            <span className="flex items-center gap-2">
              <AppLogo name="redis" className="size-[15px]" />
              redis
            </span>
          </div>
          <ReleaseList
            releases={state.releases}
            currentSha={state.currentSha}
            animated={state.launches > 0}
            onRestore={onRestore}
          />
        </div>
      </div>
    </div>
  );
}
