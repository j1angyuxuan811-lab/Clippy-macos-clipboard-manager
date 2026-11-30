const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const html = fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8');
const fetchCode = html.slice(html.indexOf('// ── API ──'), html.indexOf('async function pasteClip('));
function setup(authFetch) {
  const input = { value: '旧记录 & 中文%_\\' };
  const context = vm.createContext({
    searchInput: input, settingsVisible: false, API: 'http://localhost',
    filterType: 'all', filterSource: '', authFetch, encodeURIComponent, list: {}, icons: {}, errorMessage: String,
    render() {}, clips: [],
  });
  vm.runInContext(fetchCode, context);
  return { context, input, fetch: () => vm.runInContext('fetchClips()', context) };
}
test('search requests query database with encoded input', async () => {
  let url;
  const app = setup(async u => { url = u; return { ok: true, json: async () => ({ clips: [] }) }; });
  await app.fetch();
  assert.equal(new URL(url).searchParams.get('q'), app.input.value);
});
test('outdated search response cannot replace newer results', async () => {
  const pending = [];
  const app = setup(() => new Promise(resolve => pending.push(resolve)));
  const first = app.fetch();
  app.input.value = 'new';
  const second = app.fetch();
  pending[1]({ ok: true, json: async () => ({ clips: [{ id: 2 }] }) });
  await second;
  pending[0]({ ok: true, json: async () => ({ clips: [{ id: 1 }] }) });
  await first;
  assert.equal(app.context.clips[0].id, 2);
});
test('response is discarded as soon as search text changes', async () => {
  let resolve;
  const app = setup(() => new Promise(r => { resolve = r; }));
  const request = app.fetch();
  app.input.value = 'changed before debounce';
  resolve({ ok: true, json: async () => ({ clips: [{ id: 1 }] }) });
  await request;
  assert.equal(app.context.clips.length, 0);
});
test('polling does not invalidate an in-flight request for the same query', async () => {
  const pending = [];
  const app = setup(() => new Promise(resolve => pending.push(resolve)));
  const first = app.fetch();
  const poll = app.fetch();
  assert.equal(pending.length, 1);
  pending[0]({ ok: true, json: async () => ({ clips: [{ id: 3 }] }) });
  await Promise.all([first, poll]);
  assert.equal(app.context.clips[0].id, 3);
});

test('filter changes form independent request keys and reach backend', async () => {
  const pending = [];
  const urls = [];
  const app = setup(url => { urls.push(url); return new Promise(resolve => pending.push(resolve)); });
  const first = app.fetch();
  app.context.filterType = 'image';
  app.context.filterSource = 'com.apple.finder';
  const second = app.fetch();
  assert.equal(pending.length, 2);
  assert.equal(new URL(urls[1]).searchParams.get('type'), 'image');
  assert.equal(new URL(urls[1]).searchParams.get('source'), 'com.apple.finder');
  pending[1]({ ok: true, json: async () => ({ clips: [{ id: 9 }] }) });
  await second;
  pending[0]({ ok: true, json: async () => ({ clips: [{ id: 1 }] }) });
  await first;
  assert.equal(app.context.clips[0].id, 9);
});
