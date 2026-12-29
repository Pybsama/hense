// Shared by the isolated inspector and local operator CLI.
import { inspectClaude } from './claude.mjs';
import { chromium } from 'playwright';
import { execFileSync } from 'node:child_process';
import { pathToFileURL } from 'node:url';
import { readFileSync } from 'node:fs';
const providers = JSON.parse(readFileSync(new URL('../reader/providers.json', import.meta.url)));
const identify = (url) =>
    typeof url === 'string' &&
    url.length < 512 &&
    !/[\s]/.test(url) &&
    providers.find((p) => new RegExp('^https://' + p.pattern + '$').test(url));
export function isShare(url) {
    return !!identify(url);
}
function permittedNavigation(dest, url, tool) {
    if (dest.href === url) return true;
    if (!['Gemini', 'v0', 'Perplexity'].includes(tool.name)) return false;
    const clean = dest.origin + dest.pathname;
    if (identify(clean)?.name !== tool.name) return false;
    if (tool.name === 'Gemini')
        return dest.hostname === 'gemini.google.com' && (!dest.search || /^\?skid=[\w-]+$/.test(dest.search));
    if (tool.name === 'Perplexity')
        return dest.pathname.startsWith('/session/') && new URL(url).pathname.startsWith('/search/');
    return dest.hostname === 'v0.app' && new URL(url).pathname.split('/').pop() === dest.pathname.split('/').pop();
}
// Evaluate on the live page. A detached clone alone cannot tell which descendants CSS hides.
function visibleExchange(nodes, userSelector) {
    const chatGPT = !userSelector;
    const excluded =
        'button,script,style,svg,iframe,textarea,time,[aria-hidden=true],.cdk-visually-hidden,[hidden],[data-assistant-reasoning-summary],[data-cot]';
    let root;
    function visible(el) {
        // A modal can mark the entire app aria-hidden without hiding the rendered chat.
        // Ignore accessibility labels inside a message, and check CSS through all ancestors.
        const excludedParent = el.closest(excluded);
        if (excludedParent && root.contains(excludedParent)) return false;
        for (let p = el; p; p = p.parentElement) {
            const css = getComputedStyle(p);
            if (
                css.display === 'none' ||
                css.visibility !== 'visible' ||
                css.opacity === '0' ||
                css.contentVisibility === 'hidden'
            )
                return false;
        }
        return true;
    }
    function copyText(el) {
        if (!visible(el)) return '';
        const copy = el.cloneNode(true);
        const original = el.querySelectorAll('*');
        copy.querySelectorAll('*').forEach((child, i) => {
            if (copy.contains(child) && !visible(original[i])) child.remove();
        });
        copy.querySelectorAll('table').forEach((t) =>
            t.replaceWith(
                document.createTextNode(
                    '\n' +
                        Array.from(t.rows, (r) =>
                            Array.from(r.cells, (c) => c.textContent.trim().replace(/\s+/g, ' ')).join('\t'),
                        ).join('\n') +
                        '\n',
                ),
            ),
        );
        copy.querySelectorAll('pre').forEach((el) =>
            el.replaceWith(document.createTextNode('\n```\n' + el.textContent + '\n```\n')),
        );

        copy.querySelectorAll('p,li,br,h1,h2,h3,h4,pre').forEach((n) => n.after('\n'));
        return copy.textContent.trim();
    }
    const messages = [];
    let answered = false;
    for (const n of nodes) {
        root = n;
        if (
            !visible(n) ||
            !n.getClientRects().length ||
            (!chatGPT && nodes.some((other) => other !== n && other.contains(n)))
        )
            continue;
        const role = chatGPT ? n.dataset.messageRole : n.matches(userSelector) ? 'user' : 'assistant';
        if (!messages.length && role !== 'user') {
            if (chatGPT) break;
            continue;
        }
        if (!['user', 'assistant'].includes(role)) break;
        const elements = chatGPT
            ? [...n.querySelectorAll(role === 'user' ? '[data-user-message-copy]' : '[data-assistant-markdown-root]')]
            : [n];
        const text = elements.map(copyText).filter(Boolean).join('\n');
        const attachment =
            chatGPT &&
            Array.from(
                n.querySelectorAll(
                    role === 'user'
                        ? '[data-user-file-attachments]'
                        : '[data-assistant-file-attachments],[data-assistant-image],canvas',
                ),
            ).some(visible);
        if (!text && !attachment) {
            // ChatGPT sometimes shows only a work timer before the next prompt.
            // Skip that row without counting it as evidence of a reply.
            if (chatGPT && role === 'assistant' && n.querySelector('[data-assistant-reasoning-summary]')) continue;
            if (chatGPT) break;
            continue;
        }
        if (role === 'assistant') answered = true;
        if (messages.length < 4)
            messages.push({
                role,
                text: text.length > 4000 ? text.slice(0, 4000).toWellFormed() + '…' : text,
                attachment,
            });
        if (answered && messages.length === 4) break;
    }
    return { messages, answered };
}

