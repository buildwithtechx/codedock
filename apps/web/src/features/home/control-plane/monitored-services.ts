import type { AppLogoName } from '#/components/design/app-logo-names';

export interface LogEntry {
  event: string;
  result: string;
}

export interface MonitoredService {
  name: string;
  logo: AppLogoName;
  metric: string;
  points: number[];
  logs: LogEntry[];
}

export const monitoredServices: MonitoredService[] = [
  {
    name: 'storefront',
    logo: 'next',
    metric: 'Requests per minute',
    points: [168, 150, 158, 132, 142, 112, 120, 88, 96, 60, 52, 30],
    logs: [
      { event: 'GET /products', result: '200' },
      { event: 'GET /cart', result: '200' },
      { event: 'POST /checkout', result: '201' },
      { event: 'GET /assets/logo.svg', result: '304' },
    ],
  },
  {
    name: 'api',
    logo: 'go',
    metric: 'Response time',
    points: [70, 84, 62, 96, 88, 116, 104, 132, 124, 146, 140, 152],
    logs: [
      { event: 'GET /v1/orders', result: '12 ms' },
      { event: 'GET /v1/products', result: '8 ms' },
      { event: 'POST /v1/orders', result: '21 ms' },
      { event: 'GET /v1/session', result: '4 ms' },
    ],
  },
  {
    name: 'worker',
    logo: 'node',
    metric: 'Jobs processed',
    points: [150, 96, 148, 88, 140, 74, 134, 66, 122, 58, 112, 44],
    logs: [
      { event: 'send-receipt', result: 'done' },
      { event: 'resize-image', result: 'done' },
      { event: 'sync-inventory', result: 'done' },
      { event: 'send-reminder', result: 'done' },
    ],
  },
  {
    name: 'postgres',
    logo: 'postgres',
    metric: 'Active connections',
    points: [140, 138, 118, 120, 96, 98, 78, 82, 84, 66, 68, 56],
    logs: [
      { event: 'connection authorized', result: 'api' },
      { event: 'checkpoint complete', result: '1.2 s' },
      { event: 'connection authorized', result: 'worker' },
      { event: 'autovacuum orders', result: '0.4 s' },
    ],
  },
  {
    name: 'redis',
    logo: 'redis',
    metric: 'Memory usage',
    points: [164, 152, 140, 128, 116, 104, 150, 138, 126, 114, 102, 90],
    logs: [
      { event: 'GET session:8f3a', result: 'hit' },
      { event: 'SET cart:42', result: 'OK' },
      { event: 'GET product:17', result: 'hit' },
      { event: 'EXPIRE cart:42', result: 'OK' },
    ],
  },
];
