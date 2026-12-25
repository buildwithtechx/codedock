import type { AppLogoName } from '#/components/design/app-logo-names';

interface ClientProject {
  client: string;
  project: string;
  services: AppLogoName[];
}

export const clientProjects: ClientProject[] = [
  { client: 'Client A', project: 'Online store', services: ['next', 'postgres', 'redis'] },
  { client: 'Client B', project: 'Company site', services: ['wordpress', 'mysql'] },
  { client: 'Client C', project: 'Booking API', services: ['go', 'postgres'] },
  { client: 'Client D', project: 'Newsletter', services: ['ghost', 'mysql'] },
  { client: 'Client E', project: 'Customer portal', services: ['laravel', 'mysql', 'redis'] },
  { client: 'Client F', project: 'Reporting', services: ['python', 'metabase', 'postgres'] },
];