export async function readTurns(page, tool, read, timeout = 17500) {
    const rows = page.locator(tool.user + ', ' + tool.assistant);
    let previous = '',
        since = 0;
    const deadline = Date.now() + timeout;
    while (Date.now() < deadline) {
        await page.waitForTimeout(300);
        const result = await rows.evaluateAll(visibleExchange, tool.user);
        const signature = JSON.stringify(result);
        if (previous !== signature) {
            since = Date.now();
            previous = signature;
        }
        if (
            result.answered &&
            result.messages.length >= 2 &&
            Date.now() - since >= (tool.name === 'Gemini' ? 1800 : 800)
        ) {
            return read ? result.messages : true;
        }
    }
    throw Error('Could not verify a stable exchange');
}

export function checkDestination(url, final, status, expected) {
    const tool = identify(url),
        dest = new URL(final);
    if (!tool || !permittedNavigation(dest, url, tool)) throw Error('Unverified redirect');
    const canonical = dest.origin + dest.pathname;
    if (expected && canonical !== expected) throw Error('Share destination changed');
    if ([404, 410].includes(status) && (final === url || canonical === expected)) return false;
    if (status < 200 || status >= 300 || !status) throw Error('Could not confirm public access');
    return canonical;
}
export async function inspect(url, read, signal, resolved = () => {}, expected = '') {
    const tool = identify(url);
    if (!tool) throw Error('Expected a public conversation link');
    const hosts = new Set([new URL(url).hostname, ...tool.hosts]);
    const claude = tool.name === 'Claude';
    const browser = await chromium.launch({
        headless: !claude,
        chromiumSandbox: true,
        ...(process.env.IMPORT_PROXY ? { proxy: { server: process.env.IMPORT_PROXY } } : {}),
    });
    try {
        if (signal?.aborted) throw Error('Cancelled');
        signal?.addEventListener('abort', () => browser.close().catch(() => {}), { once: true });
        const page = await browser.newPage({ serviceWorkers: 'block' });
        const dev = await page.context().newCDPSession(page);
        await dev.send('Network.enable');
        let bytes = 0;
        dev.on('Network.dataReceived', ({ dataLength }) => {
            bytes += dataLength;
            if (bytes > 32 * 1024 * 1024) browser.close().catch(() => {});
        });
        await page.route('**/*', (route) => {
            const req = route.request(),
                dest = new URL(req.url());
            const allowed = dest.protocol === 'https:' && hosts.has(dest.host);
            if (
                !allowed ||
                ['media', 'image', 'font'].includes(req.resourceType()) ||
                (req.isNavigationRequest() &&
                    (req.frame() !== page.mainFrame() || !permittedNavigation(dest, url, tool)))
            )
                return route.abort();
            return route.continue();
        });
        if (claude) return await inspectClaude(page, url, read);
        const response = await page.goto(url, { waitUntil: 'commit', timeout: 16500 });
        if (!checkDestination(url, page.url(), response?.status(), expected)) return false;
        if (tool.name !== 'ChatGPT') {
            const result = await readTurns(page, tool, read);
            resolved(checkDestination(url, page.url(), response.status(), expected));
            return result;
        }
        return await readChatGPT(page, url, read);
    } finally {
        await browser.close();
    }
}
export async function readChatGPT(page, url, read) {
    const rows = page.locator('[data-conversation-transcript] > li[data-message-role]');
    await rows.nth(1).waitFor({ timeout: 15000 });
    if (page.url() !== url || (await rows.first().getAttribute('data-message-role')) !== 'user')
        throw Error('Unverified conversation');
    const { messages, answered } = await rows.evaluateAll(visibleExchange, null);
    if (!answered) throw Error('Missing prompt or answer');
    return read ? messages : true;
}
// The local operator command goes through the same sandbox and access checks as posts.
if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
    const [mode, url, description = ''] = process.argv.slice(2);
    if (!url || !['import', 'check'].includes(mode)) throw Error('Use import or check and a valid share link');
    execFileSync('docker', ['compose', 'exec', '-T', 'web', './app', 'local-share', mode, url, description], {
        stdio: 'inherit',
    });
}
