const {test}=require('node:test'),assert=require('node:assert/strict'),{readFileSync}=require('node:fs'),{runInNewContext}=require('node:vm');
test('button group navigation moves its sole Tab stop and excludes unavailable controls',()=>{
 const listeners={};let focused;
 const group={querySelectorAll:selector=>selector==='button'?items:items.filter(i=>!i.disabled)};
 const items=Array.from({length:3},()=>({tabIndex:-1,getClientRects:()=>[{}],closest:s=>s==='[data-group-button]'?null:s==='[inert]'?null:group,focus(){focused=this},getAttribute:()=>null,hasAttribute:()=>false}));
 items[0].tabIndex=0;for(const item of items){const closest=item.closest;item.closest=s=>s==='[data-group-button]'?item:closest(s)}items[1].disabled=true;
 const context={document:{addEventListener:(name,fn)=>listeners[name]=fn},getComputedStyle:()=>({visibility:'visible',direction:'ltr'})};runInNewContext(readFileSync(`${__dirname}/../../generated/runtime/button-groups.js`,'utf8'),context);
 const event={target:items[0],key:'ArrowRight',preventDefault(){this.prevented=true}};listeners.keydown(event);assert.equal(focused,items[2]);assert.deepEqual(items.map(i=>i.tabIndex),[-1,-1,0]);assert.equal(event.prevented,true);
});

test('button group navigation also supports direct child buttons without data-group-button',()=>{
 const listeners={};let focused;
 const group={querySelectorAll:selector=>selector==='button'?items:items.filter(i=>!i.disabled)};
 const selector='.md-button-group > button, .md-button-group > .md-button, .md-button-group > .md-icon-button';
 const items=Array.from({length:2},()=>{
  const item={tabIndex:-1,getClientRects:()=>[{}],focus(){focused=this},getAttribute:()=>null,hasAttribute:()=>false};
  item.closest=s=>s===selector?item:s==='.md-button-group'?group:null;
  return item;
 });
 items[0].tabIndex=0;
 const context={document:{addEventListener:(name,fn)=>listeners[name]=fn},getComputedStyle:()=>({visibility:'visible',direction:'ltr'})};runInNewContext(readFileSync(`${__dirname}/../../generated/runtime/button-groups.js`,'utf8'),context);
 const event={target:items[0],key:'ArrowRight',preventDefault(){this.prevented=true}};listeners.keydown(event);assert.equal(focused,items[1]);assert.deepEqual(items.map(i=>i.tabIndex),[-1,0]);assert.equal(event.prevented,true);
});

test('connected and standard button groups support single-required, single-optional, non-toggle, and controlled selection',()=>{
 const runClick=(dataset,controlled,initialPressed,clickIndex,simulateToggle)=>{
  const listeners={};
  const group={dataset,hasAttribute:name=>name==='data-controlled'&&controlled,querySelectorAll:selector=>selector==='button[aria-pressed]'?items.filter(i=>i.pressed!==null):items};
  const items=initialPressed.map(pressed=>({
   disabled:false,pressed:pressed===null?null:String(pressed),dispatched:0,
   closest:s=>s==='.md-button-group'?group:null,
   hasAttribute:name=>name==='aria-pressed'&&pressed!==null,
   getAttribute:name=>null,
   setAttribute(){},dispatchEvent(){this.dispatched++}
  }));
  for(const item of items){
   item.hasAttribute=name=>name==='aria-pressed'&&item.pressed!==null;
   item.getAttribute=name=>name==='aria-pressed'?item.pressed:null;
   item.setAttribute=(name,val)=>{if(name==='aria-pressed'&&item.pressed!==null)item.pressed=String(val)};
   const closest=item.closest;item.closest=s=>s==='[data-group-button]'?item:closest(s);
  }
  const context={document:{addEventListener:(name,fn)=>listeners[name]=fn},getComputedStyle:()=>({visibility:'visible',direction:'ltr'}),CustomEvent:function(type,opts){return {type,...opts}}};
  runInNewContext(readFileSync(`${__dirname}/../../generated/runtime/button-groups.js`,'utf8'),context);
  if(simulateToggle&&items[clickIndex].pressed!==null){items[clickIndex].pressed=String(items[clickIndex].pressed!=='true');}
  listeners.click({target:items[clickIndex]});
  return items.map(i=>({pressed:i.pressed,dispatched:i.dispatched}));
 };
 // Single required: clicking active keeps it true.
 assert.deepEqual(runClick({control:'connected',shape:'single'},false,[true,false],0,true),[{pressed:'true',dispatched:1},{pressed:'false',dispatched:0}]);
 assert.deepEqual(runClick({control:'standard',shape:'single'},false,[true,false,null],1,true),[{pressed:'false',dispatched:0},{pressed:'true',dispatched:1},{pressed:null,dispatched:0}]);
 // Single optional: clicking active leaves both false; clicking another clears sibling.
 assert.deepEqual(runClick({control:'connected',shape:'single',selection:'optional'},false,[true,false],0,true),[{pressed:'false',dispatched:1},{pressed:'false',dispatched:0}]);
 assert.deepEqual(runClick({control:'standard',shape:'single',selection:'optional'},false,[true,false],0,true),[{pressed:'false',dispatched:1},{pressed:'false',dispatched:0}]);
 assert.deepEqual(runClick({control:'standard',shape:'single',selection:'optional'},false,[true,false],1,true),[{pressed:'false',dispatched:0},{pressed:'true',dispatched:1}]);
 // Non-toggle standard leaves aria-pressed untouched.
 assert.deepEqual(runClick({control:'standard',shape:'none'},false,[null,null],0,false),[{pressed:null,dispatched:1},{pressed:null,dispatched:0}]);
 // Controlled: leaves aria-pressed alone.
 assert.deepEqual(runClick({control:'connected',shape:'single'},true,[true,false],1,false),[{pressed:'true',dispatched:0},{pressed:'false',dispatched:1}]);
});

