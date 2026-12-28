// Refresh the checked-in tag list without making the composer depend on the catalog service.
import { readFile, writeFile, rename } from 'node:fs/promises';
const response = await fetch('https://models.dev/api.json?type=chat', { signal: AbortSignal.timeout(30000) });
if (!response.ok) throw Error('Could not download the models.dev catalog');
const data = await response.json();
const target = new URL('../reader/models.json', import.meta.url);
const existing = JSON.parse(await readFile(target, 'utf8'));
const labels = new Map();
const key = (name) => name.toLowerCase().replace(/[^a-z0-9]+/g, '');
for (const id of [
    'anthropic',
    'openai',
    'google',
    'xai',
    'perplexity',
    'deepseek',
    'moonshotai',
    'zai',
    'mistral',
    'alibaba',
    'cohere',
    'openrouter',
]) {
    const models = Object.values(data[id]?.models || {}).sort((a, b) => b.release_date.localeCompare(a.release_date));
    for (const m of models) {
        if (
            !m.modalities?.output?.includes('text') ||
            !m.modalities?.input?.includes('text') ||
            m.status === 'deprecated'
        )
            continue;
        const name = m.name
            .trim()
            .replace(/\s+/g, ' ')
            .replace(/ \(latest\)$/i, '');
        if (
            !key(name) ||
            name.length > 60 ||
            /embedding|\b(healthcare|preview-\d+|TTS|TEE|rerank|moderation|free)\b|\d{4}-\d{2}-\d{2}|[<>]/i.test(name)
        )
            continue;
        if (!labels.has(key(name))) labels.set(key(name), name);
    }
}
if (
    !['claude', 'gemini', 'gpt', 'grok', 'sonar'].every((prefix) =>
        [...labels.keys()].some((k) => k.startsWith(prefix)),
    ) ||
    labels.size < 50
)
    throw Error('Incomplete catalog, keeping previous list');
// Preserve already published spellings and keep older tags valid for saved drafts.
const current = [...labels.values()].map((n) => existing.find((old) => key(old) === key(n)) || n);
const next = [...new Set([...current, ...existing])];
const tmp = new URL('./models.json.tmp', target);
await writeFile(tmp, JSON.stringify(next, null, 2) + '\n');
await rename(tmp, target);
console.log(next.length, 'model tags,', next.length - existing.length, 'added');
