import { type AppLogoName, rasterLogoNames } from './app-logo-names';

interface Props {
  name: AppLogoName;
  className?: string;
}

export function AppLogo({ name, className = 'size-4' }: Props) {
  const extension = rasterLogoNames.includes(name) ? 'png' : 'svg';
  return (
    <img
      src={`/logos/${name}.${extension}`}
      alt=""
      decoding="async"
      loading="lazy"
      draggable={false}
      className={`shrink-0 object-contain ${className}`}
    />
  );
}
