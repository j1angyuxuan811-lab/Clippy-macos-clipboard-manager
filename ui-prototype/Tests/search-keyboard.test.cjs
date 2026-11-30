const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const html = fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8');
const handler = html.match(/document\.addEventListener\('keydown', \(e\) => \{[\s\S]*?\n\}\);/)[0];

function dispatch(overrides = {}) {
  const deleted = [];
  let prevented = false;
  let listener;
  let previewed = false;
  let undone = false;
  vm.runInNewContext(handler, {
    document: {
      addEventListener: (_, callback) => { listener = callback; },
      querySelectorAll: () => [{ dataset: { id: '42' } }],
    },
    settingsVisible: false,
    selectedIdx: 0,
    showPreview: () => { previewed = true; },
    undoDelete: () => { undone = true; },
    deleteClip: id => deleted.push(id),
  });
  listener({
    key: 'Backspace', metaKey: false, isComposing: false,
    target: { tagName: 'BODY', isContentEditable: false },
    preventDefault: () => { prevented = true; },
    ...overrides,
  });
  return overrides.key === ' ' ? { previewed, prevented } : overrides.key === 'z' ? { undone, prevented } : { deleted, prevented };
}

for (const tagName of ['INPUT', 'TEXTAREA', 'SELECT']) {
  test(`Backspace preserves records while editing ${tagName}`, () => {
    assert.deepEqual(dispatch({ target: { tagName } }), { deleted: [], prevented: false });
  });
}
test('Backspace preserves records in contenteditable', () => {
  assert.deepEqual(dispatch({ target: { isContentEditable: true } }), { deleted: [], prevented: false });
});
test('IME composition does not trigger list deletion', () => {
  assert.deepEqual(dispatch({ isComposing: true }), { deleted: [], prevented: false });
});
test('Backspace never deletes a record', () => {
  assert.deepEqual(dispatch(), { deleted: [], prevented: false });
});
test('Command+Backspace is left to text editing', () => {
  assert.deepEqual(dispatch({ metaKey: true }), { deleted: [], prevented: false });
});

test('Option+Backspace deletes selected record', () => {
  assert.deepEqual(dispatch({ altKey: true }), { deleted: ['42'], prevented: true });
});

test('Space previews selected record outside editing', () => {
  assert.deepEqual(dispatch({key:' '}), {previewed:true,prevented:true});
});
test('Space remains text when editing', () => {
  assert.deepEqual(dispatch({key:' ',target:{tagName:'INPUT'}}), {previewed:false,prevented:false});
});
test('Command+Z restores selected deletion outside editing', () => {
  assert.deepEqual(dispatch({key:'z',metaKey:true}), {undone:true,prevented:true});
});
test('Command+Z remains text undo in editing', () => {
  assert.deepEqual(dispatch({key:'z',metaKey:true,target:{tagName:'INPUT'}}), {undone:false,prevented:false});
});
test('Option+Backspace never deletes while editing', () => {
  assert.deepEqual(dispatch({altKey:true,target:{tagName:'INPUT'}}), {deleted:[],prevented:false});
});
