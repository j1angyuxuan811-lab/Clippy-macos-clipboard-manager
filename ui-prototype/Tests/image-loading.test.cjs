const {test} = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const html = fs.readFileSync(require('node:path').join(__dirname,'../index.html'),'utf8');
function setup(response) {
 const calls=[], updates=[];
 const context=vm.createContext({clips:[{id:1,content_type:'image',image_path:'missing.png'}], imageObjectUrls:new Map(),imageStates:new Map(),imageRequests:new Map(),API:'http://localhost',settingsVisible:false,render(){throw Error('image loading must not rebuild list');},authFetch:async u=>{calls.push(u);return response;},URL:{createObjectURL:()=> 'blob:loaded'},document:{querySelectorAll:()=>[],getElementById:()=>({open:false})},escapeHtml:String,console});
 vm.runInContext(html.slice(html.indexOf('function imageSrc('),html.indexOf('function render()')),context);
 // DOM patching is checked separately in the running WKWebView.
 context.updateClipImage=id=>updates.push(id);
 return {context,calls,updates,load:()=>vm.runInContext('loadClipImages()',context)};
}
test('missing image terminates loading without rebuilding rows or retrying on every render',async()=>{
 const a=setup({ok:false,status:404});await a.load();await a.load();
 assert.equal(a.calls.length,1);assert.equal(a.context.imageStates.get(1).status,'missing');
});
test('successful image updates in place, caches URL, and deduplicates concurrent requests',async()=>{
 const a=setup({ok:true,blob:async()=>({size:3})});await Promise.all([a.load(),a.load()]);await a.load();
 assert.equal(a.calls.length,1);assert.equal(a.context.imageObjectUrls.get(1),'blob:loaded');assert.equal(a.updates.length,1);
});
test('network failure has a terminal error state rather than an endless spinner',async()=>{
 const a=setup({ok:true,blob:async()=>{throw Error('network');}});await a.load();await a.load();
 assert.equal(a.context.imageStates.get(1).status,'error');assert.equal(a.calls.length,1);
});
