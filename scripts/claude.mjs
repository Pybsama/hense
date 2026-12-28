// Observe only the snapshot fetched by the signed-out share page.
// Never issue a separate API request or forward cookies to Hense.
export async function inspectClaude(page, url, read) {
    const id = new URL(url).pathname.split('/').pop();
    const [document, response] = await Promise.all([
        page.goto(url, { waitUntil: 'commit', timeout: 16500 }),
        page.waitForResponse(
            (r) => {
                const req = r.request();
                if (req.frame() !== page.mainFrame() || req.method() !== 'GET') return false;
                if (req.isNavigationRequest()) return r.url() === url && !r.ok();
                const dest = new URL(r.url());
                return dest.origin === 'https://claude.ai' && dest.pathname === '/api/chat_snapshots/' + id;
            },
            { timeout: 30000 },
        ),
    ]);
    if (page.url() !== url) throw Error('Unverified navigation');
    if ([404, 410].includes(document?.status())) return false;
    if (
        document?.ok() &&
        [404, 410].includes(response.status()) &&
        /^application\/json\b/i.test(response.headers()['content-type'] || '')
    )
        return false;
    if (!document?.ok() || !response.ok() || !/^application\/json\b/i.test(response.headers()['content-type'] || '')) {
        throw Error('Could not confirm Claude snapshot');
    }
    const data = await response.json();
    if (page.url() !== url) throw Error('Unverified navigation');
    return parseClaude(data, id, read);
}

export function parseClaude(data, id, read) {
    if (id && data?.uuid === id && data.is_public === false) return false;
    if (!data || !id || data.uuid !== id || data.is_public !== true || !Array.isArray(data.chat_messages)) {
        throw Error('Expected a matching public Claude snapshot');
    }
    const turns = data.chat_messages.slice(0, 4);
    if (turns.length < 2 || turns[0]?.sender !== 'human' || turns[1]?.sender !== 'assistant')
        throw Error('No public exchange');
    if (!read) return true;
    const preview = [];
    for (const turn of turns) {
        const role = turn?.sender === 'human' ? 'user' : turn?.sender === 'assistant' ? 'assistant' : null;
        if (!role) break;
        // Discard tool calls, internal reasoning, files and account metadata.
        const text = Array.isArray(turn.content)
            ? turn.content
                  .filter((b) => b?.type === 'text' && typeof b.text === 'string')
                  .map((b) => b.text.trim())
                  .filter(Boolean)
                  .join('\n\n')
            : typeof turn.text === 'string'
              ? turn.text.trim()
              : '';
        const attachment = !!(
            turn.attachments?.length ||
            turn.files?.length ||
            turn.image_count > 0 ||
            turn.file_count > 0
        );
        if (!text && !attachment) break;
        preview.push({ role, text: text.length > 4000 ? text.slice(0, 4000).toWellFormed() + '…' : text, attachment });
    }
    return preview.length >= 2 ? preview : [];
}
