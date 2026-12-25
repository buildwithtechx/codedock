export const stages = ['Clone', 'Build', 'Start', 'Health check', 'Route traffic'];

export const logLines = [
  { stage: 0, text: 'Cloning acme/storefront' },
  { stage: 0, text: 'Checked out main at 9f2c1ab' },
  { stage: 1, text: 'Building from Dockerfile' },
  { stage: 1, text: 'Installing dependencies' },
  { stage: 1, text: 'Image storefront:9f2c1ab ready' },
  { stage: 2, text: 'Starting container' },
  { stage: 3, text: 'GET /health 200' },
  { stage: 4, text: 'Routing shop.example.com' },
  { stage: 4, text: 'Deployment complete' },
];
