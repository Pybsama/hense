// The inspector has no Internet route. Only tunnel HTTPS to known provider hosts.
import http from 'node:http';
import net from 'node:net';
import { readFileSync } from 'node:fs';
const registry = JSON.parse(readFileSync(new URL('../reader/providers.json', import.meta.url)));
const hosts = new Set([
    'chatgpt.com',
    'claude.ai',
    'share.gemini.google',
    'g.co',
    'grok.com',
    'www.perplexity.ai',
    'v0.dev',
    'cursor.com',
    'lovable.dev',
    'replit.com',
    'bolt.new',
    ...registry.flatMap((p) => p.hosts),
]);
const proxy = http.createServer((_, res) => res.writeHead(403).end());
proxy.on('connect', (req, client, head) => {
    const host = req.url.split(':')[0];
    if (!hosts.has(host) || req.url !== host + ':443') return client.destroy();
    const remote = net.connect({ host, port: 443, family: 4 });
    const stop = () => {
        remote.destroy();
        client.destroy();
    };
    for (const s of [remote, client]) s.on('error', stop).on('close', stop).setTimeout(40000, stop);
    remote.once('connect', () => {
        client.write('HTTP/1.1 200 Connection Established\r\n\r\n');
        if (head.length) remote.write(head);
        client.pipe(remote).pipe(client);
    });
});
proxy.listen(3128);
