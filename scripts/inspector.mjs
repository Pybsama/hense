import http from 'node:http';
import { inspect, isShare } from './chat.mjs';
let active = 0;
http.createServer(async (req, res) => {
    const { pathname, searchParams } = new URL(req.url, 'http://inspector');
    const url = searchParams.get('url');
    if (!isShare(url) || !['/preview', '/check'].includes(pathname)) {
        res.writeHead(400).end();
        return;
    }
    if (active >= 2) {
        res.writeHead(429).end();
        return;
    }
    const cancel = new AbortController();
    res.on('close', () => cancel.abort());
    active++;
    try {
        const result = await inspect(
            url,
            pathname === '/preview',
            cancel.signal,
            (canonical) => res.setHeader('X-Source', canonical),
            req.headers['x-expected-source'],
        );
        res.setHeader('Content-Type', 'application/json');
        res.end(JSON.stringify(result));
    } catch (e) {
        console.warn('Share unavailable', e.name);
        res.writeHead(422).end();
    } finally {
        active--;
    }
}).listen(8080);
