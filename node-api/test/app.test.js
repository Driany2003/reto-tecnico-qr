import assert from 'node:assert/strict';
import { once } from 'node:events';
import test from 'node:test';
import { createApp } from '../src/app.js';

test('HTTP API returns statistics and consistent validation errors', async (t) => {
  const server = createApp().listen(0, '127.0.0.1');
  await once(server, 'listening');
  t.after(() => new Promise((resolve) => server.close(resolve)));
  const base = `http://127.0.0.1:${server.address().port}`;

  await t.test('health and missing routes', async () => {
    assert.deepEqual(await (await fetch(`${base}/health`)).json(), { status: 'ok' });
    assert.equal((await fetch(`${base}/missing`)).status, 404);
  });
  for (const [name, body, type, status] of [
    ['valid', '{"q":[[1]],"r":[[2]]}', 'application/json', 200],
    ['missing matrix', '{}', 'application/json', 400],
    ['null', '{"q":[[null]],"r":[[2]]}', 'application/json', 400],
    ['invalid JSON', '{', 'application/json', 400],
    ['wrong media type', '{}', 'text/plain', 415],
    ['too large', JSON.stringify({ text: 'x'.repeat(1024 * 1024) }), 'application/json', 413],
  ]) {
    await t.test(name, async () => {
      const response = await fetch(`${base}/api/statistics`, {
        method: 'POST', headers: { 'Content-Type': type }, body,
      });
      assert.equal(response.status, status);
      const result = await response.json();
      if (status === 200) assert.equal(result.sum, 3);
      else assert.equal(typeof result.error, 'string');
    });
  }
});
