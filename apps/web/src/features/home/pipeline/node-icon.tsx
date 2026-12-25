import { Box } from 'lucide-react';
import { AppLogo } from '#/components/design/app-logo';
import type { AppLogoName } from '#/components/design/app-logo-names';
import { CodedockMark } from '#/components/icons/codedock-mark';

interface Props {
  depth: 0 | 1 | 2;
  logo?: AppLogoName;
}

export function NodeIcon({ depth, logo }: Props) {
  if (logo) return <AppLogo name={logo} />;
  if (depth === 0) return <CodedockMark className="size-[18px]" />;
  return <Box className="text-fog size-4" />;
}
