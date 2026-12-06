'use strict';
const $ = s => document.querySelector(s);
const paths = {
  refresh:'M20 7v5h-5M4 17v-5h5M6.1 7a7 7 0 0 1 11.6-2L20 8M4 16l2.3 3A7 7 0 0 0 18 17',
  folder:'M3 7a2 2 0 0 1 2-2h5l2 3h7a2 2 0 0 1 2 2v9H3Z',
  shield:'m12 3 8 3v6c0 5-8 9-8 9s-8-4-8-9V6Z M8 12l3 3 5-6',
  world:'M3 12h18M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18 M12 3c-5 5-5 13 0 18 5-5 5-13 0-18',
  search:'M10 3a7 7 0 1 0 0 14 7 7 0 0 0 0-14m5 12 6 6',
  save:'M4 3h13l4 4v14H3V3Zm3 0v6h9V3M7 21v-8h10v8',
  campaign:'M4 21V3m0 1h15l-3 5 3 5H4',
  resources:'m12 3 9 6-3 11H6L3 9Zm0 0L8 9l4 11 4-11Zm-9 6h18',
  suit:'M9 3h6l2 5 4 2-2 6-3-1v6H8v-6l-3 1-2-6 4-2Zm-1 8h8',
  tools:'m4 21 12-12M3 5l4-2 12 12-4 4ZM16 3l5 5-4 4',
  drones:'M8 8h8v8H8Zm-5-5h4v4H3Zm14 0h4v4h-4ZM3 17h4v4H3Zm14 0h4v4h-4ZM7 7l2 2m6 6 2 2m0-10-2 2m-6 6-2 2',
  ship:'m12 3 5 9v8l-5-3-5 3v-8Zm-5 9-4 7h4m10-7 4 7h-4M10 21h4',
  backup:'M4 7H2v-5m1 5a10 10 0 1 1-1 9M12 7v6l4 2',
  help:'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18M9 9a3 3 0 0 1 6 0c0 2-3 2-3 5m0 3v.1'
};
function icon(name) {
  const svg=document.createElementNS('http://www.w3.org/2000/svg','svg');
  for(const [k,v] of Object.entries({viewBox:'0 0 24 24',fill:'none',stroke:'currentColor','stroke-width':'1.7','stroke-linecap':'round','stroke-linejoin':'round','aria-hidden':'true',focusable:'false',class:'icon'})) svg.setAttribute(k,v);
  const p=document.createElementNS(svg.namespaceURI,'path');p.setAttribute('d',paths[name]||paths.help);svg.append(p);return svg;
}
document.querySelectorAll('[data-icon]').forEach(e=>e.prepend(icon(e.dataset.icon)));
function el(tag,text,cls){const e=document.createElement(tag);if(text!==undefined)e.textContent=text;if(cls)e.className=cls;return e;}
const groups={Campaign:['campaign','Your balance and campaign name.'],Asteroids:['world','Completion markers for postgame contract asteroids.'],Resources:['resources','Stored materials. Quantities can include fractions.'],Suit:['suit','Personal upgrade levels.'],Equipment:['tools','Hand tools, upgrades, and carried equipment.'],Drones:['drones','Your drone fleet and its upgrades.'],Ship:['ship','Installed modules, storage, upgrades, and switches.'],Backups:['backup','Preview and restore a previous save and its matching world.'],Guide:['help','A few things to know before you edit.']};
const names={pickaxe:'Pickaxe',hammer:'Sledgehammer',drill:'Drill',laser:'Laser',plasma:'Plasma cutter',swarm:'Missile swarm',lance:'Lance',slicer:'Slicer'};
const state={loaded:null,changes:new Map(),invalid:new Map(),group:'Campaign',restore:null,previewReady:true,busy:false};
let token=location.hash.slice(1);
try{if(token){sessionStorage.setItem('editor-token',token);history.replaceState(null,'',location.pathname);}else token=sessionStorage.getItem('editor-token')||'';}catch(_){/* Fragment remains usable when storage is unavailable. */}
function message(text,error=false){$('#message').textContent=text;$('#message').classList.toggle('error',error);}
async function api(action,data={}){
  const r=await fetch('/api/'+action,{method:'POST',headers:{'Content-Type':'application/json','X-Editor-Token':token},body:JSON.stringify(data)});
  if(!r.ok)throw new Error((await r.text()).trim()||'The editor could not complete this action.');return r.json();
}
function dirty(){return state.changes.size>0||state.invalid.size>0;}
function allowDiscard(){return !dirty()||window.confirm('Discard your unsaved edits?');}
function setBusy(b){state.busy=b;$('#scan').disabled=b;$('#reload').disabled=b;$('#open-folder').disabled=b;$('#choose-folder').disabled=b;$('#quit').disabled=b;$('#commit').disabled=b||!state.previewReady||!$('#closed-confirm').checked;$('#cancel-review').disabled=b;$('.dialog-close').disabled=b;document.querySelectorAll('.slot').forEach(x=>x.disabled=b);updateBar();}
function fmt(v,labels=names){if(Array.isArray(v))return v.length?v.map(x=>Object.hasOwn(labels,x)?labels[x]:x).join(', '):'None';if(typeof v==='boolean')return v?'On':'Off';if(v==='')return '(empty)';if(Object.hasOwn(labels,v))return labels[v];return String(v);}
function fieldText(f,v){if(f.kind==='mount'&&v===null)return 'Empty mount';if(f.kind==='drone-switches')return f.options.map(id=>`${f.labels[id]}: ${v.includes(id)?'Off':'On'}`).join(', ');return fmt(f.invert?!v:v,f.labels||names);}
function value(f){return state.changes.has(f.path)?state.changes.get(f.path):f.value;}
function pending(path){return state.changes.has(path)||state.invalid.has(path);}
function field(path){return state.loaded?.fields.find(f=>f.path===path);}
function prerequisiteMet(f){const required=field(f.requires);return !f.requires||!!required&&value(required)===1;}
function toolAvailable(id){const owned=field('tools'),active=field('tool');return !!owned&&value(owned).includes(id)&&!(active?.blockedOptions||[]).includes(id);}
function validateRelations(){
  for(const [path,problem]of state.invalid)if(problem.relation)state.invalid.delete(path);
  for(const f of state.loaded?.fields||[]){
    if(f.mount&&pending(`slots.${f.mount-1}`)&&pending(f.path))state.invalid.set(f.path,{relation:true,error:`Reset the firing change for Mount ${f.mount} before replacing its module. Save the module first, then set its firing controls.`});
    if(f.requires&&(state.changes.has(f.path)||state.changes.has(f.requires))&&value(f)>0&&!prerequisiteMet(f))state.invalid.set(f.path,{relation:true,error:`${f.label} requires ${f.requiresLabel}. Enable it or turn ${f.label} off.`});
  }
  const active=field('tool');
  if(active&&(state.changes.has('tool')||state.changes.has('tools'))&&!toolAvailable(value(active)))state.invalid.set('tool',{relation:true,error:'Choose an owned, available active tool, or reset the ownership change.'});
}
function updateBar(){
  for(const f of state.loaded?.fields||[]){
    if(f.kind!=='range')continue;
    const v=value(f),max=rangeMaximum(f);
    if(state.changes.has(f.path)&&(!Number.isInteger(v)||v<f.min||v>max))state.invalid.set(f.path,{error:`${f.label} must be a whole number from ${f.min} to ${max}.`});
    else state.invalid.delete(f.path);
  }
  validateRelations();
  const n=state.changes.size;
  $('#change-count').textContent=state.invalid.size?'Fix the highlighted values before saving':n?`${n} unsaved ${n===1?'change':'changes'}`:'No unsaved changes';
  const blocked=state.busy||!state.loaded?.supported||!!state.loaded?.world.error;
  $('#review').disabled=blocked||!n||!!state.invalid.size;$('#discard').disabled=state.busy||!dirty();
  document.querySelectorAll('.reset-field').forEach(button=>{button.disabled=state.busy||!pending(button.dataset.path);});
  document.querySelectorAll('#sections button').forEach(button=>{const n=(state.loaded?.fields||[]).filter(f=>f.group===button.dataset.group&&pending(f.path)).length;const badge=button.querySelector('.change-badge');badge.textContent=n;badge.hidden=!n;button.title=n?`${n} pending ${n===1?'change':'changes'}`:'';});
  const problems=$('#fields-validation');problems.replaceChildren();problems.hidden=!state.invalid.size;
  for(const [path,problem]of state.invalid){const button=el('button',problem.error,'validation-link');button.type='button';button.disabled=state.busy;button.addEventListener('click',()=>{const f=field(path);if(!f)return;state.group=f.group;$('#search').value='';if($('#changed-only'))$('#changed-only').checked=false;renderSection();const input=document.getElementById('field-'+path);input?.scrollIntoView({block:'center'});input?.focus();});problems.append(button);}
}
async function scan(){
  if(state.busy)return;setBusy(true);message('Looking for Steam saves…');
  try{
    const data=await api('scan',{folder:$('#folder').value});$('#slots').replaceChildren();
    for(const s of data.slots){
      const b=el('button',undefined,'slot');b.type='button';b.dataset.id=s.id;b.setAttribute('aria-pressed',String(state.loaded?.slot.id===s.id));
      b.append(el('span',s.file,'slot-file'),el('strong',s.summary?.name|| (s.file==='save.json'?'Slot 1':`Slot ${s.file.match(/\d/)[0]}`)),el('span',s.error?'Unable to read this save':`Day ${s.summary?.day??'?'} • Year ${s.summary?.year??'?'}`,'slot-campaign-meta'),el('span',`Account ${s.account}`),el('span',`Modified ${new Date(s.modified).toLocaleString()}`,'slot-modified'));
      b.addEventListener('click',()=>{if(!state.busy&&allowDiscard())loadSlot(s.id);});$('#slots').append(b);
    }
    $('#empty').hidden=data.slots.length>0||!!state.loaded;
    if(!data.slots.length)$('#slots').append(el('p','No saves found. Choose a folder below.','small muted'));
    message(data.warnings.join('\n'));
    if(state.loaded&&!data.slots.some(s=>s.id===state.loaded.slot.id)){if(!allowDiscard()){message('The selected save is outside these results. Your pending edits are still open.');return;}state.loaded=null;state.changes.clear();state.invalid.clear();$('#editor').hidden=true;$('#empty').hidden=!!data.slots.length;}
    if(!state.loaded&&data.slots.length){setBusy(false);await loadSlot(data.slots.find(x=>!x.error)?.id||data.slots[0].id);}
  }catch(e){message(e.message,true);}finally{setBusy(false);}
}
async function loadSlot(id,keepMessage=false){
  setBusy(true);
  try{
    const d=await api('load',{id});state.loaded=d;state.changes.clear();state.invalid.clear();
    $('#empty').hidden=true;$('#editor').hidden=false;$('#search').value='';$('#changed-only').checked=false;
    if(!keepMessage)message('');
    $('#slot-file').textContent=`${d.slot.file} / Account ${d.slot.account}`;
    $('#campaign-title').textContent=d.summary.name||'Your campaign';
    const mode=d.summary.sandbox?'Sandbox':d.summary.hard?'The hard way':d.summary.relaxed?'No rush':'By the contract';
    $('#campaign-meta').textContent=`Day ${d.summary.day??'?'}  ·  Year ${d.summary.year??'?'}  ·  ${mode}`;
    $('#compatibility').hidden=d.supported&&!d.world.error;
    $('#compatibility').textContent=!d.supported?`Revision ${d.summary.rev??'unknown'} is read-only. This editor supports version 1 / revision 7 Steam saves.`:`Saving is blocked: ${d.world.error}. Use Backups to restore a matching pair.`;
    $('#world-summary').textContent=d.world.error?'World needs attention':d.world.present?`World paired · ${d.world.grid}³ grid · ${d.world.bodies} detached bodies`:'No world file in this slot';
    const dl=$('#file-meta');dl.replaceChildren();
    for(const [k,v] of [['Last modified',new Date(d.slot.modified).toLocaleString()],['Save file',d.slot.path],['World file',d.slot.worldFile],['World size',d.world.present?`${(d.world.bytes/1048576).toFixed(2)} MiB (base64)`:'Not present'],['Revision',String(d.summary.rev??'Unknown')],['Backups',d.backupFolder]])dl.append(el('dt',k),el('dd',v));
    document.querySelectorAll('.slot').forEach(b=>{b.setAttribute('aria-pressed',String(b.dataset.id===id));if(b.dataset.id===id){b.querySelector('strong').textContent=d.summary.name||d.slot.file;b.querySelector('.slot-campaign-meta').textContent=`Day ${d.summary.day??'?'} • Year ${d.summary.year??'?'}`;b.querySelector('.slot-modified').textContent=`Modified ${new Date(d.slot.modified).toLocaleString()}`;}});
    buildNav();renderSection();
  }catch(e){message(e.message,true);}finally{setBusy(false);}
}
function buildNav(){
  $('#sections').replaceChildren();
  for(const [name,[glyph]]of Object.entries(groups)){
    const b=el('button',name);b.type='button';b.dataset.group=name;b.setAttribute('aria-label',name);b.prepend(icon(glyph));b.setAttribute('aria-current',String(name===state.group));const badge=el('span','','change-badge');badge.setAttribute('aria-hidden','true');badge.hidden=true;b.append(badge);
    b.addEventListener('click',()=>{state.group=name;$('#search').value='';$('#changed-only').checked=false;renderSection();});$('#sections').append(b);
  }
}
function renderSection(){
  if(!state.loaded)return;
  const query=$('#search').value.trim().toLowerCase(),searching=!!query,changedOnly=$('#changed-only').checked;
  $('#sections').querySelectorAll('button').forEach((b,i)=>b.setAttribute('aria-current',String(!searching&&Object.keys(groups)[i]===state.group)));
  $('#section-title').textContent=changedOnly?'Changed fields':searching?'Search results':state.group;
  $('#section-description').textContent=(changedOnly?'Your pending edits across all sections.':searching?'Matching names and saved IDs.':groups[state.group][1])+(state.loaded.summary.ownBuilds===true&&['Suit','Equipment','Drones','Ship'].includes(state.group)?' Separate gear is enabled. Personal equipment controls edit the host’s build; other players’ builds are retained.':'');
  $('#fields').hidden=!searching&&!changedOnly&&['Guide','Backups'].includes(state.group);$('#guide').hidden=searching||changedOnly||state.group!=='Guide';$('#backups').hidden=searching||changedOnly||state.group!=='Backups';
  $('#fields').replaceChildren();
  const fields=state.loaded.fields.filter(f=>(!changedOnly||pending(f.path))&&(searching?`${f.label} ${f.path} ${f.group} ${(f.options||[]).join(' ')} ${Object.values(f.labels||{}).join(' ')}`.toLowerCase().includes(query):changedOnly||f.group===state.group));
  fields.forEach(renderField);
  if(!fields.length&&!$('#fields').hidden)$('#fields').append(el('p',changedOnly?'No pending edits match this view.':searching?'No settings match your search.':state.group==='Asteroids'?'This save has no editable postgame completion list. Enter postgame in the game, then reload the slot. Missing or unreadable completion lists are left untouched.':'This save has no supported fields in this section.','muted'));
  if(state.group==='Backups')renderBackups();updateBar();
}
function renderField(f){
  const listKind=['tools','drones','drone-switches'].includes(f.kind),groupKind=listKind||f.kind==='asteroids';
  const row=el('div',undefined,'field'+(listKind?' tools':f.kind==='asteroids'?' asteroids':f.kind==='range'?' range-field':'')),info=el('div',undefined,'field-info');
  const id='field-'+f.path,label=el(groupKind?'h4':'label',f.label);label.id=id+'-label';if(!groupKind)label.htmlFor=id;info.append(label,el('p',f.storage||f.path,'field-id'),el('p',f.hint||'','hint'));info.lastChild.id=id+'-hint';row.append(info);
  row.dataset.path=f.path;
  const resetField=el('button','Reset','reset-field');resetField.type='button';resetField.dataset.path=f.path;resetField.setAttribute('aria-label',`Reset ${f.label} to loaded value`);resetField.title='Reset to loaded value';resetField.disabled=!pending(f.path);resetField.addEventListener('click',()=>{state.changes.delete(f.path);state.invalid.delete(f.path);renderSection();document.getElementById(id)?.focus();});info.append(resetField);
  const disabled=!state.loaded.supported||!!state.loaded.world.error||!!f.readOnly;
  if(f.requires){const help=el('p',`${f.label} requires ${f.requiresLabel}.`,'dependency-note small');info.append(help);}
  if(f.kind==='asteroids'){
    renderAsteroids(f,row,id,disabled);
  }else if(f.kind==='drones'||f.kind==='drone-switches'){
    const list=el('div',undefined,'tools-list drone-control');list.id=id;list.setAttribute('role','group');list.setAttribute('aria-labelledby',id+'-label');list.setAttribute('aria-describedby',id+'-hint');list.tabIndex=-1;
    const switches=f.kind==='drone-switches',controls=[];
    for(const key of f.options){
      const wrap=el('label',undefined,'tool-choice'),input=el('input'),caption=el('span'),status=el('small','','small muted');input.type='checkbox';if(switches)input.setAttribute('role','switch');input.setAttribute('aria-label',f.labels[key]);caption.append(el('strong',f.labels[key]),status);wrap.append(input,caption);list.append(wrap);controls.push({key,input,status});
      input.addEventListener('change',()=>{const selected=new Set(value(f));if(switches?!input.checked:input.checked)selected.add(key);else selected.delete(key);const next=f.value.filter(x=>selected.has(x));for(const x of f.options)if(selected.has(x)&&!next.includes(x))next.push(x);change(f,next,row);});
    }
    const sync=()=>{const owned=field('drones'),master=field('shipDrones');for(const {key,input,status}of controls){const has=owned&&value(owned).includes(key);input.disabled=disabled||(switches&&!has);input.checked=switches?has&&!value(f).includes(key):value(f).includes(key);status.textContent=switches?(!has?'Not owned':!input.checked?'Off':master&&!value(master)?'On · master switch is off':'On'):'';}};
    list.addEventListener('limitschange',sync);sync();row.append(list);
    const unknown=f.value.filter(x=>!f.options.includes(x));if(unknown.length){const note=el('p',`${unknown.length} other saved ${switches?'switch':'drone'} ${unknown.length===1?'ID is':'IDs are'} preserved.`,'small muted');note.append(el('code',unknown.join(', '),'field-id'));row.append(note);}
  }else if(f.kind==='range'){
    renderRange(f,row,id,disabled);
  }else if(f.kind==='tools'){
    const list=el('div',undefined,'tools-list');list.setAttribute('role','group');list.setAttribute('aria-label',f.label);list.id=id;
    for(const key of new Set([...f.options,...f.value])){
      const wrap=el('label',undefined,'tool-choice'),c=el('input');c.type='checkbox';c.checked=value(f).includes(key);c.disabled=disabled||key==='pickaxe';wrap.append(c,el('span',names[key]||key));list.append(wrap);
      c.addEventListener('change',()=>{let a=[...value(f)].filter(x=>x!==key);if(c.checked)a.push(key);change(f,a,row);});
    }
    row.append(list);
  }else{
    const control=el('div',undefined,'field-control');let input;
    if(['select','enum','mount'].includes(f.kind)){
      input=el('select');for(const key of new Set(f.options)){const opt=el('option',f.labels?.[key]||names[key]|| (key?key[0].toUpperCase()+key.slice(1):'Empty mount'));opt.value=key;input.append(opt);}input.value=value(f)??'';
    }else{
      input=el('input');input.type=f.kind==='bool'?'checkbox':f.kind==='number'?'number':'text';
      if(f.kind==='bool'){input.checked=f.invert?!value(f):value(f);input.setAttribute('role','switch');}else input.value=value(f);
      if(f.kind==='number'){input.min=f.min;input.max=f.max;input.step=f.step===1?'1':'any';input.inputMode=f.step===1?'numeric':'decimal';}
      if(f.kind==='text')input.maxLength=64;
    }
    input.id=id;input.disabled=disabled;input.setAttribute('aria-describedby',id+'-hint '+id+'-error');input.classList.toggle('changed',state.changes.has(f.path));
    const error=el('p','','error-text');error.id=id+'-error';error.setAttribute('aria-live','polite');
    if(state.invalid.has(f.path)){const saved=state.invalid.get(f.path);if(saved.draft!==undefined)input.value=saved.draft;error.textContent=saved.error;input.setAttribute('aria-invalid','true');}
    if(f.mount){
      const note=el('p','','small muted');control.append(note);
      const sync=()=>{const replaced=pending(`slots.${f.mount-1}`);input.disabled=disabled||replaced;note.textContent=replaced?'Save or reset the module change to edit its firing controls.':'';};
      control.addEventListener('limitschange',sync);sync();
    }
    if(f.path==='tool'){
      const sync=()=>{for(const option of input.options){option.disabled=!toolAvailable(option.value);option.textContent=(names[option.value]||option.value)+(option.disabled?' — unavailable':'');}error.textContent=state.invalid.get('tool')?.error||'';input.setAttribute('aria-invalid',String(state.invalid.has('tool')));};
      control.addEventListener('limitschange',sync);sync();
    }
    input.addEventListener('input',()=>{
      let v=f.kind==='bool'?(f.invert?!input.checked:input.checked):input.value,err='';
      if(f.kind==='enum')v=Number(input.value);
      if(f.kind==='mount'&&v==='')v=null;
      if(f.kind==='number'){
        v=Number(input.value);if(input.value.trim()===''||!Number.isFinite(v)||v<f.min||v>f.max||(f.step===1&&!Number.isInteger(v)))err=`Enter ${f.step===1?'a whole number':'a number'} from ${f.min} to ${f.max}.`;
      }else if(f.kind==='text'&&([...v].length>32||/[\x00-\x1f]/.test(v)))err='Use up to 32 characters without control characters.';
      if(err){state.invalid.set(f.path,{draft:input.value,error:err});error.textContent=err;input.setAttribute('aria-invalid','true');updateBar();return;}
      state.invalid.delete(f.path);error.textContent='';input.removeAttribute('aria-invalid');change(f,v,row);
    });
    control.append(input,error);row.append(control);
  }
  $('#fields').append(row);
}
function rangeMaximum(f){
  if(!f.stockStep)return f.max;
  const stockField=state.loaded.fields.find(x=>x.path==='chargeUps.stock');
  const n=stockField?value(stockField):0;
  const stock=Number.isInteger(n)&&n>=0&&n<=stockField?.max?n:0;
  return Math.round((f.baseMax+f.stockStep*stock)*(f.capacityMultiplier||1));
}
function renderRange(f,row,id,disabled){
  const control=el('div',undefined,'range-control'),input=el('input'),readout=el('output'),bounds=el('p','','range-bounds'),note=el('p','','range-note'),reset=el('button');
  const toggle=f.max===1&&!f.stockStep;
  input.id=id;input.type=toggle?'checkbox':'range';input.min=f.min;input.step=1;
  if(toggle)input.setAttribute('role','switch');
  input.setAttribute('aria-describedby',id+'-hint '+id+'-note');
  readout.setAttribute('for',id);readout.id=id+'-value';note.id=id+'-note';reset.type='button';
  const top=el('div',undefined,toggle?'range-toggle':'range-readout');
  if(toggle)top.append(input,readout);else{top.append(el('span','Selected','small muted'),readout);}
  control.append(top);if(!toggle)control.append(input,bounds);control.append(note,reset);row.append(control);
  function sync(){
    const v=value(f),max=rangeMaximum(f),outside=!Number.isInteger(v)||v<f.min||v>max;
    input.max=max;input.disabled=disabled||outside||(!prerequisiteMet(f)&&v===0);
    if(toggle)input.checked=v===1;else{input.value=Math.max(f.min,Math.min(max,v));input.setAttribute('aria-valuetext',`${v} of ${max}`);}
    readout.textContent=outside?`${state.changes.has(f.path)?'Selected':'Saved'}: ${v}`:toggle?(v?'On':'Off'):`${v} / ${max}`;
    bounds.textContent=`${f.min} – ${max}`;control.classList.toggle('changed',state.changes.has(f.path));
    const target=Math.max(f.min,Math.min(max,Math.floor(v)));
    note.hidden=!outside;reset.hidden=!outside;reset.disabled=disabled;reset.textContent=`Set to ${target}`;
    note.textContent=state.changes.has(f.path)?`Your edit is outside ${f.min}–${max}. Choose a value in range or discard the edit.`:`Saved value ${v} is outside ${f.min}–${max}. It stays unchanged until you choose a value in range.`;
    note.classList.toggle('error-text',outside&&state.changes.has(f.path));
    reset.onclick=()=>{change(f,target,row);};
  }
  input.addEventListener('input',()=>change(f,toggle?Number(input.checked):Number(input.value),row));
  control.addEventListener('limitschange',sync);sync();
}
function renderAsteroids(f,row,id,disabled){
  const toolbar=el('div',undefined,'asteroid-toolbar'),count=el('p','','small');count.id=id+'-count';count.setAttribute('role','status');
  const actions=el('div',undefined,'asteroid-actions'),all=el('button','Mark all complete'),clear=el('button','Clear known completions');all.type=clear.type='button';actions.append(all,clear);toolbar.append(count,actions);row.append(toolbar);
  const list=el('div',undefined,'asteroid-list');list.id=id;list.setAttribute('role','group');list.setAttribute('aria-labelledby',id+'-label');list.setAttribute('aria-describedby',id+'-hint');
  const controls=new Map();
  function sync(){
    const selected=value(f),n=f.options.filter(key=>selected.includes(key)).length;
    count.textContent=`${n} of ${f.options.length} marked complete`;
    all.disabled=disabled||n===f.options.length;clear.disabled=disabled||n===0;
    for(const [key,control] of controls){control.checked=selected.includes(key);control.closest('label').classList.toggle('changed',control.checked!==f.value.includes(key));}
  }
  function choose(ids){
    const selected=new Set(ids);
    // Keep original ordering and every unrecognized ID. Reversing a checkbox
    // change restores the original array rather than making a reorder-only edit.
    const next=f.value.filter(key=>!f.options.includes(key)||selected.has(key));
    for(const key of f.options)if(selected.has(key)&&!next.includes(key))next.push(key);
    change(f,next,row);sync();
  }
  for(const key of f.options){
    const choice=el('label',undefined,'tool-choice asteroid-choice'),input=el('input'),caption=el('span');input.type='checkbox';input.disabled=disabled;input.setAttribute('aria-label',f.labels[key]);
    caption.append(el('strong',f.labels[key]),el('small',key));choice.append(input,caption);list.append(choice);controls.set(key,input);
    input.addEventListener('change',()=>{const selected=new Set(value(f));if(input.checked)selected.add(key);else selected.delete(key);choose(selected);});
  }
  all.addEventListener('click',()=>choose(f.options));clear.addEventListener('click',()=>choose([]));row.append(list);
  const unknown=f.value.filter(key=>!f.options.includes(key));
  if(unknown.length){const note=el('p','Other saved IDs are preserved: ','small muted asteroid-unknown');note.append(el('code',unknown.join(', ')));row.append(note);}
  sync();
}
function change(f,v,row){
  if(JSON.stringify(v)===JSON.stringify(f.value))state.changes.delete(f.path);else state.changes.set(f.path,v);
  updateBar();document.querySelectorAll('.range-control,.field-control,.drone-control').forEach(control=>control.dispatchEvent(new Event('limitschange')));
  row.querySelectorAll('input:not([type=checkbox]),select').forEach(e=>e.classList.toggle('changed',state.changes.has(f.path)));
}
function renderBackups(){
  const box=$('#backups');box.replaceChildren();box.append(el('p','Each restore replaces this slot’s save and world, then advances the save timestamp. Your current files are backed up first.','small muted'));
  if(!state.loaded.backups.length){box.append(el('h4','No backups yet'),el('p','Your first backup will appear here after saving an edit.','small'));return;}
  for(const b of state.loaded.backups){const row=el('div',undefined,'backup-row'),info=el('div');info.append(el('strong',b.summary?.name||'Saved campaign'),el('p',new Date(b.created).toLocaleString()),el('p',b.summary?summaryText(b.summary):'Older backup — campaign details appear in the preview.'),el('p',`${(b.bytes/1048576).toFixed(2)} MiB · save and available world`));const button=el('button','Restore');button.disabled=!state.loaded.supported;button.addEventListener('click',()=>{if(!state.busy&&allowDiscard())openReview(b);});row.append(info,button);box.append(row);}
}
function summaryText(s){return `Day ${s.day??'?'} · Year ${s.year??'?'} · ${Number(s.credits??0).toLocaleString()} credits`;}
async function openReview(backup=null){
  state.restore=backup;state.previewReady=!backup;$('#review-list').replaceChildren();$('#closed-confirm').checked=false;$('#commit').disabled=true;$('#dialog-error').textContent='';
  $('#review-title').textContent=backup?'Restore this backup?':'Review your changes';
  $('#review-description').textContent=backup?`Restore ${state.loaded.slot.file} from ${new Date(backup.created).toLocaleString()}.`:`Write ${state.changes.size} ${state.changes.size===1?'change':'changes'} to ${state.loaded.slot.file}.`;
  $('#commit').replaceChildren(icon('save'),document.createTextNode(backup?'Back up & restore':'Back up & save'));
  if(!backup)for(const [path,v]of state.changes){const f=state.loaded.fields.find(x=>x.path===path),row=el('div',undefined,'diff-row');row.append(el('strong',f.label),el('span',`Before: ${fieldText(f,f.value)}`),el('b',`After: ${fieldText(f,v)}`));if(f.kind==='mount')row.append(el('p','This mount’s firing controls reset to enabled, primary fire. Set the new gun’s mode after saving.','small'));$('#review-list').append(row);}
  $('#review-dialog').showModal();
  if(backup){
    $('#review-list').append(el('p','Checking this backup and comparing saved data…'));
    try{const preview=await api('preview-restore',{id:state.loaded.slot.id,version:state.loaded.version,backup:backup.id});
      if(!$('#review-dialog').open||state.restore!==backup)return;
      const box=$('#review-list');box.replaceChildren();box.append(el('h3',preview.summary.name||'Saved campaign'),el('p',summaryText(preview.summary)),el('p',preview.worldChanged?(preview.worldPresent?'The paired world will be replaced.':'The current world file will be removed; this backup has no world.'):'The paired world is unchanged.'),el('p',`${preview.total} saved ${preview.total===1?'field differs':'fields differ'}. The entire backup is restored, including fields outside the editor.`));
      for(const diff of preview.differences){const row=el('div',undefined,'diff-row');row.append(el('strong',diff.label));if(diff.technical)row.append(el('code',diff.path,'field-id'));row.append(el('span',`Before: ${diff.before}`),el('b',`After: ${diff.after}`));box.append(row);}
      if(preview.total>preview.differences.length)box.append(el('p',`Showing the first ${preview.differences.length} differences. Remaining fields will also be restored.`));
      state.previewReady=true;$('#commit').disabled=state.busy||!$('#closed-confirm').checked;
    }catch(e){if($('#review-dialog').open&&state.restore===backup){$('#review-list').replaceChildren();$('#dialog-error').textContent=e.message;}}
  }
}
async function commit(){
  if(state.busy||!state.previewReady||!$('#closed-confirm').checked)return;setBusy(true);$('#dialog-error').textContent='';
  try{
    const result=await api(state.restore?'restore':'write',{id:state.loaded.slot.id,version:state.loaded.version,changes:state.restore?[]:[...state.changes].map(([path,value])=>({path,value})),backup:state.restore?.id||'',confirmed:true});
    $('#review-dialog').close();message(`${state.restore?'Backup restored':'Changes saved'}. Backup: ${result.backupFolder} / ${result.backup}`);state.restore=null;
    // A successful write is final even if refreshing the view later fails.
    state.changes.clear();state.invalid.clear();await loadSlot(state.loaded.slot.id,true);
  }catch(e){$('#dialog-error').textContent=e.message;}finally{setBusy(false);}
}
$('#scan').addEventListener('click',scan);$('#open-folder').addEventListener('click',scan);$('#folder').addEventListener('keydown',e=>{if(e.key==='Enter')scan();});
$('#reload').addEventListener('click',()=>{if(!state.busy&&state.loaded&&allowDiscard())loadSlot(state.loaded.slot.id);});
$('#search').addEventListener('input',renderSection);
$('#changed-only').addEventListener('change',renderSection);
$('#fields').addEventListener('change',()=>{if($('#changed-only').checked)renderSection();});
$('#technical-details').addEventListener('change',()=>{document.body.classList.toggle('show-technical',$('#technical-details').checked);});
$('#fields').addEventListener('submit',e=>e.preventDefault());
$('#discard').addEventListener('click',()=>{state.changes.clear();state.invalid.clear();renderSection();});
$('#review').addEventListener('click',()=>openReview());$('#closed-confirm').addEventListener('change',()=>{$('#commit').disabled=!$('#closed-confirm').checked||state.busy||!state.previewReady;});
$('#cancel-review').addEventListener('click',()=>{if(!state.busy)$('#review-dialog').close();});
$('#review-dialog').addEventListener('cancel',e=>{if(state.busy)e.preventDefault();});
$('#commit').addEventListener('click',commit);
$('#quit').addEventListener('click',async()=>{if(!allowDiscard())return;try{await api('quit');state.changes.clear();state.invalid.clear();$('#editor').hidden=true;$('#empty').hidden=true;message('Editor stopped. You can close this tab and start the game.');document.querySelectorAll('button,input,select').forEach(x=>x.disabled=true);}catch(e){message(e.message,true);}});
window.addEventListener('beforeunload',e=>{if(dirty()){e.preventDefault();e.returnValue='';}});
$('#choose-folder').addEventListener('click',async()=>{if(state.busy)return;setBusy(true);message('Choose a folder in the Windows dialog.');try{const result=await api('choose-folder');if(result.folder){$('#folder').value=result.folder;setBusy(false);await scan();}else message('Folder selection cancelled.');}catch(e){message(e.message,true);}finally{setBusy(false);}});
async function start(){try{const info=await api('info');$('#choose-folder').hidden=!info.folderPicker;$('#editor-version').textContent=`Editor ${info.version||'dev'}`;}catch(_){/* Discovery remains available if version information fails. */}await scan();}
if(!token)message('Open the full address printed by the editor to connect this tab.',true);else start();
