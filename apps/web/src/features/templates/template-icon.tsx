import { Boxes } from 'lucide-react';
import { AppLogo } from '#/components/design/app-logo';
import { isAppLogoName } from '#/components/design/app-logo-names';

export function TemplateIcon({ id }: { id: string }) {
  return (
    <span className="ease-glide grid size-12 shrink-0 place-items-center rounded-[13px] bg-linear-to-b from-[#1c1d1f] to-[#121314] ring-1 ring-white/8 transition-transform duration-700 ring-inset group-hover:-translate-y-1">
      {isAppLogoName(id) ? (
        <AppLogo name={id} className="size-6" />
      ) : (
        <Boxes aria-hidden="true" className="text-fog size-5" />
      )}
    </span>
  );
}
