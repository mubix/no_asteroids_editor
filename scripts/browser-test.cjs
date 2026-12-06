/* Browser acceptance tests use synthetic data only. Requires playwright and @axe-core/playwright. */
'use strict';
const { chromium } = require('playwright');
const AxeBuilder = require('@axe-core/playwright').default;
const fs = require('node:fs/promises');
const os = require('node:os');
const path = require('node:path');
const { spawn } = require('node:child_process');
const assert = require('node:assert/strict');

(async()=>{
  const root=await fs.mkdtemp(path.join(os.tmpdir(),'no-asteroids-ui-'));
  const remote=path.join(root,'userdata','12345','5527800','remote');await fs.mkdir(remote,{recursive:true});
  const save={v:1,writer:2,at:1000,account:'synthetic',world:42,ach:[],progress:{},save:{version:1,rev:7,name:'The long way home',day:18,year:2,credits:42000,rock:125.5,bank:Array.from({length:23},(_,i)=>i>4?i*1.125:0),skills:{air:4,cargo:6,compact:2,jet:3,legs:2,yield:5,buyers:3,luck:3,tether:1,scan:2,lamp:1,phones:1,nav:1,hop:0},tools:['pickaxe','drill'],tool:'drill',toolsHad:['pickaxe','drill'],toolsAway:['hammer'],toolUps:{power:3,rate:4,radius:2},gear:{shaped:2,rig:1,quake:1,singularity:0,beacon:1,booster:2,heavy:1},charges:6,chargeUps:{blast:2,stock:2,auto:2,free:1,boost:{future_charge:9}},droneUps:{digger:{power:2,rate:3,range:0,blast:0,reload:0,tank:0,swarm:1}},gunUps:{caliber:2,power:2,rate:3,hold:1},stored:{turret:1,oxygen:0},slots:['turret','oxygen',null,null,null,null],slotsOpen:3,panels:2,crew:1,ownBuilds:false,gunOff:[],gunAuto:[0,99],gunAlt:[],gunFollow:[],gunChain:false,drones:['digger','future_drone'],droneOff:['future_switch'],lampOff:false,anchorOff:false,gravity:true,shipGuns:true,shipDrones:true,unknown:{preserve:9001}}};
  save.save.post={cleared:['duck','future_shape'],done:3,paid:1250,offers:[{shape:'cat',id:99}],rock:{shape:'bone',seed:1337}};save.save.clearedPast=['smiley'];
  const header=Buffer.from(JSON.stringify({stamp:42,n:320,seed:1337,totalVol:5000000,bodies:[],sizes:[3,2]}));const prefix=Buffer.alloc(4);prefix.writeUInt32LE(header.length);const world=Buffer.concat([prefix,header,Buffer.from([1,2,3,4,5])]).toString('base64');
  const saveFile=path.join(remote,'save.json');await fs.writeFile(saveFile,JSON.stringify(save));await fs.writeFile(path.join(remote,'world.b64'),world);
  const second=structuredClone(save);second.save.name='A fresh start';second.save.day=2;second.save.post=null;second.save.crew=2;second.save.skills.air=50;await fs.writeFile(path.join(remote,'save-2.json'),JSON.stringify(second));await fs.writeFile(path.join(remote,'world-2.b64'),world);
  await fs.utimes(path.join(remote,'save-2.json'),new Date('2026-01-01'),new Date('2026-01-01'));
  const child=spawn(process.env.EDITOR_BINARY||path.resolve('no-asteroids-editor'),['--no-browser','--folder',root],{stdio:['ignore','pipe','pipe']});
  let browser;const errors=[];
  try{
    const url=await new Promise((resolve,reject)=>{let output='';const timeout=setTimeout(()=>reject(new Error('Editor launch timed out')),20000);child.stdout.on('data',b=>{output+=b;const m=output.match(/http:\/\/127\.0\.0\.1:\d+\/#[a-f0-9]+/);if(m){clearTimeout(timeout);resolve(m[0]);}});child.on('error',reject);child.on('exit',code=>{clearTimeout(timeout);reject(new Error('Editor exited: '+code));});});
    browser=await chromium.launch({headless:true});const context=await browser.newContext({viewport:{width:1440,height:1000}});const page=await context.newPage();page.on('pageerror',e=>errors.push(e.message));
    const saveChanges=async()=>{await page.locator('#review').click();await page.locator('#closed-confirm').check();await page.locator('#commit').click();await page.locator('#review-dialog').waitFor({state:'hidden'});await page.waitForFunction(()=>!document.querySelector('#reload').disabled);};
    await page.goto(url);await page.locator('#campaign-title').filter({hasText:'The long way home'}).waitFor();
    assert.equal(await page.locator('.slot').count(),2);
    assert.match(await page.locator('.slot').first().textContent(),/Modified/);
    assert.match(await page.locator('#editor-version').textContent(),/Editor/);
    assert.equal(await page.locator('#choose-folder').isVisible(),false);
    assert.equal(await page.locator('.field-id').first().isVisible(),false);
    await page.locator('#technical-details').check();assert.equal(await page.locator('.field-id').first().isVisible(),true);await page.locator('#technical-details').uncheck();
    // Reset individual fields, including invalid drafts, and filter edits across sections.
    await page.locator('#field-credits').fill('123');
    assert.equal(await page.getByRole('button',{name:'Campaign',exact:true}).locator('.change-badge').textContent(),'1');
    await page.getByRole('button',{name:'Suit',exact:true}).click();await page.getByRole('slider',{name:'Air tanks',exact:true}).press('End');
    await page.locator('#changed-only').check();assert.equal(await page.locator('#fields .field').count(),2);
    await page.getByRole('button',{name:'Reset Credits to loaded value',exact:true}).click();assert.equal(await page.locator('#fields .field').count(),1);
    await page.getByRole('button',{name:'Reset Air tanks to loaded value',exact:true}).click();assert.equal(await page.locator('#fields .field').count(),0);
    await page.getByRole('button',{name:'Campaign',exact:true}).click();await page.locator('#field-credits').fill('-1');
    await page.getByRole('button',{name:'Reset Credits to loaded value',exact:true}).click();assert.equal(await page.locator('#field-credits').inputValue(),'42000');assert.equal(await page.locator('#discard').isDisabled(),true);
    assert.ok(await page.locator('#world-summary').textContent().then(x=>x.includes('World paired')));
    // No remote network dependencies should be requested.
    const external=[];page.on('request',r=>{if(!r.url().startsWith(new URL(url).origin))external.push(r.url());});
    const axe=await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21aa']).analyze();assert.deepEqual(axe.violations.map(v=>({id:v.id,nodes:v.nodes.map(n=>n.target)})),[]);
    if(process.env.SCREENSHOT_DIR){await fs.mkdir(process.env.SCREENSHOT_DIR,{recursive:true});await page.screenshot({path:path.join(process.env.SCREENSHOT_DIR,'campaign.png'),fullPage:true});}
    await page.locator('#field-credits').fill('250000');await page.locator('#review').click();await page.locator('#review-dialog').waitFor({state:'visible'});
    assert.equal(await page.locator('#commit').isDisabled(),true);assert.match(await page.locator('#review-list').textContent(),/250000/);
    if(process.env.SCREENSHOT_DIR)await page.locator('#review-dialog').screenshot({path:path.join(process.env.SCREENSHOT_DIR,'review.png')});
    await page.locator('#closed-confirm').check();await page.locator('#commit').click();await page.locator('#review-dialog').waitFor({state:'hidden'});await page.locator('#review').waitFor();
    await page.waitForFunction(()=>document.querySelector('#field-credits')?.value==='250000'&&!document.querySelector('#reload').disabled);
    let disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.credits,250000);assert.deepEqual(disk.save.unknown,save.save.unknown);assert.equal(await fs.readFile(path.join(remote,'world.b64'),'utf8'),world);
    await page.getByRole('button',{name:'Resources',exact:true}).click();await page.locator('#field-bank\\.5').fill('0.125');
    await page.locator('#review').click();await page.locator('#closed-confirm').check();await page.locator('#commit').click();await page.locator('#review-dialog').waitFor({state:'hidden'});await page.waitForFunction(()=>!document.querySelector('#reload').disabled);
    disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.bank[5],0.125);
    await page.getByRole('button',{name:'Backups',exact:true}).click();assert.equal(await page.locator('.backup-row').count(),2);
    // Cancelling a restore preview retains edits even after acknowledging the discard prompt.
    await page.getByRole('button',{name:'Campaign',exact:true}).click();await page.locator('#field-credits').fill('1000');await page.getByRole('button',{name:'Backups',exact:true}).click();
    page.once('dialog',dialog=>dialog.accept());await page.locator('.backup-row').last().getByRole('button',{name:'Restore',exact:true}).click();await page.locator('#review-list').filter({hasText:'The paired world is unchanged.'}).waitFor();await page.locator('#cancel-review').click();
    await page.locator('#changed-only').check();assert.equal(await page.locator('#field-credits').inputValue(),'1000');await page.locator('#discard').click();await page.getByRole('button',{name:'Backups',exact:true}).click();
    assert.match(await page.locator('.backup-row').last().textContent(),/Day 18.*Year 2.*42,000 credits/);
    await page.locator('.backup-row').last().getByRole('button',{name:'Restore',exact:true}).click();
    await page.locator('#review-list').filter({hasText:'The paired world is unchanged.'}).waitFor();assert.match(await page.locator('#review-list').textContent(),/Before: 250000.*After: 42000/);assert.match(await page.locator('#review-list').textContent(),/Space ice/);
    if(process.env.SCREENSHOT_DIR)await page.locator('#review-dialog').screenshot({path:path.join(process.env.SCREENSHOT_DIR,'restore.png')});await page.locator('#closed-confirm').check();await page.locator('#commit').click();await page.locator('#review-dialog').waitFor({state:'hidden'});await page.waitForFunction(()=>!document.querySelector('#reload').disabled);
    disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.credits,42000);assert.equal(disk.save.bank[5],save.save.bank[5]);assert.equal(await page.locator('.backup-row').count(),3);
    // Quantities retain precise number inputs; bounded levels use keyboard-accessible sliders.
    await page.locator('#search').fill('credits');await page.locator('#field-credits').fill('-1');assert.equal(await page.locator('#review').isDisabled(),true);await page.locator('#discard').click();
    await page.locator('#search').fill('air');const air=page.getByRole('slider',{name:'Air tanks',exact:true});
    assert.equal(await air.getAttribute('max'),'12');await air.focus();await air.press('End');await air.press('ArrowRight');assert.equal(await air.inputValue(),'12');await air.press('Home');await air.press('ArrowLeft');assert.equal(await air.inputValue(),'0');
    for(let i=0;i<5;i++)await air.press('ArrowRight');
    await page.locator('#review').click();assert.match(await page.locator('#review-list').textContent(),/Before: 4.*After: 5/);await page.locator('#cancel-review').click();await saveChanges();
    disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.skills.air,5);
    await page.getByRole('button',{name:'Suit',exact:true}).click();
    assert.equal(await page.locator('#fields input[type=number]').count(),0);
    const phones=page.getByRole('switch',{name:'Headphones',exact:true});await phones.uncheck();await saveChanges();disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.skills.phones,0);
    await page.locator('#reload').click();await page.waitForFunction(()=>!document.querySelector('#reload').disabled);
    const sliderAxe=await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21aa']).analyze();assert.deepEqual(sliderAxe.violations.map(v=>({id:v.id,nodes:v.nodes.map(n=>n.target)})),[]);
    if(process.env.SCREENSHOT_DIR){await page.setViewportSize({width:1440,height:1200});await page.evaluate(()=>window.scrollTo(0,0));await page.screenshot({path:path.join(process.env.SCREENSHOT_DIR,'upgrades.png')});await page.setViewportSize({width:1440,height:1000});}
    // Prerequisites follow proposed values and can be repaired with a field reset.
    const nav=page.getByRole('switch',{name:'Landing navigator',exact:true}),hop=page.getByRole('switch',{name:'Hop',exact:true});
    await nav.uncheck();assert.equal(await hop.isDisabled(),true);await nav.check();await hop.check();await nav.uncheck();assert.equal(await page.locator('#review').isDisabled(),true);assert.match(await page.locator('#fields-validation').textContent(),/Hop requires Landing navigator/);
    await page.getByRole('button',{name:'Reset Landing navigator to loaded value',exact:true}).click();assert.equal(await page.locator('#review').isDisabled(),false);await page.getByRole('button',{name:'Reset Hop to loaded value',exact:true}).click();assert.equal(await page.locator('#discard').isDisabled(),true);
    // Positive labels keep the game's inverse boolean representation on disk.
    await page.getByRole('button',{name:'Ship',exact:true}).click();await page.getByRole('switch',{name:'Searchlight enabled',exact:true}).uncheck();
    await page.locator('#review').click();assert.match(await page.locator('#review-list').textContent(),/Before: On.*After: Off/);await page.locator('#cancel-review').click();await saveChanges();disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.lampOff,true);
    // Dynamic charge limits follow pending Stock edits, even when search hides counts.
    await page.getByRole('button',{name:'Equipment',exact:true}).click();
    const stock=page.getByRole('slider',{name:'Charge stock',exact:true}),charges=page.getByRole('slider',{name:'Mining charges',exact:true});
    assert.equal(await charges.getAttribute('max'),'20');await stock.press('End');assert.equal(await stock.inputValue(),'6');assert.equal(await charges.getAttribute('max'),'36');await charges.press('End');
    await page.locator('#search').fill('Charge stock');await stock.press('Home');assert.equal(await page.locator('#review').isDisabled(),true);
    await page.locator('#search').fill('');assert.equal(await charges.isDisabled(),true);await charges.locator('..').getByRole('button',{name:'Set to 12',exact:true}).click();assert.equal(await page.locator('#review').isDisabled(),false);
    await page.locator('#discard').click();assert.equal(await stock.inputValue(),'2');assert.equal(await charges.inputValue(),'6');assert.equal(await charges.getAttribute('max'),'20');
    await charges.press('End');await stock.press('End');await charges.press('End');await saveChanges();disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.charges,36);assert.equal(disk.save.chargeUps.stock,6);
    assert.equal(await page.getByRole('slider',{name:'Mining rigs',exact:true}).getAttribute('max'),'3');
    await page.getByRole('button',{name:'Drones',exact:true}).click();assert.equal(await page.getByRole('slider').count(),3);assert.equal(await page.locator('#field-droneUps\\.digger\\.tank').count(),0);
    // Drone ownership, disabled preferences and unknown IDs round-trip together.
    const ownedDrones=page.getByRole('group',{name:'Owned drones',exact:true}),droneSwitches=page.getByRole('group',{name:'Individual drone switches',exact:true});
    assert.equal(await droneSwitches.getByRole('switch',{name:'Prospector',exact:true}).isDisabled(),true);
    await ownedDrones.getByRole('checkbox',{name:'Prospector',exact:true}).check();assert.equal(await droneSwitches.getByRole('switch',{name:'Prospector',exact:true}).isDisabled(),false);
    await droneSwitches.getByRole('switch',{name:'Digger',exact:true}).uncheck();await saveChanges();disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.deepEqual(disk.save.drones,['digger','future_drone','miner']);assert.deepEqual(disk.save.droneOff,['future_switch','digger']);
    const droneAxe=await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21aa']).analyze();assert.deepEqual(droneAxe.violations.map(v=>v.id),[]);
    if(process.env.SCREENSHOT_DIR){await page.locator('#reload').click();await page.waitForFunction(()=>!document.querySelector('#reload').disabled);await page.setViewportSize({width:1440,height:1600});await page.evaluate(()=>window.scrollTo(0,0));await page.screenshot({path:path.join(process.env.SCREENSHOT_DIR,'drones.png'),fullPage:true});await page.setViewportSize({width:1440,height:1000});}
    // Existing over-limit levels are displayed exactly, preserved on unrelated writes,
    // and changed into range only by an explicit action.
    await page.locator('.slot').filter({hasText:'A fresh start'}).click();await page.locator('#campaign-title').filter({hasText:'A fresh start'}).waitFor();await page.getByRole('button',{name:'Suit',exact:true}).click();
    assert.equal(await air.isDisabled(),true);assert.match(await page.locator('#field-skills\\.air-value').textContent(),/Saved: 50/);assert.equal(await page.locator('#review').isDisabled(),true);
    await page.getByRole('button',{name:'Campaign',exact:true}).click();await page.locator('#field-credits').fill('43000');await saveChanges();assert.equal(JSON.parse(await fs.readFile(path.join(remote,'save-2.json'),'utf8')).save.skills.air,50);
    await page.getByRole('button',{name:'Suit',exact:true}).click();await page.getByRole('button',{name:'Set to 12',exact:true}).click();assert.equal(await air.isDisabled(),false);assert.equal(await air.inputValue(),'12');await page.locator('#discard').click();assert.equal(await air.isDisabled(),true);assert.match(await page.locator('#field-skills\\.air-value').textContent(),/Saved: 50/);
    await page.locator('.slot').filter({hasText:'The long way home'}).click();await page.locator('#campaign-title').filter({hasText:'The long way home'}).waitFor();
    // Tool ownership/equipping still uses the same review and backup flow.
    await page.getByRole('button',{name:'Equipment',exact:true}).click();
    assert.equal(await page.locator('#field-tool option[value=laser]').isDisabled(),true);
    await page.getByLabel('Sledgehammer',{exact:true}).check();assert.equal(await page.locator('#field-tool option[value=hammer]').isDisabled(),true);await page.getByRole('button',{name:'Reset Owned tools to loaded value',exact:true}).click();
    await page.getByLabel('Drill',{exact:true}).uncheck();assert.equal(await page.locator('#review').isDisabled(),true);await page.getByRole('button',{name:'Reset Owned tools to loaded value',exact:true}).click();assert.equal(await page.locator('#discard').isDisabled(),true);
    await page.getByLabel('Laser',{exact:true}).check();await page.locator('#field-tool').selectOption('laser');await page.locator('#review').click();await page.locator('#closed-confirm').check();await page.locator('#commit').click();await page.locator('#review-dialog').waitFor({state:'hidden'});await page.waitForFunction(()=>!document.querySelector('#reload').disabled);
    disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.tool,'laser');assert.ok(disk.save.tools.includes('laser'));assert.ok(disk.save.toolsHad.includes('laser'));
    // Current-build mappings round trip through the real HTTP write path.
    await page.getByRole('button',{name:'Equipment',exact:true}).click();
    const refill=page.getByRole('combobox',{name:'Auto-refill',exact:true});assert.equal(await refill.inputValue(),'2');await refill.selectOption('1');await saveChanges();
    disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.chargeUps.auto,1);await refill.selectOption('2');
    const overcharge=page.getByRole('slider',{name:'Mining charges / Overcharge',exact:true});assert.equal(await overcharge.getAttribute('max'),'3');await overcharge.press('End');await saveChanges();
    disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.chargeUps.auto,2);assert.equal(disk.save.chargeUps.boost.charge,3);assert.equal(disk.save.chargeUps.boost.future_charge,9);
    assert.equal(await page.getByRole('slider',{name:/Overcharge/}).count(),5);
    await page.getByRole('button',{name:'Resources',exact:true}).click();
    for(const name of ['Stored rock','Bismuth','Uranium','Diamond'])await page.getByRole('spinbutton',{name,exact:true}).fill('1.125');await saveChanges();
    disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.deepEqual(disk.save.bank.slice(20,23),[1.125,1.125,1.125]);assert.equal(disk.save.rock,1.125);
    await page.getByRole('button',{name:'Ship',exact:true}).click();
    const panels=page.getByRole('slider',{name:'Solar panels',exact:true});await panels.press('End');assert.equal(await panels.inputValue(),'5');
    const firing=page.getByRole('combobox',{name:'Mount 1 / Turret firing mode',exact:true});assert.equal(await firing.inputValue(),'auto');await firing.selectOption('follow');
    await page.getByRole('switch',{name:'Mount 1 / Turret enabled',exact:true}).uncheck();await page.getByRole('switch',{name:'Fire guns one by one',exact:true}).check();await saveChanges();
    disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.panels,5);assert.deepEqual(disk.save.gunAuto,[99]);assert.deepEqual(disk.save.gunFollow,[0]);assert.deepEqual(disk.save.gunOff,[0]);assert.equal(disk.save.gunChain,true);assert.equal(disk.save.guns,undefined);
    // Locked mounts and the legacy tractor module cannot be newly equipped.
    assert.equal(await page.getByRole('combobox',{name:'Mount 4',exact:true}).isDisabled(),true);
    assert.equal(await page.getByRole('combobox',{name:'Mount 3',exact:true}).inputValue(),'');
    assert.equal(await page.getByRole('combobox',{name:'Mount 3',exact:true}).locator('option[value="tractor"]').count(),0);
    await firing.selectOption('secondary');await page.getByRole('combobox',{name:'Mount 1',exact:true}).selectOption('railgun');assert.equal(await firing.isDisabled(),true);assert.equal(await page.locator('#review').isDisabled(),true);
    await page.getByRole('button',{name:'Reset Mount 1 / Turret firing mode to loaded value',exact:true}).click();await page.locator('#review').click();assert.match(await page.locator('#review-list').textContent(),/firing controls reset/);await page.locator('#cancel-review').click();await saveChanges();
    disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.deepEqual(disk.save.gunFollow,[]);assert.deepEqual(disk.save.gunOff,[]);assert.deepEqual(disk.save.gunAuto,[99]);
    await page.getByRole('combobox',{name:'Mount 3',exact:true}).selectOption('strike');await saveChanges();await page.getByRole('combobox',{name:'Mount 3',exact:true}).selectOption('');await saveChanges();disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.slots[2],null);
    const shipAxe=await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21aa']).analyze();assert.deepEqual(shipAxe.violations.map(v=>v.id),[]);
    await page.locator('#reload').click();await page.waitForFunction(()=>!document.querySelector('#reload').disabled);
    if(process.env.SCREENSHOT_DIR){await page.setViewportSize({width:1440,height:1500});await page.locator('#search').fill('Mount');await page.evaluate(()=>window.scrollTo(0,0));await page.screenshot({path:path.join(process.env.SCREENSHOT_DIR,'mounts.png'),fullPage:true});await page.setViewportSize({width:1440,height:1200});await page.locator('#search').fill('Overcharge');await page.evaluate(()=>window.scrollTo(0,0));await page.screenshot({path:path.join(process.env.SCREENSHOT_DIR,'overcharge.png'),fullPage:true});await page.locator('#search').fill('');await page.setViewportSize({width:1440,height:1000});}
    await page.locator('.slot').filter({hasText:'A fresh start'}).click();await page.locator('#campaign-title').filter({hasText:'A fresh start'}).waitFor();await page.getByRole('button',{name:'Equipment',exact:true}).click();
    assert.equal(await page.getByRole('slider',{name:'Mining charges',exact:true}).getAttribute('max'),'30');assert.equal(await page.getByRole('slider',{name:'Singularities',exact:true}).getAttribute('max'),'8');
    await page.getByRole('slider',{name:'Charge stock',exact:true}).press('End');assert.equal(await page.getByRole('slider',{name:'Mining charges',exact:true}).getAttribute('max'),'54');await page.getByRole('slider',{name:'Mining charges',exact:true}).press('End');await saveChanges();assert.equal(JSON.parse(await fs.readFile(path.join(remote,'save-2.json'),'utf8')).save.charges,54);
    const separate=JSON.parse(await fs.readFile(path.join(remote,'save-2.json'),'utf8'));separate.save.ownBuilds=true;await fs.writeFile(path.join(remote,'save-2.json'),JSON.stringify(separate));await page.locator('#reload').click();await page.waitForFunction(()=>!document.querySelector('#reload').disabled);assert.equal(await page.getByRole('slider',{name:'Mining charges',exact:true}).getAttribute('max'),'36');assert.match(await page.locator('#section-description').textContent(),/host’s build/);
    await page.locator('.slot').filter({hasText:'The long way home'}).click();await page.locator('#campaign-title').filter({hasText:'The long way home'}).waitFor();
    // A concurrent file write must surface an error without overwriting it.
    await page.getByRole('button',{name:'Campaign',exact:true}).click();await page.locator('#field-credits').fill('999');disk.save.credits=777;await fs.writeFile(saveFile,JSON.stringify(disk));await page.locator('#review').click();await page.locator('#closed-confirm').check();await page.locator('#commit').click();await page.locator('#dialog-error').filter({hasText:'changed on disk'}).waitFor();assert.equal(JSON.parse(await fs.readFile(saveFile,'utf8')).save.credits,777);await page.locator('#cancel-review').click();await page.locator('#discard').click();await page.locator('#reload').click();await page.waitForFunction(()=>document.querySelector('#field-credits')?.value==='777');
    // Completion markers are independent of active contracts, rewards, and year history.
    await page.getByRole('button',{name:'Asteroids',exact:true}).click();
    const choices=page.getByRole('group',{name:'Completed asteroid types',exact:true});
    assert.equal(await choices.getByRole('checkbox').count(),18);
    assert.match(await page.locator('.asteroid-toolbar').textContent(),/1 of 18 marked complete/);
    assert.match(await page.locator('.asteroid-unknown').textContent(),/future_shape/);
    await choices.getByRole('checkbox',{name:'Rubber Duck',exact:true}).uncheck();await choices.getByRole('checkbox',{name:'Rubber Duck',exact:true}).check();assert.equal(await page.locator('#review').isDisabled(),true);
    if(process.env.SCREENSHOT_DIR){
      // A tall desktop viewport keeps all 18 options above the sticky save bar.
      await page.setViewportSize({width:1440,height:1540});
      await page.screenshot({path:path.join(process.env.SCREENSHOT_DIR,'asteroids.png'),fullPage:true});
      await page.setViewportSize({width:1440,height:1000});
    }
    await choices.getByRole('checkbox',{name:'Rubber Duck',exact:true}).uncheck();await choices.getByRole('checkbox',{name:'Toadstool',exact:true}).check();
    await page.locator('#review').click();assert.match(await page.locator('#review-list').textContent(),/After: future_shape, Toadstool/);await page.locator('#cancel-review').click();await saveChanges();
    disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.deepEqual(disk.save.post.cleared,['future_shape','mushroom']);assert.deepEqual(disk.save.clearedPast,['smiley']);
    for(const [key,v]of Object.entries(save.save.post))if(key!=='cleared')assert.deepEqual(disk.save.post[key],v);
    assert.equal(await fs.readFile(path.join(remote,'world.b64'),'utf8'),world);
    const asteroidAxe=await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21aa']).analyze();assert.deepEqual(asteroidAxe.violations.map(v=>({id:v.id,nodes:v.nodes.map(n=>n.target)})),[]);
    await page.getByRole('button',{name:'Mark all complete',exact:true}).click();assert.match(await page.locator('.asteroid-toolbar').textContent(),/18 of 18/);await saveChanges();
    disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.post.cleared.length,19);assert.ok(disk.save.post.cleared.includes('verybigguy'));assert.ok(disk.save.post.cleared.includes('dice'));
    await page.getByRole('button',{name:'Clear known completions',exact:true}).click();await saveChanges();disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.deepEqual(disk.save.post.cleared,['future_shape']);
    await page.getByRole('button',{name:'Backups',exact:true}).click();await page.locator('.backup-row').first().getByRole('button',{name:'Restore',exact:true}).click();await page.locator('#closed-confirm').check();await page.locator('#commit').click();await page.locator('#review-dialog').waitFor({state:'hidden'});await page.waitForFunction(()=>!document.querySelector('#reload').disabled);
    disk=JSON.parse(await fs.readFile(saveFile,'utf8'));assert.equal(disk.save.post.cleared.length,19);
    await page.getByRole('button',{name:'Asteroids',exact:true}).click();await page.locator('.slot').filter({hasText:'A fresh start'}).click();await page.locator('#campaign-title').filter({hasText:'A fresh start'}).waitFor();assert.match(await page.locator('#fields').textContent(),/no editable postgame completion list/);assert.equal(await page.locator('#fields input').count(),0);
    await page.locator('.slot').filter({hasText:'The long way home'}).click();await page.locator('#campaign-title').filter({hasText:'The long way home'}).waitFor();
    await page.locator('#search').fill('mushroom');assert.equal(await choices.count(),1);await page.locator('#search').fill('Toadstool');assert.equal(await choices.count(),1);await page.locator('#search').fill('');
    // Responsive layout and accessibility retain the full completion control.
    await page.setViewportSize({width:390,height:844});assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth),true);
    const mobileAxe=await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21aa']).analyze();assert.deepEqual(mobileAxe.violations.map(v=>v.id),[]);
    if(process.env.SCREENSHOT_DIR){await page.locator('.asteroid-toolbar').scrollIntoViewIfNeeded();await page.screenshot({path:path.join(process.env.SCREENSHOT_DIR,'mobile.png')});}
    await page.getByRole('button',{name:'Suit',exact:true}).click();assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth),true);await air.press('End');assert.equal(await air.inputValue(),'12');await page.locator('#discard').click();
    const mobileSliderAxe=await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21aa']).analyze();assert.deepEqual(mobileSliderAxe.violations.map(v=>v.id),[]);
    if(process.env.SCREENSHOT_DIR){await air.scrollIntoViewIfNeeded();await page.screenshot({path:path.join(process.env.SCREENSHOT_DIR,'sliders-mobile.png')});}
    await page.getByRole('button',{name:'Ship',exact:true}).click();assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth),true);const mobileShipAxe=await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21aa']).analyze();assert.deepEqual(mobileShipAxe.violations.map(v=>v.id),[]);
    assert.deepEqual(errors,[]);assert.deepEqual(external,[]);
    await page.locator('#quit').click();await page.locator('#message').filter({hasText:'Editor stopped'}).waitFor();
    console.log('PASS: launch, newest-first discovery, resets, changed-only view, section badges, technical details, prerequisites, positive switches, drones, current-build minerals/rock/panels/Overcharge, auto-refill states, mount modes/resets/locks, co-op rounding, backup previews, desktop/mobile accessibility, bounded sliders, dynamic charge limits, out-of-range preservation, paired save/restore, completion markers, conflicts, shutdown.');
  }finally{if(browser)await browser.close();child.kill();await fs.rm(root,{recursive:true,force:true});}
})().catch(e=>{console.error(e);process.exitCode=1;});
