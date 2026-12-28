// Node-only tests of the same serialized helper used by Playwright. These
// verify buffer mechanics, not browser rendering, cookies or app recovery.
const test = require('node:test');
const assert = require('node:assert/strict');
const vm = require('node:vm');
const { installCompletionBuffer } = require('./completion-buffer.cjs');

const taskPath = '/api/v1/workspace/tasks/fixture-task';
const listPath = '/api/v1/workspace/tasks';

function fixture(fetch, options = {}) {
  const calls = [];
  const window = { fetch: async (...args) => { calls.push(args); return fetch(...args); } };
  const context = vm.createContext({ window, Response });
  // Playwright likewise serializes this function rather than its closure.
  vm.runInContext('(' + installCompletionBuffer.toString() + ')(' + JSON.stringify({ taskPath, ...options }) + ')', context);
  return { window, calls, state: window.__completionBuffer };
}
const nextTurn = () => new Promise(resolve => setImmediate(resolve));

test('holds the identical unread 204 Response until release; never resends', async () => {
  const response = new Response(null, { status: 204, headers: { 'X-Test-Response': 'original' } });
  const { window, calls, state } = fixture(() => response);
  let delivered = false;
  const pending = window.fetch(taskPath, { method: 'PATCH', body: '{"completed":true}' });
  pending.then(() => { delivered = true; });
  await nextTurn();
  assert.equal(state.ready, true);
  assert.equal(state.status, 204);
  assert.equal(state.error, '');
  assert.equal(state.count, 1);
  assert.equal(calls.length, 1);
  assert.equal(delivered, false);
  assert.equal(response.bodyUsed, false);
  state.release(); state.release(); // release is idempotent, not a retry
  assert.equal(await pending, response);
  assert.equal(state.delivered, true);
  assert.equal(response.headers.get('X-Test-Response'), 'original');
  assert.equal(await response.text(), '');
  assert.equal(calls.length, 1);
});

test('injects exactly one list 401 while the PATCH remains held', async () => {
  const { window, calls, state } = fixture(path => path === listPath ? new Response('[]') : new Response(null, { status: 204 }));
  const pending = window.fetch(taskPath, { method: 'PATCH' });
  await nextTurn();
  state.failNextList = true;
  const unauthorized = await window.fetch(listPath, { method: 'GET' });
  assert.equal(unauthorized.status, 401);
  assert.deepEqual(await unauthorized.json(), { error: 'authentication required' });
  assert.equal(calls.length, 1); // injected GET never reached the real fetch
  assert.equal((await window.fetch(listPath)).status, 200);
  assert.equal(calls.length, 2);
  assert.equal(state.injected401s, 1);
  assert.equal(state.delivered, false);
  state.release(); assert.equal((await pending).status, 204);
});

test('counts every matching PATCH and passes other requests and rejected HTTP through', async () => {
  const { window, calls, state } = fixture(() => new Response(null, { status: 409 }));
  const pending = window.fetch(taskPath, { method: 'PATCH' });
  await nextTurn();
  assert.equal(state.status, 409); // never pretend the server accepted a write
  assert.equal((await window.fetch(taskPath, { method: 'PATCH' })).status, 409);
  assert.equal(state.count, 2);
  assert.equal((await window.fetch('/unrelated', { method: 'PATCH' })).status, 409);
  assert.equal((await window.fetch(taskPath)).status, 409);
  assert.equal(state.count, 2);
  assert.equal(calls.length, 4);
  state.release(); assert.equal((await pending).status, 409);
});

test('propagates the original fetch failure and reports readiness without a stuck gate', async () => {
  const failure = new Error('isolated fetch failure');
  const { window, calls, state } = fixture(() => { throw failure; });
  await assert.rejects(window.fetch(taskPath, { method: 'PATCH' }), error => error === failure);
  assert.equal(state.ready, true);
  assert.equal(state.status, null);
  assert.match(state.error, /isolated fetch failure/);
  assert.equal(state.delivered, false);
  assert.equal(calls.length, 1);
});

test('also buffers the original JSON response of an explicitly selected POST', async () => {
  const response = new Response('{"section_id":"target","task_ids":["root","child"]}', { status: 200 });
  const { window, calls, state } = fixture(() => response, { requestMethod: 'POST' });
  const pending = window.fetch(taskPath, { method: 'POST' });
  await nextTurn();
  assert.equal(state.status, 200);
  assert.equal(state.count, 1);
  assert.equal(response.bodyUsed, false);
  state.release(); assert.equal(await pending, response);
  assert.deepEqual(await response.json(), { section_id: 'target', task_ids: ['root', 'child'] });
  assert.equal(calls.length, 1);
});

test('restore removes buffering and synthetic errors', async () => {
  const response = new Response(null, { status: 204 });
  const { window, calls, state } = fixture(() => response);
  state.failNextList = true;
  state.restore();
  assert.equal(await window.fetch(taskPath, { method: 'PATCH' }), response);
  assert.equal(await window.fetch(listPath), response);
  assert.equal(state.count, 0);
  assert.equal(state.injected401s, 0);
  assert.equal(calls.length, 2);
});
