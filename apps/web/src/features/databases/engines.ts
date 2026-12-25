import type { AppLogoName } from '#/components/design/app-logo-names';

interface Engine {
  name: string;
  logo: AppLogoName;
  connection: string;
}

export const engines: Engine[] = [
  { name: 'PostgreSQL', logo: 'postgres', connection: 'postgresql://app:••••••@postgres:5432/app' },
  { name: 'MySQL', logo: 'mysql', connection: 'mysql://app:••••••@mysql:3306/app' },
  { name: 'MariaDB', logo: 'mariadb', connection: 'mysql://app:••••••@mariadb:3306/app' },
  { name: 'Redis', logo: 'redis', connection: 'redis://:••••••@redis:6379' },
  {
    name: 'MongoDB',
    logo: 'mongodb',
    connection: 'mongodb://app:••••••@mongodb:27017/app?authSource=admin',
  },
  {
    name: 'ClickHouse',
    logo: 'clickhouse',
    connection: 'clickhouse://app:••••••@clickhouse:8123/app',
  },
];

export const connections = engines.map(({ connection }) => connection);
