interface PrincipleContent {
  title: string;
  body: string;
}

export const principles: PrincipleContent[] = [
  {
    title: 'Open code, a clear licence',
    body: 'Codedock is published under Apache-2.0. Read the source and licence, modify the software and run it on your own infrastructure under those terms.',
  },
  {
    title: 'Familiar infrastructure',
    body: 'The Go daemon manages Docker workloads and Traefik routing. Databases, volumes and backups use tools you can inspect and operate.',
  },
  {
    title: 'Self-hosting should start simply',
    body: 'The installer configures initial settings and generates local secrets. Create the first owner account in the browser, then add only the integrations you need.',
  },
  {
    title: 'Decisions you can inspect',
    body: 'The repository, documentation and development history are public. Capabilities and limits should be explained with the code that implements them.',
  },
];
