import { AppLogo } from '#/components/design/app-logo';
import type { AppLogoName } from '#/components/design/app-logo-names';

interface Props {
  logo: AppLogoName;
  wave: number;
  delay: number;
}

function waveAnimation(wave: number) {
  if (wave === 0) return '';
  return wave % 2 === 0 ? 'animate-press-a' : 'animate-press-b';
}

export function TemplateKey({ logo, wave, delay }: Props) {
  return (
    <span
      className={`pointer-events-auto shrink-0 ${waveAnimation(wave)}`}
      style={{ animationDelay: `${delay}ms` }}
    >
      <span className="ease-spring grid size-12 place-items-center rounded-xl bg-linear-to-b from-[#17181a] to-[#0c0d0e] shadow-[inset_0_1px_0_rgb(255_255_255/0.08),0_4px_10px_#050506] transition duration-500 hover:translate-y-1 hover:scale-94 hover:brightness-150 hover:duration-100 sm:size-[62px]">
        <AppLogo name={logo} className="size-[22px]" />
      </span>
    </span>
  );
}
