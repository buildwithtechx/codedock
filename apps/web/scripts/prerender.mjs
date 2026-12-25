import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { createServer } from 'vite';

process.env.NODE_ENV = 'production';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const outDir = resolve(root, process.argv[2] ?? 'dist');
const headTags = /^(?:<title>.*?<\/title>|<(?:meta|link)\b[^>]*>)+/s;
const templateTags = /\s*(?:<title>.*?<\/title>|<meta\s+name="description"[^>]*>)/gs;
const notFoundTitle = 'This page is lost at sea.';
const emptyRoot = '<div id="root"></div>';

function collectChunks(manifest, key, chunks = new Set()) {
  const entry = manifest[key];
  if (!entry || entry.isEntry || chunks.has(entry.file)) return chunks;
  chunks.add(entry.file);
  for (const dependency of entry.imports ?? []) collectChunks(manifest, dependency, chunks);
  return chunks;
}

function routeSource(path) {
  if (path === '/') return 'src/routes/index.tsx';
  if (path.startsWith('/templates/')) return 'src/routes/templates/$templateId.tsx';
  return `src/routes${path}.tsx`;
}

function preloadLinks(manifest, path) {
  const source = routeSource(path);
  const nested = source.replace(/\.tsx$/, '/index.tsx');
  const keys = Object.keys(manifest).filter(
    (key) => key.startsWith(`${source}?`) || key.startsWith(`${nested}?`)
  );
  if (keys.length === 0) throw new Error(`No route chunk found for ${path}`);
  const chunks = new Set(keys.flatMap((key) => [...collectChunks(manifest, key)]));
  return [...chunks]
    .map((file) => `<link rel="modulepreload" crossorigin href="/${file}">`)
    .join('');
}

function composePage(template, path, markup, preloads) {
  const head = markup.match(headTags)?.[0];
  if (!head) throw new Error(`No head tags rendered for ${path}`);
  return template
    .replace(templateTags, '')
    .replace('</head>', () => `${head}${preloads}</head>`)
    .replace(
      emptyRoot,
      () => `<div id="root" data-prerendered="${path}">${markup.slice(head.length)}</div>`
    );
}

const [template, sitemap, manifestSource] = await Promise.all([
  readFile(join(outDir, 'index.html'), 'utf8'),
  readFile(join(outDir, 'sitemap.xml'), 'utf8'),
  readFile(join(outDir, '.vite', 'manifest.json'), 'utf8'),
]);
if (!template.includes(emptyRoot)) throw new Error('Run vite build before prerendering');

const manifest = JSON.parse(manifestSource);
const paths = [...sitemap.matchAll(/<loc>(.*?)<\/loc>/g)].map(([, url]) => new URL(url).pathname);
const server = await createServer({
  root,
  mode: 'production',
  appType: 'custom',
  logLevel: 'error',
  server: { middlewareMode: true, hmr: false, watch: null },
});

try {
  const { renderPage } = await server.ssrLoadModule('/src/entry-prerender.tsx');
  for (const path of paths) {
    const page = composePage(
      template,
      path,
      await renderPage(path),
      preloadLinks(manifest, path)
    );
    const file = join(outDir, path === '/' ? 'index.html' : `${path}.html`);
    await mkdir(dirname(file), { recursive: true });
    await writeFile(file, page);
  }
  const notFoundMarkup = await renderPage('/404');
  const { createMeta } = await server.ssrLoadModule('/src/lib/seo.ts');
  const [{ title }] = createMeta({ title: 'Page not found' });
  const safeTitle = title.replaceAll('&', '&amp;').replaceAll('<', '&lt;');
  const notFoundHead = `<title>${safeTitle}</title><meta name="robots" content="noindex">`;
  if (!notFoundMarkup.includes(notFoundTitle)) throw new Error('The not-found page did not render');
  await writeFile(
    join(outDir, '404.html'),
    template
      .replace(templateTags, '')
      .replace('</head>', () => `${notFoundHead}</head>`)
      .replace(
        emptyRoot,
        () => `<div id="root" data-prerendered="404">${notFoundMarkup.replace(headTags, '')}</div>`
      )
  );
} finally {
  await server.close();
}
console.log(`prerendered ${paths.length} pages into ${outDir}`);
