import { reviewUI } from './review-ui.mjs';
import { chromium } from 'playwright';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { unlinkSync } from 'node:fs';
const browser = await chromium.launch();
const p = await browser.newPage({ viewport: { width: 1250, height: 850 } });
const c = await p.context().newCDPSession(p);
await c.send('WebAuthn.enable');
const add = () =>
    c.send('WebAuthn.addVirtualAuthenticator', {
        options: {
            protocol: 'ctap2',
            transport: 'internal',
            hasResidentKey: true,
            hasUserVerification: true,
            isUserVerified: true,
            automaticPresenceSimulation: true,
        },
    });
const first = await add();
p.setDefaultTimeout(10000);
p.on('pageerror', (e) => console.log(e.message));
p.on('response', async (r) => {
    if (r.request().method() === 'POST') console.log(r.url(), r.status(), r.ok() ? '' : (await r.text()).slice(0, 125));
});
const stamp = randomUUID().replaceAll('-', '').slice(0, 14),
    handle = 'qatest' + stamp,
    email = handle + '@example.test';
const click = (name) => p.getByRole('button', { name, exact: true }).click();
const input = (name, value) => p.getByLabel(name, { exact: true }).fill(value);
async function checkCounter(field, limit, shot) {
    const counter = p.locator('.characterCounter');
    const start = limit * 0.9;
    const sample = 'I asked the model to find the next episode and load the matching subtitles. '.repeat(30);
    await field.fill(sample.slice(0, start - 1));
    assert.equal(await counter.count(), 0);
    await field.fill(sample.slice(0, start));
    assert.equal(await counter.locator('[aria-hidden]').textContent(), limit / 10 + ' left');
    if (process.env.SHOTS) await p.screenshot({path: process.env.SHOTS + '/' + shot + '.png'});
    await field.fill(sample.slice(0,limit));
    assert.equal(await counter.getAttribute('data-full'), 'true');
    await field.press('End');
    await field.press('x');
    assert.equal((await field.inputValue()).length, limit);
    await field.fill('');
    assert.equal(await counter.count(), 0);
}
async function verify() {
    await input('Email address', email);
    await click('Send code');
    await p.getByText('Open local inbox', { exact: false }).waitFor();
    const list = await (await fetch('http://localhost:8027/api/v1/messages')).json();
    const id = list.messages.find((m) => m.To[0].Address === email).ID;
    const m = await (await fetch('http://localhost:8027/api/v1/message/' + id)).json();
    assert.ok(m.HTML.includes('hense-mail.png') && m.HTML.includes(m.Text.match(/\d{6}/)[0]));
    await input('Verification code', m.Text.match(/\d{6}/)[0]);
    await click('Verify email');
}
try {
    await p.goto('http://localhost:8097', { waitUntil: 'networkidle' });
    await p.locator('article .permalink').first().click();
    await p.waitForURL('**/p/*');
    const original = p.url();
    const box = p.locator('.replyBox').first();
    await checkCounter(box.locator('input'), 1600, 'reply');
    await box.locator('input').fill('Review guest draft');
    await box.locator('button').click();
    await verify();
    await click('Create your passkey');
    await input('Display name', 'QA registration');
    await input('Handle', handle);
    await click('Save profile');
    await p.waitForFunction(
        () =>
            !document.querySelector('dialog[open]') &&
            document.querySelector('.replyBox input')?.value === 'Review guest draft',
    );
    assert.equal(p.url(), original);
    console.log('New account returned to reply with draft intact');
    await click('New post');
    await checkCounter(p.getByLabel('Description'), 2000, 'post');
    await p.keyboard.press('Escape');
    await reviewUI(p, handle);
} catch (e) {
    console.error(e.stack.slice(0, 550));
    console.log((await p.locator('dialog').allTextContents()).join().slice(-300));
    process.exitCode = 1;
} finally {
    await browser.close();
    const files = execFileSync(
        'docker',
        ['compose', 'exec', '-T', 'db', 'psql', '-XAtq', '-U', 'hense', '-v', 'ON_ERROR_STOP=1'],
        {
            encoding: 'utf8',
            input: `BEGIN;
 CREATE TEMP TABLE test_member AS SELECT identity FROM users WHERE email='${email}';
 DELETE FROM posts WHERE owner IN (SELECT identity FROM test_member);
 DELETE FROM previews WHERE owner IN (SELECT identity FROM test_member);
 DELETE FROM media WHERE owner IN (SELECT identity FROM test_member) RETURNING id::text||'.'||ext;
 DELETE FROM users WHERE identity IN (SELECT identity FROM test_member);
 COMMIT;`,
        },
    );
    for (const f of files.trim().split('\n'))
        if (/^[a-f0-9-]+[.](jpg|mp4|webm)$/.test(f)) unlinkSync('storage/uploads/' + f);
}
