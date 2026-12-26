import {createServer} from 'node:http';
import {readFile} from 'node:fs/promises';

// 只提供图库页面和资源，不公开仓库、后端源码或本地配置。
const types = {html: 'text/html; charset=utf-8', js: 'text/javascript; charset=utf-8', webp: 'image/webp'};
const pages = new Set(['/index.html', '/data.js', '/data-portrait.js', '/data-anime.js']);
const asset = /^\/assets\/(?:anime\/|portrait\/)?(?:thumbs|img)\/[\w-]+\.webp$/;
createServer(async (req, res) => {
  const path = req.url.split('?')[0] || '/';
  const file = path === '/' ? '/index.html' : path;
  if (req.headers.host !== '127.0.0.1:5173' || !['GET','HEAD'].includes(req.method) || !(pages.has(file) || asset.test(file))) {
    res.writeHead(404).end();
    return;
  }
  try {
    const data = await readFile(new URL('..' + file, import.meta.url));
    res.writeHead(200, {'Content-Type': types[file.split('.').pop()], 'Referrer-Policy': 'no-referrer', 'X-Content-Type-Options': 'nosniff'});
    res.end(data);
  } catch {
    res.writeHead(404).end();
  }
}).listen(5173, '127.0.0.1', () => console.log('http://127.0.0.1:5173'));
