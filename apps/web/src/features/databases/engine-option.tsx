import { AppLogo } from '#/components/design/app-logo';
import type { AppLogoName } from '#/components/design/app-logo-names';

interface Props {
  name: string;
  logo: AppLogoName;
  selected: boolean;
  timed: boolean;
  paused: boolean;
  onSelect: () => void;
  onTimeUp: () => void;
}

export function EngineOption({ name, logo, selected, timed, paused, onSelect, onTimeUp }: Props) {
  return (
    <button
      type="button"
      aria-pressed={selected}
      onClick={onSelect}
      className={`focus-visible:outline-iris relative flex h-36 flex-col justify-between px-5 py-6 text-left text-[15px] font-[510] transition-colors duration-500 focus-visible:outline-2 focus-visible:-outline-offset-2 md:px-8 ${selected ? 'bg-panel text-snow' : 'bg-night text-fog hover:text-mist'}`}
    >
      <AppLogo
        name={logo}
        className={`size-7 transition-opacity duration-500 ${selected ? '' : 'opacity-60'}`}
      />
      {name}
      {selected && (
        <span
          aria-hidden="true"
          onAnimationEnd={onTimeUp}
          className={`bg-iris absolute inset-x-0 bottom-0 h-px origin-left ${timed ? 'animate-countdown' : ''} ${paused ? '[animation-play-state:paused]' : ''}`}
        />
      )}
    </button>
  );
}
