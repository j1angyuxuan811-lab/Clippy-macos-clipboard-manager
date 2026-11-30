const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const path=require('node:path');
const html=fs.readFileSync(path.join(__dirname,'../index.html'),'utf8');
test('native navigation yields to IME composition and modal forms',()=>{
 const start=html.indexOf('// ── Native keyboard context ──');
 assert.notEqual(start,-1,'native keyboard context bridge is required');
 const code=html.slice(start,html.indexOf('// ── Init ──',start));
 const handlers={},messages=[];let modal=false,notify;
 const context={
  document:{addEventListener:(name,fn)=>handlers[name]=fn,querySelector:()=>modal?{}:null,querySelectorAll:()=>[{},{}]},
  window:{webkit:{messageHandlers:{ClippyBridge:{postMessage:m=>messages.push(m)}}}},
  MutationObserver:class {constructor(fn){notify=fn;}observe(){}},
 };
 vm.runInNewContext(code,context);
 handlers.compositionstart();assert.equal(messages.at(-1).composing,true);
 handlers.compositionend();assert.equal(messages.at(-1).composing,false);
 modal=true;notify();assert.equal(messages.at(-1).modal,true);
 modal=false;notify();assert.equal(messages.at(-1).modal,false);
 assert.equal(messages.at(-1).action,'keyboardContext');
});
