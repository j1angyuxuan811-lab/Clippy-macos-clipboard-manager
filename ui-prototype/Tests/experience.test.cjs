const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const html = fs.readFileSync(require('node:path').join(__dirname, '../index.html'), 'utf8');
function app() {
 const nodes = new Map(); const calls = []; const messages = [];
 const node = id => { if (!nodes.has(id)) nodes.set(id, {value:'',style:{},addEventListener(){},classList:{add(){},remove(){}}, focus(){},showModal(){this.open=true;},close(){this.open=false;}}); return nodes.get(id); };
 const context = vm.createContext({document:{getElementById:node,querySelector:()=>null,querySelectorAll:()=>[],addEventListener(){},body:node('body')}, window:{webkit:{messageHandlers:{ClippyBridge:{postMessage:m=>messages.push(m)}}}}, fetch:async (url,opts)=>{calls.push({url,opts});return {ok:true,json:async()=>({clips:[],sources:[]})};}, setInterval(){},setTimeout(){},clearTimeout(){}, URL, Map, MutationObserver:class {observe(){}}, navigator:{clipboard:{writeText:async()=>{}}}, confirm:()=>true,console});
 vm.runInContext(html.match(/<script>([\s\S]*?)<\/script>/)[1],context);
 return {context,nodes,calls,messages,run:code=>vm.runInContext(code,context)};
}
test('highlights escaped text and centers late search matches',()=>{
 const a=app();
 assert.equal(a.run('highlightText("<script>Hi</script>", "hi")'),'&lt;script&gt;<mark>Hi</mark>&lt;/script&gt;');
 assert.match(a.run('matchSummary("x".repeat(500)+"needle", "needle")'), /needle/);
});
test('preview preserves whitespace, file paths, and offers named snippets',()=>{
 const a=app(); a.run('clips = [{id:1,content:"  code\\n    next",content_type:"code"}]; showPreview(1)');
 assert.match(a.nodes.get('preview-content').innerHTML,/  code\n    next/);
 a.run('clips = [{id:2,content:"",content_type:"file",file_paths:["/tmp/a<b"]}]; showPreview(2)');
 assert.match(a.nodes.get('preview-content').innerHTML,/a&lt;b/);
 a.run('openSnippet(2)'); assert.equal(a.nodes.get('snippet-dialog').open,true);
});
test('delete can be restored once, privacy clearing invalidates undo',async()=>{
 const a=app(); await a.run('deleteClip(7)'); await a.run('undoDelete()');
 assert.ok(a.calls.some(c=>c.url.endsWith('/7/restore')));
 await a.run('deleteClip(8)');await a.run('clearRecent(5)');await a.run('undoDelete()');
 assert.ok(!a.calls.some(c=>c.url.endsWith('/8/restore')));
});
test('recording state is visible and rich paste reaches native bridge',async()=>{
 const a=app();a.context.window._onClippyStatus({recording_state:'paused',recording_message:'暂停 5 分钟'});
 assert.match(a.nodes.get('recording-status').textContent,/暂停/);
 // Supply copy response to the existing authenticated fetch implementation.
 a.context.fetch=async()=>({ok:true,json:async()=>({id:1,content:'hello',html_content:'<b>hello</b>',content_type:'text'})});
 await a.run('pasteClip(1)'); assert.equal(a.messages.at(-1).action,'pasteItem'); assert.equal(a.messages.at(-1).html_content,'<b>hello</b>');
});
test('native keyboard helpers respect modal dialogs and close them first',()=>{
 const a=app();a.run('clips=[{id:1,content:"x"}];showPreview(1)');
 assert.equal(a.run('clippyKeyboardPasteSelected()'),false);
 a.run('clippyKeyboardClose()');
 assert.equal(a.nodes.get('preview-dialog').open,false);
});
test('application checkboxes preserve unrelated ignored bundle ids',()=>{
 const a=app();a.nodes.set('set-ignored',{value:'com.secret.default\ncom.user.existing'});
 a.run('setIgnoredApp("com.new",true);setIgnoredApp("com.new",false)');
 assert.equal(a.nodes.get('set-ignored').value,'com.secret.default\ncom.user.existing');
});
test('background list rendering preserves manual scroll and only keyboard navigation scrolls selection',()=>{
 const a=app(); const list=a.nodes.get('list');let value='',scrolled=0;
 Object.defineProperty(list,'innerHTML',{get:()=>value,set:html=>{value=html;list.scrollTop=0;}});
 const items=[0,1].map(()=>({classList:{add(){},remove(){}},scrollIntoView(){scrolled++;}}));
 a.context.document.querySelectorAll=()=>items;
 list.scrollTop=180;
 a.run('clips=[{id:1,content:"first",content_type:"text"},{id:2,content:"second",content_type:"text"}];selectedIdx=0;render()');
 assert.equal(list.scrollTop,180);
 assert.equal(scrolled,0,'background refresh must not reveal the selected item');
 a.run('clippyKeyboardMove(1)');assert.equal(scrolled,1);
});
test('native status and app updates do not rebuild settings or erase pending edits',()=>{
 const a=app();a.run('settingsVisible=true;renderSettings=()=>{throw new Error("settings rebuilt")}');
 a.nodes.get('list').scrollTop=220;
 a.nodes.set('set-max',{value:'4321'});
 a.context.window._onClippyStatus({recording_state:'recording',hotkey_registered:true});
 a.context.window._onApplications([{bundle_id:'test.app',name:'Test app'}]);
 a.context.window._onHotkeyTriggered('2026-11-30T03:00:00Z');
 assert.equal(a.nodes.get('set-max').value,'4321');
 assert.equal(a.nodes.get('list').scrollTop,220);
});
test('unchanged polls preserve row nodes and an in-progress button press',async()=>{
 const a=app();await new Promise(resolve=>setImmediate(resolve));let writes=0,html='';const list=a.nodes.get('list');
 Object.defineProperty(list,'innerHTML',{get:()=>html,set:v=>{html=v;writes++;}});
 const clip={id:10,content:'stable',content_type:'text',created_at:'2026-11-30T00:00:00Z'};
 a.context.fetch=async()=>({ok:true,json:async()=>({clips:[clip]})});
 await a.run('fetchClips()');const first=writes;await a.run('fetchClips()');
 assert.equal(writes,first);
});
test('copy toolbar uses native clipboard bridge and does not request a paste',async()=>{
 const a=app();await new Promise(resolve=>setImmediate(resolve));
 a.context.fetch=async()=>({ok:true,json:async()=>({id:1,content:'hello',content_type:'text',html_content:'<b>hello</b>'})});
 await a.run('copyClip(1)');assert.equal(a.messages.at(-1).action,'copyItem');assert.equal(a.messages.at(-1).html_content,'<b>hello</b>');
});
test('Space preview follows image completion even when dataset ID is a string',()=>{
 const a=app();a.run('clips=[{id:3,content_type:"image",image_path:"photo.png"}];showPreview("3");imageObjectUrls.set(3,"blob:ready");updateClipImage(3)');
 assert.match(a.nodes.get('preview-content').innerHTML,/blob:ready/);
});