test('trailing overflow collapse hides overflowing buttons, syncs proxies, and updates roving tabindex',()=>{
 const listeners={};let proxyClicked=false;
 const makeBtn=(key,width,isTrigger=false,pressed=null)=>({
  hidden:false,disabled:false,offsetWidth:width,tabIndex:-1,dataset:isTrigger?{}:{groupButton:String(key)},
  closest:s=>s==='.md-button-group'?group:null,
  hasAttribute:name=>name==='aria-pressed'&&pressed!==null,
  getAttribute:name=>name==='aria-pressed'?pressed:(isTrigger&&name==='aria-controls'?'overflow-menu':null),
  setAttribute(){},removeAttribute(){},click(){proxyClicked=true}
 });
 const items=[makeBtn(0,90),makeBtn(1,90),makeBtn(2,90,'','true')];
 items[2].tabIndex=0;
 const trigger=makeBtn('t',40,true);
 const proxies=items.map((item,i)=>{
  const btn={disabled:false,pressed:null,hasAttribute:n=>n==='data-group-overflow-proxy',setAttribute(n,v){if(n==='aria-pressed')this.pressed=v},removeAttribute(){this.pressed=null}};
  const row={hidden:true,dataset:{groupOverflowItem:String(i)},matches:()=>false,querySelector:()=>btn};
  btn.closest=s=>s==='[data-group-overflow-item]'?row:s==='.md-menu'?menu:s==='[data-group-overflow-proxy]'?btn:null;
  return {row,btn};
 });
 const menu={id:'overflow-menu',querySelector:s=>{const m=s.match(/data-group-overflow-item="(\d+)"/);return m?proxies[Number(m[1])].row:null}};
 const parent={clientWidth:150,querySelector:()=>menu};
 const group={
  parentElement:parent,dataset:{control:'standard',shape:'single'},
  hasAttribute:()=>false,setAttribute(){},
  querySelectorAll:s=>s.includes('data-group-overflow-trigger')?items:[...items,trigger],
  querySelector:s=>s==='[data-group-overflow-trigger]'?trigger:null
 };
 const context={
  document:{
   addEventListener:(name,fn)=>listeners[name]=fn,
   getElementById:id=>id==='overflow-menu'?menu:null,
   querySelectorAll:s=>s.includes('data-group-overflow-trigger')?[trigger]:[],
   querySelector:s=>s.includes('data-group-overflow-trigger')?trigger:null
  },
  getComputedStyle:el=>el===group?{columnGap:'8px',maxInlineSize:'none'}:{marginLeft:'0px',marginRight:'0px',visibility:'visible',direction:'ltr'},
  ResizeObserver:class{observe(){} unobserve(){}}
 };
 runInNewContext(readFileSync(`${__dirname}/../../generated/runtime/button-groups.js`,'utf8'),context);
 assert.equal(trigger.hidden,false);
 assert.deepEqual(items.map(i=>i.hidden),[false,true,true]);
 assert.deepEqual(proxies.map(p=>p.row.hidden),[true,false,false]);
 assert.equal(proxies[2].btn.pressed,'true');
 assert.equal(items[0].tabIndex,0);
 assert.equal(items[2].tabIndex,-1);
 listeners.click({target:proxies[2].btn});
 assert.equal(proxyClicked,true);
});
