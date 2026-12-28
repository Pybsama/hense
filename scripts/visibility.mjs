import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import assert from 'node:assert/strict';
import { isShare } from './chat.mjs';
const base = process.env.BASE || 'http://localhost:8097';
const marker = randomUUID();
const url = 'https://chatgpt.com/share/' + randomUUID();
assert.ok(isShare(url));
for (const link of [
    url + '?token=x',
    url.replace('.com', '.com.example'),
    url.replace('https', 'http'),
    'https://chatgpt.com/',
])
    assert.ok(!isShare(link));
function sql(input) {
    return execFileSync(
        'docker',
        ['compose', 'exec', '-T', 'db', 'psql', '-XAtq', '-v', 'ON_ERROR_STOP=1', '-U', 'hense'],
        { input, encoding: 'utf8' },
    ).trim();
}
const id = sql(`BEGIN; INSERT INTO sources(url) VALUES ('${url}');
INSERT INTO posts(handle,source_url,description,preview) VALUES ('test','${url}','Preserved description','[{"role":"user","text":"${marker}"}]') RETURNING id; COMMIT;`);
try {
    for (const visible of [true, false, true]) {
        sql(`UPDATE sources SET available=${visible} WHERE url='${url}'`);
        const html = await (await fetch(base + '/p/' + id)).text();
        assert.ok(html.includes('Preserved description'));
        assert.equal(html.includes(marker), visible);
        assert.equal(html.includes(url), false);
        assert.equal(html.includes('View full chat'), visible);
        const direct = await fetch(base + '/original/' + id, { redirect: 'manual' });
        assert.equal(direct.status, 401);
        assert.equal(direct.headers.get('location'), null);
        const props = await fetch(base + '/p/' + id, {
            headers: { 'X-Inertia': 'true', 'X-Inertia-Version': html.match(/"version":"([^"]+)"/)[1] },
        });
        assert.equal(props.status, 200);
        const payload = await props.json();
        assert.equal(payload.props.posts[0].source, '');
        assert.equal(JSON.stringify(payload).includes(url), false);
        assert.equal(html.includes('Original conversation unavailable'), !visible);
        const search = await (await fetch(base + '/explore?q=' + marker)).text();
        assert.equal(search.includes('Preserved description'), visible);
    }
    console.log('URL checks, revocation, search and restoration passed');
} finally {
    sql(`BEGIN; DELETE FROM posts WHERE id='${id}'; DELETE FROM sources WHERE url='${url}'; COMMIT;`);
}
