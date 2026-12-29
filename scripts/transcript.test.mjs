import { test } from 'node:test';
import assert from 'node:assert/strict';
import { chromium } from 'playwright';
import { readChatGPT, readTurns } from './chat.mjs';
import providers from '../reader/providers.json' with { type: 'json' };

test('keep literal times and consecutive prompts while removing UI controls', async (t) => {
    const b = await chromium.launch();
    t.after(() => b.close());
    const p = await b.newPage();
    await p.setContent(`<div data-testid="user-message">Remind me what happened 3h ago<button>Copy</button></div>
 <div data-testid="user-message">Only include the last meeting</div>
 <div data-testid="assistant-message">Here is your summary.<time>3m ago</time></div>`);
    const turns = await readTurns(
        p,
        providers.find((p) => p.name === 'Grok'),
        true,
    );
    assert.deepEqual(
        turns.map((t) => t.text),
        ['Remind me what happened 3h ago', 'Only include the last meeting', 'Here is your summary.'],
    );
});
test('ChatGPT requires evidence of both speakers. Preserve the supported opening.', async (t) => {
    const b = await chromium.launch();
    t.after(() => b.close());
    const p = await b.newPage();
    const prompt = '<li data-message-role="user"><span data-user-message-copy>Hello</span></li>';
    const answer = '<li data-message-role="assistant"><div data-assistant-markdown-root>World</div></li>';
    const load = (html) => p.setContent('<ol data-conversation-transcript>' + html + '</ol>');
    const timer =
        '<li data-message-role="assistant"><div data-assistant-markdown-root><div data-assistant-reasoning-summary>Worked for 12s</div></div></li>';
    for (const html of [
        prompt + timer,
        prompt + prompt,
        prompt + '<li data-message-role="assistant"><div data-assistant-markdown-root><button>Copy</button></div></li>',
        '<li data-message-role="user">Missing</li>' + answer,
    ]) {
        await load(html);
        for (const read of [true, false]) await assert.rejects(readChatGPT(p, p.url(), read));
    }
    await load(prompt + timer + prompt + answer + prompt + answer);
    assert.equal(await readChatGPT(p, p.url(), false), true);
    assert.deepEqual(
        (await readChatGPT(p, p.url(), true)).map(({ role, text }) => [role, text]),
        [
            ['user', 'Hello'],
            ['user', 'Hello'],
            ['assistant', 'World'],
            ['user', 'Hello'],
        ],
    );
    await load(prompt + answer + '<li data-message-role="tool">Hidden</li>' + prompt);
    assert.equal(await readChatGPT(p, p.url(), false), true);
    assert.deepEqual(
        (await readChatGPT(p, p.url(), true)).map((t) => t.text),
        ['Hello', 'World'],
    );
    await load('<li data-message-role="user"><div data-user-file-attachments>File</div></li>' + answer);
    assert.equal((await readChatGPT(p, p.url(), true))[0].attachment, true);
});

test('redirected missing shares need an exact known destination', async () => {
    const { checkDestination } = await import('./chat.mjs');
    const short = 'https://share.gemini.google/QAtest123',
        long = 'https://gemini.google.com/share/test12345';
    for (const status of [404, 410]) {
        assert.equal(checkDestination(short, long + '?skid=123', status, long), false);
        assert.throws(() => checkDestination(short, long, status));
        assert.throws(() => checkDestination(short, long + 'x', status, long));
    }
    assert.throws(() => checkDestination(short, long + 'x', 200, long));
    assert.throws(() => checkDestination(short, long, 429, long));
    assert.equal(checkDestination(short, long, 200, long), long);
});
test('only visible content is saved and a greeting is not a response', async (t) => {
    const b = await chromium.launch();
    t.after(() => b.close());
    const p = await b.newPage();
    const hidden =
        '<span hidden>secret</span><span style="display:none">secret</span><span style="visibility:hidden">secret</span><span aria-hidden="true">secret</span>';
    await p.setContent(
        '<ol data-conversation-transcript><li data-message-role="user"><span data-user-message-copy>Question' +
            hidden +
            '</span></li><li data-message-role="assistant"><div data-assistant-markdown-root>Visible' +
            hidden +
            '</div></li></ol>',
    );
    assert.deepEqual(
        (await readChatGPT(p, p.url(), true)).map((m) => m.text),
        ['Question', 'Visible'],
    );
    const tool = providers.find((p) => p.name === 'Grok');
    const user = '<div data-testid="user-message">Ask' + hidden + '</div>',
        answer = '<div data-testid="assistant-message">Answer' + hidden + '</div>';
    await p.setContent('<main aria-hidden="true">' + user + answer + '</main>');
    assert.deepEqual(
        (await readTurns(p, tool, true)).map((m) => m.text),
        ['Ask', 'Answer'],
    );
    await p.setContent(answer + user.repeat(4));
    await assert.rejects(readTurns(p, tool, false, 1500));
    await p.setContent(user.repeat(4) + answer);
    assert.equal((await readTurns(p, tool, true)).length, 4);
});
