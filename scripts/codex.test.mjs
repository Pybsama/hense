import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { chromium } from 'playwright';
import { checkDestination, isShare, readTurns } from './chat.mjs';

const codex = JSON.parse(readFileSync(new URL('../reader/providers.json', import.meta.url))).find(
    (p) => p.name === 'Codex',
);

test('Codex links can opt out of universal links without changing the conversation', () => {
    const source = 'https://chatgpt.com/s/cx_0123456789abcdef0123456789abcdef';
    const link = source + '?no_universal_links=1';
    assert.ok(isShare(link));
    assert.equal(checkDestination(link, link, 200, source), source);
    assert.ok(!isShare(link + '&token=x'));
});

test('Codex snapshots preserve follow-ups, skip commands and stop after four messages', async () => {
    assert.ok(isShare('https://chatgpt.com/s/cx_0123456789abcdef0123456789abcdef'));
    assert.ok(!isShare('https://chatgpt.com/codex/tasks/123456'));
    const browser = await chromium.launch();
    try {
        const page = await browser.newPage();
        await page.setContent(`<div data-user-message-bubble>Outside</div>
         <section data-turn-transcript><div data-user-message-bubble>First</div></section>
         <section data-turn-transcript><div data-user-message-bubble>Second</div>
         <div data-turn-activity-window>Command output</div>
         <div data-local-conversation-final-assistant><p>Answer</p><button>Copy</button></div></section>
         <section data-turn-transcript><div data-user-message-bubble>Third</div>
         <div data-local-conversation-final-assistant>Later answer</div></section>`);
        const turns = await readTurns(page, codex, true);
        assert.deepEqual(
            turns.map((t) => [t.role, t.text]),
            [
                ['user', 'First'],
                ['user', 'Second'],
                ['assistant', 'Answer'],
                ['user', 'Third'],
            ],
        );
        assert.equal(await readTurns(page, codex, false), true);
    } finally {
        await browser.close();
    }
});
