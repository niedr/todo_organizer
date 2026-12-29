// Isolated local development test. Requires Playwright and a freshly built APP_SERVER_BIN.
const { chromium } = require('playwright');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const net = require('node:net');
const { randomBytes } = require('node:crypto');
const { spawn } = require('node:child_process');
const { once } = require('node:events');
const { installCompletionBuffer } = require('./completion-buffer.cjs');

let base, port, server, browser;
const token = randomBytes(32).toString('hex');
const password = 'correct horse battery';
if (!process.env.APP_SERVER_BIN || !process.env.TMPDIR) {
  throw new Error('Set APP_SERVER_BIN and TMPDIR');
}
const dir = fs.mkdtempSync(path.join(process.env.TMPDIR, 'workspace-browser-'));
fs.chmodSync(dir, 0o700);

async function within(pending, label) {
  let timer;
  try {
    return await Promise.race([pending, new Promise((_, reject) => {
      timer = setTimeout(() => reject(new Error('Timed out: ' + label)), 30000);
    })]);
  } finally { clearTimeout(timer); }
}

async function start() {
  server = spawn(process.env.APP_SERVER_BIN, [], {
    env: {
      ...process.env,
      APP_DB_PATH: path.join(dir, 'test.sqlite'),
      APP_ADDR: '127.0.0.1:' + port,
      APP_SETUP_TOKEN: token,
    },
    stdio: ['ignore', 'ignore', 'pipe'],
  });
  let startupDiagnostics = '';
  server.stderr.on('data', bytes => { startupDiagnostics = (startupDiagnostics + bytes.toString()).slice(-2000); });
  for (let i = 0; i < 100; i++) {
    try {
      const r = await fetch(base);
      if (r.ok) return;
    } catch {}
    if (server.exitCode !== null) throw new Error('server exited: ' + startupDiagnostics);
    await new Promise(resolve => setTimeout(resolve, 100));
  }
  throw new Error('server did not start');
}

async function stop() {
  if (server && server.exitCode === null) {
    server.kill('SIGTERM');
    await once(server, 'exit');
  }
  server = null;
}

async function openListForms(page) {
  await page.locator('#view-list').click();
  for (const kind of ['project','section','label']) {
    await page.locator('#sidebar [data-create="'+kind+'"]').click();
  }
}

async function openTaskForm(page) {
  await page.locator('#sidebar [data-create=task]').click();
  await page.locator('#create-task:modal').waitFor();
  if (!await page.locator('.advanced[open]').count()) await page.locator('.advanced > summary').click();
}

async function login(page, email, list=true, secret=password) {
  await page.locator('#login [name=email]').fill(email);
  await page.locator('#login [name=password]').fill(secret);
  await page.locator('#login button[type=submit]').click();
  await page.locator('#workspace').waitFor({ state: 'visible' });
  if(list) await openListForms(page);
}

async function workspaceTasks(page) {
  return page.evaluate(async () => {
    const identity = await (await fetch('/api/v1/me')).json();
    const response = await fetch('/api/v1/workspace/tasks', { headers: { 'X-Workspace-Account': identity.id } });
    if (!response.ok) throw new Error('workspace tasks: ' + response.status);
    return response.json();
  });
}

async function testRegistration(browser) {
  const context=await browser.newContext();
  const page=await context.newPage();
  page.setDefaultTimeout(6000);
  const email='new-member@example.test', secret='äÖü#1*';
  try {
    await page.goto(base);
    await page.setViewportSize({width:320,height:640});
    await page.locator('#open-registration').click();
    const dialog=page.locator('#registration:modal');
    assert.equal(await dialog.evaluate(el=>el.scrollWidth<=el.clientWidth),true);
    await dialog.locator('[name=email]').fill(email);
    assert.equal(await dialog.locator('#password-rule').innerText(),'Mindestens 6 Zeichen.');
    for(const [value,hint] of [['界界界界界','6 Zeichen'],['ab😀cdef','Emojis']]) {
      await dialog.locator('[name=password]').fill(value);
      await dialog.locator('[name=repeat]').fill(value);
      await dialog.locator('[type=submit]').click();
      await dialog.locator('[role=status]').filter({hasText:hint}).waitFor();
    }
    await dialog.locator('[name=password]').fill(secret);
    await dialog.locator('[name=repeat]').fill('different');
    await dialog.locator('[type=submit]').click();
    await dialog.locator('[role=status]').filter({hasText:'stimmen nicht'}).waitFor();
    await dialog.locator('[name=repeat]').fill(secret);
    await dialog.locator('[type=submit]').click();
    await page.locator('#registration-success').filter({hasText:'Konto erstellt'}).waitFor();
    assert.equal(await page.locator('#login [name=email]').inputValue(),email);
    assert.equal(await page.locator('#login [name=password]').inputValue(),'');
    await page.locator('#open-registration').click();
    assert.equal(await dialog.locator('[name=password]').inputValue(),'');
    await dialog.locator('[name=password]').fill(secret);
    await dialog.locator('[name=repeat]').fill(secret);
    await dialog.locator('[type=submit]').click();
    await dialog.locator('[role=status]').filter({hasText:'bereits vergeben'}).waitFor();
    await page.keyboard.press('Escape');
    await page.setViewportSize({width:1250,height:840});
    await login(page,email,false,secret);
    assert.deepEqual(await workspaceTasks(page),[]);
    await page.locator('#sidebar [data-create=task]').click();
    await page.locator('#task [name=title]').fill('Privat im neuen Konto');
    await page.locator('#task button').click();
    await page.locator('#create-task').waitFor({state:'hidden'});
    await page.locator('#logout').click();
    await login(page,email,false,secret);
    assert.deepEqual((await workspaceTasks(page)).map(t=>t.title),['Privat im neuen Konto']);
    assert.equal((await accountTasks('first@example.test')).some(t=>t.title==='Privat im neuen Konto'),false);
    console.log('PASS: direct registration at 320px, sign-in and task isolation');
  } finally {await context.close();}
}

async function bufferOldRefresh(page, failOld) {
  await page.evaluate(fail => {
    const original = window.fetch.bind(window);
    let armed = true;
    const gate = new Promise(resolve => { window.__releaseSameAccountRefresh = resolve; });
    window.__sameAccountBuffered = false;
    window.__sameAccountDone = false;
    window.__sameAccountError = '';
    window.fetch = async (...args) => {
      if (armed && String(args[0]) === '/api/v1/workspace/tasks' && args[1]?.method === 'GET') {
        armed = false;
        const response = await original(...args), bytes = await response.arrayBuffer();
        window.__sameAccountBuffered = true;
        await gate;
        if (fail) throw new Error('delayed old refresh failure');
        return new Response(bytes, { status: response.status, headers: response.headers });
      }
      return original(...args);
    };
    window.refresh().then(
      result => { window.__sameAccountResult = result; window.__sameAccountDone = true; },
      error => { window.__sameAccountError = String(error); window.__sameAccountDone = true; },
    );
  }, failOld);
  await page.waitForFunction(() => window.__sameAccountBuffered === true);
}

async function accountTasks(email) {
  const response = await fetch(base + '/session', {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ email, password }),
  });
  assert.equal(response.status, 200);
  const identity = await response.json(), cookie = response.headers.get('set-cookie').split(';')[0];
  const tasks = await fetch(base + '/api/v1/workspace/tasks', { headers: { Cookie: cookie, 'X-Workspace-Account': identity.id } });
  assert.equal(tasks.status, 200);
  return (await tasks.json()).map(task => ({ id: task.id, title: task.title, completed: task.completed, project_id: task.project_id, section_id: task.section_id }));
}

async function testTaskEditor(browser) {
  const context=await browser.newContext({timezoneId:'Europe/Berlin'});
  try {
    const page=await context.newPage();
    page.setDefaultTimeout(5000);
    page.on('pageerror',err=>console.error(err.message));
    await page.goto(base);
    await login(page,'first@example.test',false);
    const id=await page.evaluate(async()=>{
      const create=(kind,values)=>api('/api/v1/workspace/'+kind,'POST',values);
      const project=await create('projects',{name:'Dialogtest'});
      await create('sections',{project_id:project.id,name:'Modul'});
      await create('labels',{name:'Seminarprobe'});
      const task=await create('tasks',{title:'Originaltitel',project_id:project.id});
      await refresh();
      return task.id;
    });
    await page.locator('#projects button').filter({hasText:'Dialogtest'}).click();
    const card=page.locator('#board .board-card[data-task-id="'+id+'"]');
    const dialog=page.locator('#task-dialog');
    const field=name=>dialog.locator('[name='+name+']');
    const save=async()=>{
      await dialog.locator('[type=submit]').click();
      await dialog.waitFor({state:'hidden'});
    };
    await card.locator(':scope > .card-title').click();
    await field('title').fill('Neuer Titel');
    await field('note').fill('Notiz zum Termin');
    await field('link').fill('https://example.test/plan');
    await field('section_id').selectOption({label:'Modul'});
    await field('priority').selectOption('2');
    await dialog.locator('#choose-labels summary').click();
    await dialog.getByLabel('Seminarprobe').check();
    await field('estimate_minutes').fill('150');
    await field('remaining_minutes').fill('90');
    await field('wished_day').fill('2031-02-13');
    await field('deadline_day').fill('2031-02-14');
    await field('deadline_time').fill('18:00');
    await page.locator('#child-title').fill('Teilaufgabe');
    await page.locator('#add-child').click();
    await page.locator('#editor-children input').click();
    await page.getByText('1 / 1',{exact:true}).waitFor();
    await page.locator('#plan-new').click();
    await field('start').fill('2031-02-13T10:00');
    await page.locator('#reserve-save').click();
    await page.locator('#editor-blocks li').waitFor();
    assert.match(await page.locator('#editor-gap').innerText(),/30 min/);
    await save();
    const tasks=await workspaceTasks(page), saved=tasks.find(t=>t.id===id);
    assert.equal(saved.title,'Neuer Titel');
    assert.equal(saved.priority,2);
    assert.equal(saved.label_ids.length,1);
    assert.equal(saved.deadline.value,'2031-02-14T18:00:00+01:00');
    assert.ok(tasks.some(t=>t.parent_id===id && t.completed && t.section_id===saved.section_id && t.section_id));
    await card.locator(':scope > .card-title').click();
    await page.locator('#editor-delete').click();
    assert.match(await dialog.locator('.form-status').innerText(),/geschützt/);
    for(const width of [820,390,320]) {
      await page.setViewportSize({width,height:760});
      assert.ok(await page.locator('.editor-body').evaluate(n=>n.scrollWidth<=n.clientWidth),'overflow '+width);
    }
    await field('note').fill('Nicht speichern');
    await page.evaluate(id=>api('/api/v1/workspace/tasks/'+id,'PATCH',{title:'Zwischenzeitlich geändert'}),id);
    await dialog.locator('[type=submit]').click();
    await dialog.getByText(/Daten geändert/).waitFor();
    assert.equal(await field('note').inputValue(),'Nicht speichern');
    await page.keyboard.press('Escape');
    await page.locator('#proceed').click();
    await page.locator('#reload-list').click();
    await card.locator(':scope > .card-title').filter({hasText:'Zwischenzeitlich geändert'}).waitFor();
    await card.locator('ul .card-title').click();
    await page.locator('#editor-delete').click();
    await page.locator('#proceed').click();
    await dialog.waitFor({state:'hidden'});
    await card.locator(':scope > .card-title').click();
    assert.equal(await field('note').inputValue(),'Notiz zum Termin');
    await page.locator('#editor-delete').click();
    await page.locator('#proceed').click();
    await card.waitFor({state:'detached'});
    assert.ok(!(await workspaceTasks(page)).some(t=>t.id===id || t.parent_id===id));
    console.log('PASS: task dialog, details, group move, child, block, deadline, discard and protected delete');
  } finally { await context.close(); }
}

async function testBoardNavigation(browser) {
  const context = await browser.newContext({ viewport:{width:1440,height:940},timezoneId:'Europe/Berlin' });
  try {
    const page = await context.newPage();
    page.setDefaultTimeout(6000);
    const external = [];
    page.on('request',req=>{ if (!req.url().startsWith(base+'/')) external.push(req.url()); });
    await page.goto(base);
    await login(page,'first@example.test',false);
    await page.evaluate(async () => {
      const create=(type,body)=>api('/api/v1/workspace/'+type,'POST',body);
      const project=await create('projects',{name:'Boardprobe'});
      for(const name of ['GNSS','DeepLearning','RoboticsFrameworks','FOSS','IntroML','PSWT','AdvPT']) {
        const section=await create('sections',{project_id:project.id,name});
        const t=await create('tasks',{title:name+' Test',project_id:project.id,section_id:section.id,
          deadline:name==='GNSS'?{value:'2001-01-01'}:null});
        if(name==='DeepLearning') await create('tasks',{title:'Übungsdaten',parent_id:t.id});
      }
      await refresh();
    });
    const project=page.locator('#projects button').filter({hasText:'Boardprobe'});
    await project.click();
    const columns=page.locator('#board .board-column');
    assert.equal(await columns.count(),8);
    await page.evaluate(()=>document.fonts.ready);
    assert.deepEqual(await page.evaluate(()=>Array.from(document.fonts).map(f=>f.status)),['loaded','loaded','loaded']);
    for(const [width,cols] of [[1440,4],[1210,4],[820,2],[390,1],[320,1]]) {
      await page.setViewportSize({width,height:844});
      await page.waitForFunction(n=>getComputedStyle(document.getElementById('board')).gridTemplateColumns.split(' ').length===n,cols);
      assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true,'overflow '+width);
    }
    await page.locator('#show-sidebar').click();
    await project.click();
    await page.locator('#sidebar').waitFor({state:'hidden'});
    await page.locator('[data-filter=overdue]').click();
    assert.equal(await columns.count(),1);
    assert.match(await columns.innerText(),/GNSS Test/);
    await page.locator('[data-filter=subtasks]').click();
    assert.equal(await columns.count(),1);
    await columns.locator('ul ul .task-complete').click();
    await columns.getByText('1/1',{exact:true}).waitFor();
    await page.locator('[data-filter=all]').click();
    const section=columns.filter({has:page.locator('header h2').filter({hasText:/^IntroML$/})});
    await section.locator('header button').click();
    const dialog=page.locator('#create-task:modal');
    await dialog.waitFor();
    assert.equal(await dialog.locator('[name=title]:focus').count(),1);
    assert.equal(await dialog.locator('details[open]').count(),0);
    assert.match(await page.locator('#create-heading').innerText(),/Boardprobe .*IntroML/);
    await page.locator('#task [name=title]').fill('Karte aus dem Modul');
    await page.keyboard.press('Escape');
    await dialog.waitFor({state:'hidden'});
    await page.locator('#mobile-add').click();
    assert.equal(await dialog.locator('[name=title]').inputValue(),'Karte aus dem Modul');
    assert.match(await dialog.locator('h2').innerText(),/Boardprobe .*IntroML/);
    await dialog.locator('summary').click();
    assert.equal(await dialog.locator('.create-scroll').evaluate(el=>el.scrollWidth<=el.clientWidth),true);
    await dialog.locator('[name=note]').fill('Entwurf im Modul');
    await dialog.locator('#close-create').click();
    await page.locator('#mobile-add').click();
    assert.equal(await dialog.locator('[name=note]').inputValue(),'Entwurf im Modul');
    await dialog.locator('[name=title]').press('Enter');
    await dialog.waitFor({state:'hidden'});
    await section.getByText('Karte aus dem Modul',{exact:true}).waitFor();
    await page.locator('#mobile-add').click();
    assert.equal(await dialog.locator('[name=title]').inputValue(),'');
    assert.equal(await dialog.locator('[name=note]').inputValue(),'');
    assert.equal(await dialog.locator('[name=section_id]').inputValue(),'');
    assert.equal(await dialog.locator('details[open]').count(),0);
    await page.keyboard.press('Escape');
    await page.locator('#show-sidebar').click();
    await page.locator('#find').click();
    await page.locator('#query').fill('karte aus dem modul');
    assert.equal(await page.locator('#list li[data-task-id]').count(),1);
    assert.deepEqual(external,[]);
    console.log('PASS: responsive project board, filters, subtask count, creation, search and local fonts');
  } finally { await context.close(); }
}

async function testReminders(browser) {
  const context=await browser.newContext({timezoneId:'Europe/Berlin'});
  try {
    const page=await context.newPage();
    page.setDefaultTimeout(5000);
    const email='reminders@example.test';
    const response=await context.request.post(base+'/api/v1/register',{data:{email,password}});
    assert.equal(response.status(),201);
    await page.clock.install({time:new Date('2026-11-26T17:58:00+01:00')});
    await page.clock.pauseAt(new Date('2026-11-26T17:59:50+01:00'));
    await page.goto(base);
    await login(page,email,false);
    const id=await page.evaluate(async()=>{
      const t=await api('/api/v1/workspace/tasks','POST',{title:'GNSS Ex2',
        deadline:{value:'2026-11-27T18:00:00+01:00',zone:'Europe/Berlin'}});
      await refresh();
      return t.id;
    });
    const strip=page.locator('#reminder-strip'), dialog=page.locator('#reminders');
    assert.equal(await strip.isVisible(),false);
    assert.equal(await page.evaluate(()=>blocks.length),0);
    await context.setOffline(true);
    await page.clock.runFor(9999);
    assert.equal(await strip.isVisible(),false);
    await page.clock.runFor(1);
    await strip.waitFor();
    assert.match(await strip.innerText(),/GNSS Ex2/);
    assert.match(await strip.innerText(),/27.11.2026 · 18:00 Uhr/);
    await page.locator('#reminder-all').click();
    assert.equal(await dialog.locator('li').count(),1);
    await dialog.locator('summary').click();
    await dialog.locator('#reminder-hours').selectOption('1');
    assert.equal(await strip.isVisible(),false);
    await page.keyboard.press('Escape');
    await context.setOffline(false);
    await page.reload();
    await page.locator('#workspace').waitFor();
    assert.equal(await strip.isVisible(),false);
    await page.locator('#open-reminders').click();
    assert.equal(await dialog.locator('#reminder-hours').inputValue(),'1');
    await page.keyboard.press('Escape');
    await page.clock.setSystemTime(new Date('2026-11-27T17:30:00+01:00'));
    await page.reload();
    await strip.waitFor();
    await page.setViewportSize({width:320,height:640});
    await page.locator('#reminder-all').click();
    assert.equal(await dialog.evaluate(el=>el.scrollWidth<=el.clientWidth),true);
    await dialog.locator('li button').click();
    assert.equal(await page.locator('#plan-editor [name=title]').inputValue(),'GNSS Ex2');
    await page.locator('#cancel-plan').click();
    await page.clock.fastForward(30*60000);
    assert.match(await strip.innerText(),/Überfällig/);
    await page.evaluate(id=>setCompleted(id,true),id);
    assert.equal(await strip.isVisible(),false);
    await page.evaluate(id=>setCompleted(id,false),id);
    await strip.waitFor();
    await page.evaluate(async()=>{
      await api('/api/v1/workspace/tasks','POST',{title:'Nur Datum',deadline:{value:'2026-11-28'}});
      await refresh();
    });
    assert.equal(await page.locator('#reminder-count').innerText(),'2');
    assert.match(await strip.innerText(),/Nur Datum/);
    await page.locator('#reminder-task').click();
    const editor=page.locator('#plan-editor');
    await editor.locator('[name=deadline_day]').fill('2026-12-10');
    await editor.locator('[type=submit]').click();
    await editor.waitFor({state:'hidden'});
    assert.equal(await page.locator('#reminder-count').innerText(),'1');
    assert.match(await strip.innerText(),/GNSS Ex2/);
    assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
    await page.setViewportSize({width:1280,height:840});
    await page.locator('#logout').click();
    await page.locator('#login').waitFor();
    assert.equal(await page.locator('#reminder-list li').count(),0);
    await login(page,'first@example.test',false);
    await page.locator('#open-reminders').click();
    assert.equal(await dialog.locator('#reminder-hours').inputValue(),'24');
    assert.doesNotMatch(await dialog.innerText(),/Nur Datum|GNSS Ex2$/m);
    console.log('PASS: A-20 reminder without a block or Google, offline timing, catch-up, completion and account isolation');
  } finally {await context.close();}
}

async function testPlanningWeek(browser) {
  const context = await browser.newContext({ timezoneId: 'Europe/Berlin' });
  try {
    const page = await context.newPage();
    page.setDefaultTimeout(5000);
    await page.clock.setFixedTime(new Date('2026-11-25T09:00:00+01:00'));
    await page.goto(base);
    await login(page, 'second@example.test',false);
    await page.evaluate(async () => {
      const t = await api('/api/v1/workspace/tasks','POST',{
        title:'K12 GNSS',remaining_minutes:120,wished_day:'2026-11-25',deadline:{value:'2026-11-27'}
      });
      for(const day of [24,24,26]) {
        await api('/api/v1/workspace/blocks','POST',{task_id:t.id,duration_minutes:day===26?60:120,
          start:{value:'2026-11-'+day+'T10:00:00+01:00',zone:'Europe/Berlin'}});
      }
      await refresh();
    });
    assert.match(await page.locator('#list').innerText(),/fehlen 60 min/);
    await page.locator('#view-calendar').click();
    await page.locator('#calendar-date').fill('2026-11-26');
    await page.getByRole('button',{name:'Dauer ändern'}).click();
    await page.locator('#block-editor [name=duration]').fill('120');
    await page.getByRole('button',{name:'Block speichern'}).click();
    await page.locator('#new-block:enabled').waitFor();
    assert.match(await page.locator('#day-blocks summary').innerText(),/10:00.*12:00/);
    await page.locator('#view-today').click();
    assert.doesNotMatch(await page.locator('#list').innerText(),/fehlen/);
    const group=page.locator('#unresolved article');
    assert.equal(await group.count(),1);
    const confirm=group.getByText('Block bestätigen',{exact:true});
    const total=page.locator('#week-total');
    for(let i=0;i<2;i++) {
      await confirm.first().click();
      await page.locator('#new-block:enabled').waitFor();
      assert.equal(await confirm.count(),1);
      await page.locator('#view-week').click();
      assert.match(await total.innerText(),/2 Std. 0 Min./);
      await page.locator('#next-week').click();
      assert.match(await total.innerText(),/0 Std. 0 Min./);
      await page.locator('#prev-week').click();
      if(i===0) {
        await page.locator('#week-list button').click();
        await page.locator('#week-list button').waitFor({state:'detached'});
        assert.match(await total.innerText(),/0 Std. 0 Min./);
        await page.locator('#view-today').click();
      }
    }
    await page.reload();
    await page.locator('#view-today').waitFor();
    assert.equal(await confirm.count(),1);
    assert.match(await page.locator('#list').innerText(),/Noch benötigte Zeit: 120 min/);
    console.log('PASS: K12–K14 gap, unresolved group, confirmation, undo, week switch and reload');
  } finally { await context.close(); }
}

async function testReservations(browser) {
  const context = await browser.newContext({ timezoneId: 'Europe/Berlin' });
  try {
    const page = await context.newPage();
    await page.clock.setFixedTime(new Date('2026-11-25T09:00:00+01:00'));
    await page.goto(base);
    await login(page, 'first@example.test');
    const root = await page.evaluate(async () => {
      const t = await api('/api/v1/workspace/tasks','POST',{title:'K11 GNSS',note:'Übungsblatt öffnen',deadline:{value:'2026-11-27'}});
      await api('/api/v1/workspace/tasks','POST',{title:'K11 Teilaufgabe',parent_id:t.id});
      await refresh();
      return t.id;
    });
    await page.locator('#view-calendar').click();
    await page.locator('#calendar-date').fill('2026-11-26');
    const form = page.locator('#block-editor');
    const entries = page.locator('#day-blocks [data-block-id]');
    const start = form.locator('[name=start]');
    async function save() {
      await Promise.all([
        page.waitForResponse(r => r.url().includes('/workspace/blocks') && ['POST','PATCH'].includes(r.request().method()) && r.ok()),
        form.getByRole('button',{name:'Block speichern'}).click(),
      ]);
      await form.waitFor({state:'hidden'});
      await page.locator('#new-block:enabled').waitFor();
    }
    for (const [time,minutes] of [['16:30','30'],['10:00','120']]) {
      await page.locator('#new-block').click();
      await form.locator('[name=task_id]').selectOption(root);
      await start.fill('2026-03-29T02:30');
      assert.equal(await form.locator('[name=instant]').inputValue(),'');
      await start.fill('2026-10-25T02:30');
      assert.equal(await form.locator('[name=instant] option:not([value=""])').count(),2);
      await start.fill('2026-11-26T'+time);
      await form.locator('[name=duration]').fill(minutes);
      await save();
    }
    await page.clock.setFixedTime(new Date('2026-11-26T09:00:00+01:00'));
    await page.reload();
    await page.locator('#workspace').waitFor();
    await page.locator('#view-today').click();
    assert.equal(await entries.count(),2);
    const firstID = await entries.nth(0).getAttribute('data-block-id');
    const secondID = await entries.nth(1).getAttribute('data-block-id');
    assert.match(await entries.nth(0).locator('summary').innerText(),/10:00.*12:00.*K11 GNSS/);
    await entries.nth(0).locator('summary').click();
    await entries.nth(0).getByText('Übungsblatt öffnen').waitFor();
    await entries.nth(0).getByText('K11 Teilaufgabe').waitFor();
    assert.equal(await form.isVisible(),false);
    await entries.nth(0).getByRole('button',{name:'Verschieben'}).click();
    await start.fill('2026-11-26T14:00');
    await save();
    assert.equal(await entries.nth(0).getAttribute('data-block-id'),firstID);
    assert.match(await entries.nth(0).locator('summary').innerText(),/14:00.*16:00/);
    await entries.nth(0).getByRole('button',{name:'Absagen'}).click();
    await page.locator('#day-blocks [data-block-id="'+firstID+'"]').waitFor({state:'detached'});
    assert.equal(await entries.count(),1);
    assert.equal(await entries.nth(0).getAttribute('data-block-id'),secondID);
    assert.match(await entries.nth(0).locator('summary').innerText(),/16:30.*17:00/);
    const task = (await workspaceTasks(page)).find(t => t.id===root);
    assert.equal(task.completed,false);
    assert.deepEqual(task.deadline,{value:'2026-11-27'});
  } finally {
    await context.close();
  }
}

async function testPlanning(browser) {
  const context = await browser.newContext({ timezoneId: 'Europe/Budapest' });
  try {
    const page = await context.newPage();
    // Midnight in Budapest while UTC is still the preceding day.
    await page.clock.setFixedTime(new Date('2026-11-19T23:30:00Z'));
    await page.goto(base);
    await login(page, 'first@example.test');
    const projectForm = page.locator('#project');
    await projectForm.locator('[name=name]').fill('Planungstest');
    await projectForm.locator('button').click();
    const projectOption = page.locator('#task [name=project_id] option').filter({ hasText: 'Planungstest' });
    await projectOption.waitFor({ state: 'attached' });
    const projectID = await projectOption.getAttribute('value');
    const form = page.locator('#task');
    const row = title => page.locator('#list [data-task-id]').filter({
      has: page.locator('.task-info').filter({ hasText: 'Planungstest: ' + title }),
    });
    async function create(title, fields) {
      await form.locator('[name=title]').fill(title);
      for (const [name, value] of Object.entries(fields)) await form.locator('[name=' + name + ']').fill(value);
      await form.locator('button').click();
      await row(title).waitFor();
    }
    await openTaskForm(page);
    await form.locator('[name=project_id]').selectOption(projectID);
    await create('Plan-Eltern', { wished_day: '2026-11-20', deadline_day: '2026-11-22' });
    const root = (await workspaceTasks(page)).find(t => t.title === 'Plan-Eltern');
    await openTaskForm(page);
    await form.locator('[name=parent_id]').selectOption(root.id);
    await create('Plan-Kind 1', { estimate_minutes: '35', wished_day: '2026-11-21' });
    await openTaskForm(page);
    await form.locator('[name=parent_id]').selectOption(root.id);
    await create('Plan-Kind 2', {});
    const summary = row('Plan-Eltern').locator('.task-plan');
    await summary.filter({ hasText: 'mindestens 35 min (unvollständig)' }).waitFor();
    const editor = page.locator('#plan-editor');
    async function edit(title, fields) {
      await row(title).locator('.task-edit-plan').click();
      for (const [name, value] of Object.entries(fields)) await editor.locator('[name=' + name + ']').fill(value);
      await editor.locator('button[type=submit]').click();
      await editor.waitFor({ state: 'hidden' });
    }
    await edit('Plan-Kind 2', { remaining_minutes: '25' });
    await summary.filter({ hasText: 'Noch benötigte Zeit: 60 min' }).waitFor();
    await edit('Plan-Eltern', { remaining_minutes: '0' });
    await summary.filter({ hasText: 'Noch benötigte Zeit: 0 min' }).waitFor();
    await edit('Plan-Eltern', {
      remaining_minutes: '', deadline_time: '18:00',
    });
    await summary.filter({ hasText: 'Noch benötigte Zeit: 60 min' }).waitFor();
    await page.reload();
    await page.locator('#workspace').waitFor();
    await page.locator('#view-today').click();
    await row('Plan-Eltern').waitFor();
    assert.equal(await row('Plan-Kind 1').count(), 0);
    await page.locator('#view-upcoming').click();
    await row('Plan-Kind 1').waitFor();
    await summary.filter({ hasText: 'Frist: 2026-11-22 18:00:00+01:00 (Europe/Budapest)' }).waitFor();
    assert.equal(await row('Plan-Kind 2').count(), 0);
    await page.locator('#workspace-project').selectOption(projectID);
    await row('Plan-Kind 2').waitFor();
    const plans = await workspaceTasks(page);
    const savedRoot = plans.find(t => t.id === root.id);
    assert.equal(savedRoot.wished_day, '2026-11-20');
    assert.equal(savedRoot.remaining_minutes, null);
    assert.deepEqual(savedRoot.deadline, { value: '2026-11-22T18:00:00+01:00', zone: 'Europe/Budapest' });
    const child = plans.find(t => t.title === 'Plan-Kind 1');
    assert.equal(child.estimate_minutes, 35);
    assert.equal(child.remaining_minutes, null);
    assert.equal(child.deadline, null);
  } finally {
    await context.close();
  }
}

async function testSubtasks(browser) {
  const context = await browser.newContext(), page = await context.newPage();
  try {
    await page.goto(base);
    await login(page, 'first@example.test');
    const form = page.locator('#task');
    const save = async title => {
      await form.locator('[name=title]').fill(title);
      await form.locator('button').click();
      await page.waitForFunction(() => !document.querySelector('#task button').disabled);
      const found = (await workspaceTasks(page)).find(t => t.title === title);
      assert.ok(found, title + ' saved');
      await page.locator('#list li[data-task-id="' + found.id + '"]').waitFor();
      return found;
    };
    const row = id => page.locator('#list li[data-task-id="' + id + '"]');
    const state = async (id, completed) => {
      await row(id).locator('.task-state').filter({ hasText: completed ? /^Erledigt$/ : /^Offen$/ }).waitFor();
      await row(id).locator('.task-complete:enabled').waitFor();
    };
    await openTaskForm(page);
    await form.locator('[name=project_id]').selectOption({ label: 'Studium' });
    await form.locator('[name=section_id]').selectOption({ label: 'GNSS' });
    const parent = await save('GNSS Ex2 K08');
    const children = [];
    for (let i = 1; i <= 3; i++) {
      await openTaskForm(page);
      await form.locator('[name=parent_id]').selectOption(parent.id);
      assert.equal(await form.locator('[name=project_id]').isDisabled(), true);
      assert.equal(await form.locator('[name=section_id]').isDisabled(), true);
      const child = await save('K08 Aufgabe ' + i);
      assert.equal(child.parent_id, parent.id);
      assert.equal(child.project_id, parent.project_id);
      assert.equal(child.section_id, parent.section_id);
      assert.equal(await row(child.id).getAttribute('data-depth'), '1');
      children.push(child);
    }
    for (const child of children) {
      await row(child.id).getByRole('button', { name: 'Erledigen', exact: true }).click();
      await state(child.id, true);
      await state(parent.id, false);
    }
    await row(parent.id).getByRole('button', { name: 'Erledigen', exact: true }).click();
    await state(parent.id, true);
    await row(children[0].id).getByRole('button', { name: 'Wieder öffnen', exact: true }).click();
    await state(children[0].id, false);
    await state(parent.id, true);
    await stop(); await start(); await page.reload();
    await openListForms(page);
    await state(parent.id, true); await state(children[0].id, false); await state(children[1].id, true);

    // Explicitly leaving the parent selection creates a root, not another child.
    await openTaskForm(page);
    await form.locator('[name=parent_id]').selectOption(children[0].id);
    await form.locator('[name=parent_id]').selectOption('');
    assert.equal(await form.locator('[name=project_id]').isDisabled(), false);
    assert.equal(await form.locator('[name=section_id]').isDisabled(), false);
    await form.locator('[name=project_id]').selectOption('');
    const root = await save('K08 neue Hauptaufgabe');
    assert.equal(root.parent_id, ''); assert.equal(root.project_id, '');

    // Read a pre-PATCH snapshot, then delay its delivery. A confirmed PATCH
    // followed by a failed refresh must still retain the known target state.
    await page.evaluate(() => {
      const original = window.fetch.bind(window);
      const gate = new Promise(resolve => { window.__releaseTaskSnapshot = resolve; });
      let old = true, failRefresh = false;
      window.__completionPosts = 0;
      window.__restoreTaskFetch = () => { window.fetch = original; };
      window.fetch = async (...args) => {
        if (String(args[0]) === '/api/v1/workspace/tasks' && args[1]?.method === 'GET') {
          if (old) {
            old = false;
            const response = await original(...args), bytes = await response.arrayBuffer();
            window.__taskSnapshotBuffered = true; await gate;
            return new Response(bytes, { status: response.status, headers: response.headers });
          }
          if (failRefresh) { failRefresh = false; throw new Error('isolated failed list refresh'); }
        }
        if (args[1]?.method === 'PATCH') {
          window.__completionPosts++;
          const response = await original(...args);
          failRefresh = response.ok;
          return response;
        }
        return original(...args);
      };
      window.__oldTaskRefresh = window.refresh();
    });
    await page.waitForFunction(() => window.__taskSnapshotBuffered === true);
    await row(root.id).getByRole('button', { name: 'Erledigen', exact: true }).click();
    await row(root.id).locator('.task-status').filter({ hasText: 'Gespeichert; Liste konnte nicht aktualisiert werden.' }).waitFor();
    await state(root.id, true);
    await page.evaluate(async () => { window.__releaseTaskSnapshot(); await window.__oldTaskRefresh; });
    await state(root.id, true);
    await page.evaluate(() => window.__restoreTaskFetch());

    // Lost PATCH response is not a confirmed local update. No automatic retry
    // or opposite toggle; a manual refresh reveals the committed target state.
    await page.evaluate(() => {
      const original = window.fetch.bind(window);
      const gate = new Promise(resolve => { window.__releaseTaskPatch = resolve; });
      let armed = true;
      window.__completionPosts = 0;
      window.fetch = async (...args) => {
        if (args[1]?.method === 'PATCH') window.__completionPosts++;
        if (armed && args[1]?.method === 'PATCH') {
          armed = false;
          const response = await original(...args); await response.arrayBuffer();
          window.__taskPatchBuffered = true; await gate;
          throw new Error('isolated lost PATCH response');
        }
        return original(...args);
      };
    });
    await row(root.id).getByRole('button', { name: 'Wieder öffnen', exact: true }).click();
    await page.waitForFunction(() => window.__taskPatchBuffered === true);
    assert.equal(await row(root.id).locator('.task-complete').isDisabled(), true);
    await page.evaluate(id => window.setCompleted(id, false), root.id);
    assert.equal(await page.evaluate(() => window.__completionPosts), 1);
    await page.evaluate(() => window.__releaseTaskPatch());
    await row(root.id).locator('.task-status').filter({ hasText: 'Speicherstatus unklar.' }).waitFor();
    await state(root.id, true);
    assert.equal(await page.evaluate(() => window.__completionPosts), 1);
    await page.locator('#reload-list').click(); await state(root.id, false);
    assert.equal(await page.evaluate(() => window.__completionPosts), 1);
  } finally { await context.close(); }
}

async function testBoardAndGroupMoves(browser) {
  const context = await browser.newContext(), page = await context.newPage();
  let failure;
  try {
    await page.goto(base); await login(page, 'first@example.test');
    const form = page.locator('#task');
    const save = async title => {
      await form.locator('[name=title]').fill(title); await form.locator('button').click();
      await page.waitForFunction(() => !document.querySelector('#task button').disabled);
      const saved = (await workspaceTasks(page)).find(t => t.title === title);
      assert.ok(saved, title); return saved;
    };
    await openTaskForm(page);
    await form.locator('[name=project_id]').selectOption({ label: 'Studium' });
    await form.locator('[name=section_id]').selectOption({ label: 'GNSS' });
    await form.locator('[name=note]').fill('Boardnotiz bleibt erhalten');
    await form.locator('[name=link]').fill('https://example.test/board');
    await form.locator('[name=priority]').selectOption('3');
    await form.locator('[name=label_ids]').selectOption({ label: 'Lernen' });
    const root = await save('GNSS Ex2 K09');
    const children = [];
    for (let i = 1; i <= 3; i++) {
      await openTaskForm(page);
      await form.locator('[name=parent_id]').selectOption(root.id);
      children.push(await save('K09 Kind ' + i));
    }
    const groupIDs = [root.id, ...children.map(t => t.id)];
    const card = () => page.locator('#board .board-card[data-task-id="' + root.id + '"]');
    const row = id => page.locator('#board li[data-task-id="' + id + '"]');
    const state = async (id, completed) => {
      await row(id).locator(':scope > .task-state').filter({ hasText: completed ? /^Erledigt$/ : /^Offen$/ }).waitFor();
      await row(id).locator(':scope > .task-complete:enabled').waitFor();
    };
    await page.locator('#workspace-project').selectOption(root.project_id);
    await page.locator('#view-board').click();
    await card().waitFor({ state: 'visible' });
    const sections = await page.evaluate(async () => {
      const identity = await (await fetch('/api/v1/me')).json();
      return (await fetch('/api/v1/workspace/sections', { headers: { 'X-Workspace-Account': identity.id } })).json();
    });
    // K08 created GNSS; create the second board column through the UI.
    let target = sections.find(s => s.project_id === root.project_id && s.name === 'DeepLearning');
    if (!target) {
      await page.locator('#section [name=project_id]').selectOption(root.project_id);
      await page.locator('#section [name=name]').fill('DeepLearning');
      await page.locator('#section button').click();
      await page.waitForFunction(() => !document.querySelector('#section button').disabled);
      target = await page.evaluate(async projectID => {
        const identity = await (await fetch('/api/v1/me')).json();
        return (await (await fetch('/api/v1/workspace/sections', { headers: { 'X-Workspace-Account': identity.id } })).json()).find(s => s.project_id === projectID && s.name === 'DeepLearning');
      }, root.project_id);
    }
    assert.ok(target);
    await page.locator('#board .board-column[data-section-id="' + target.id + '"]').waitFor({ state: 'visible' });
    assert.equal(await card().locator('.move-form').count(), 1);
    for (const child of children) {
      assert.equal(await row(child.id).locator('.move-form').count(), 0);
      await row(child.id).locator(':scope > .task-complete').click();
      await state(child.id, true); await state(root.id, false);
    }
    await row(root.id).locator(':scope > .task-complete').click(); await state(root.id, true);
    const before = (await workspaceTasks(page)).filter(t => groupIDs.includes(t.id));
    async function inColumn(sectionID) {
      await page.locator('#board .board-column[data-section-id="' + sectionID + '"] .board-card[data-task-id="' + root.id + '"]').waitFor({ state: 'visible' });
    }
    await card().locator(':scope > .quick-move').click();
    async function moveTo(sectionID) {
      await card().locator('.move-form select').selectOption(sectionID);
      await card().locator('.move-form button').click();
      await inColumn(sectionID);
      await card().locator('.move-form select:enabled').waitFor();
    }
    await moveTo(target.id);
    for (const old of before) assert.deepEqual((await workspaceTasks(page)).find(t => t.id === old.id), { ...old, section_id: target.id });
    await page.locator('#view-list').click();
    for (const id of groupIDs) {
      await page.locator('#list li[data-task-id="' + id + '"] .task-state').filter({ hasText: /^Erledigt$/ }).waitFor();
      assert.match(await page.locator('#list li[data-task-id="' + id + '"] .task-info').innerText(), /Studium \/ DeepLearning/);
    }
    await stop(); await start(); await page.reload();
    await page.locator('#workspace-project').selectOption(root.project_id); await page.locator('#view-board').click();
    await inColumn(target.id);
    await card().locator(':scope > .quick-move').click();
    await moveTo(''); await moveTo(root.section_id);

    // Capture exact move promises and observe rejections immediately.
    await page.evaluate(() => {
      const original = window.moveGroup;
      window.__movePromises = []; window.__moveErrors = [];
      window.moveGroup = (...args) => {
        const pending = original(...args); pending.catch(error => { window.__moveErrors.push(String(error)); });
        window.__movePromises.push(pending); return pending;
      };
      const nativeFetch = window.fetch.bind(window);
      window.__restoreBoardFetch = () => { window.fetch = nativeFetch; };
      window.fetch = (...args) => {
        if (window.__failBoardRefresh && String(args[0]) === '/api/v1/workspace/tasks' && args[1]?.method === 'GET') {
          window.__failBoardRefresh = false; return Promise.reject(new Error('isolated move refresh failure'));
        }
        return nativeFetch(...args);
      };
    });
    const movePath = '/api/v1/workspace/tasks/' + root.id + '/move';
    await page.evaluate(installCompletionBuffer, { taskPath: movePath, requestMethod: 'POST' });
    const delayedIndex = await page.evaluate(() => window.__movePromises.length);
    await card().locator('.move-form select').selectOption(target.id); await card().locator('.move-form button').click();
    await page.waitForFunction(() => window.__completionBuffer.ready);
    assert.equal(await page.evaluate(() => window.__completionBuffer.status), 200);
    assert.equal(await page.evaluate(() => window.__completionBuffer.count), 1);
    assert.equal(await page.evaluate(() => window.__movePromises.length), delayedIndex + 1);
    // Another client moves the group again before the old UI answer arrives.
    const identity = await page.evaluate(async () => (await (await fetch('/api/v1/me')).json()).id);
    const external = await context.request.post(base + movePath, {
      headers: { 'X-Workspace-Account': identity },
      data: { project_id: root.project_id, from_section_id: target.id, section_id: '' },
    });
    assert.equal(external.status(), 200);
    await page.locator('#reload-list').click(); await inColumn('');
    await page.evaluate(() => { window.__failBoardRefresh = true; });
    await within(page.evaluate(async index => { window.__completionBuffer.release(); await window.__movePromises[index]; }, delayedIndex), 'delayed move handler ended');
    await inColumn(''); // old acknowledgement must not overwrite the newer snapshot
    await card().locator('.move-status').filter({ hasText: 'Verschieben bestätigt; Zuordnung nicht abgeglichen.' }).waitFor();
    assert.equal(await card().locator('.move-form select').isDisabled(), true);
    await page.evaluate(() => { window.__completionBuffer.restore(); window.__restoreBoardFetch(); });
    await page.locator('#reload-list').click(); await inColumn('');
    await card().locator('.move-form select:enabled').waitFor();

    // A snapshot applied later can also be older data: read before the move,
    // apply while its answer is buffered, then fail the post-ack refresh.
    await page.evaluate(() => {
      const original = window.fetch.bind(window);
      window.__restoreBoardFetch = () => { window.fetch = original; };
      window.fetch = (...args) => {
        if (window.__failBoardRefresh && String(args[0]) === '/api/v1/workspace/tasks' && args[1]?.method === 'GET') {
          window.__failBoardRefresh = false; return Promise.reject(new Error('isolated old-snapshot refresh failure'));
        }
        return original(...args);
      };
    });
    await bufferOldRefresh(page, false);
    await page.evaluate(installCompletionBuffer, { taskPath: movePath, requestMethod: 'POST' });
    const olderIndex = await page.evaluate(() => window.__movePromises.length);
    await card().locator('.move-form select').selectOption(root.section_id); await card().locator('.move-form button').click();
    await page.waitForFunction(() => window.__completionBuffer.ready);
    assert.equal(await page.evaluate(() => window.__completionBuffer.status), 200);
    await page.evaluate(() => window.__releaseSameAccountRefresh());
    await page.waitForFunction(() => window.__sameAccountDone === true);
    assert.equal(await page.evaluate(() => window.__sameAccountResult), true);
    assert.equal(await page.evaluate(() => window.__sameAccountError), '');
    await inColumn('');
    await page.evaluate(() => { window.__failBoardRefresh = true; });
    await within(page.evaluate(async index => { window.__completionBuffer.release(); await window.__movePromises[index]; }, olderIndex), 'move with older applied snapshot ended');
    await inColumn('');
    assert.equal(await card().locator('.move-form select').isDisabled(), true);
    await card().locator('.move-status').filter({ hasText: 'Zuordnung nicht abgeglichen.' }).waitFor();
    await page.evaluate(() => { window.__completionBuffer.restore(); window.__restoreBoardFetch(); });
    await page.locator('#reload-list').click(); await inColumn(root.section_id);
    await card().locator('.move-form select:enabled').waitFor();

    // A source-placement conflict is not an account conflict.
    const movedElsewhere = await context.request.post(base + movePath, {
      headers: { 'X-Workspace-Account': identity },
      data: { project_id: root.project_id, from_section_id: root.section_id, section_id: target.id },
    });
    assert.equal(movedElsewhere.status(), 200);
    await card().locator('.move-form select').selectOption(''); await card().locator('.move-form button').click();
    await card().locator('.move-status').filter({ hasText: 'Nicht verschoben (HTTP 409).' }).waitFor();
    assert.equal(await page.locator('#account-conflict').isVisible(), false);
    assert.equal(await page.locator('#workspace').isVisible(), true);
    await page.locator('#reload-list').click(); await inColumn(target.id);
    await card().locator('.move-form select:enabled').waitFor();

    // Same-account recovery GET starts before the move answer. Deliver it on
    // either side of that answer: it must restore the view but never unlock.
    for (const ackFirst of [false, true]) {
      const destination = ackFirst ? root.section_id : '';
      await page.evaluate(installCompletionBuffer, { taskPath: movePath, requestMethod: 'POST' });
      const recoveryIndex = await page.evaluate(() => window.__movePromises.length);
      await card().locator('.move-form select').selectOption(destination); await card().locator('.move-form button').click();
      await page.waitForFunction(() => window.__completionBuffer.ready);
      assert.equal(await page.evaluate(() => window.__completionBuffer.status), 200);
      await page.evaluate(() => { window.__completionBuffer.failNextList = true; });
      await page.locator('#reload-list').click(); await page.locator('#identity-recovery').waitFor({ state: 'visible' });
      await page.evaluate(() => {
        const fetchMove = window.fetch;
        const gate = new Promise(resolve => { window.__releaseRecoveryGET = resolve; });
        window.__recoveryStatus = null;
        window.fetch = async (...args) => {
          if (String(args[0]) !== '/api/v1/workspace/tasks' || args[1]?.method !== 'GET') return fetchMove(...args);
          window.fetch = fetchMove;
          const response = await fetchMove(...args);
          window.__recoveryStatus = response.status;
          await gate;
          return response;
        };
      });
      await page.locator('#retry-identity').click();
      await page.waitForFunction(() => window.__recoveryStatus !== null);
      assert.equal(await page.evaluate(() => window.__recoveryStatus), 200);
      assert.equal(await page.locator('#workspace').isVisible(), false);
      const releaseMove = () => within(page.evaluate(async index => {
        window.__completionBuffer.release(); await window.__movePromises[index];
      }, recoveryIndex), 'recovered move handler ended');
      if (ackFirst) await releaseMove();
      await page.evaluate(() => window.__releaseRecoveryGET());
      await inColumn(destination); // no second retry needed
      if (!ackFirst) await releaseMove();
      assert.match(await card().locator('.move-status').innerText(), /nach der Antwort Liste neu laden/);
      assert.equal(await card().locator('.move-form select').isDisabled(), true);
      assert.equal(await page.evaluate(() => window.__completionBuffer.count), 1);
      await page.evaluate(() => window.__completionBuffer.restore());
      await page.locator('#reload-list').click(); await inColumn(destination);
      await card().locator('.move-form select:enabled').waitFor();
    }

    // Lost POST answer: keep the move locked until a fresh shared snapshot.
    await page.evaluate(path => {
      const original = window.fetch.bind(window); let armed = true;
      window.__lostMovePosts = 0;
      window.__restoreLostMove = () => { window.fetch = original; };
      window.fetch = async (...args) => {
        if (String(args[0]) === path && args[1]?.method === 'POST') {
          window.__lostMovePosts++;
          if (armed) {
            armed = false; const response = await original(...args);
            if (!response.ok) throw new Error('move not accepted');
            await response.arrayBuffer(); throw new Error('isolated lost move response');
          }
        }
        return original(...args);
      };
    }, movePath);
    await card().locator('.move-form select').selectOption(''); await card().locator('.move-form button').click();
    await card().locator('.move-status').filter({ hasText: 'Verschiebestatus unklar.' }).waitFor();
    assert.equal(await card().locator('.move-form select').isDisabled(), true);
    await page.evaluate(({ id, target }) => window.moveGroup(id, target), { id: root.id, target: '' });
    assert.equal(await page.evaluate(() => window.__lostMovePosts), 1);
    await page.locator('#reload-list').click(); await inColumn('');
    await card().locator('.move-form select:enabled').waitFor();
    assert.equal(await page.evaluate(() => window.__lostMovePosts), 1);
    await page.evaluate(() => window.__restoreLostMove());

    // A confirmed old move may not touch B's list, filters or global message.
    const beforeB = await accountTasks('second@example.test');
    await page.evaluate(installCompletionBuffer, { taskPath: movePath, requestMethod: 'POST' });
    const oldIndex = await page.evaluate(() => window.__movePromises.length);
    await card().locator('.move-form select').selectOption(target.id); await card().locator('.move-form button').click();
    await page.waitForFunction(() => window.__completionBuffer.ready);
    assert.equal(await page.evaluate(() => window.__completionBuffer.status), 200);
    assert.equal(await page.evaluate(() => window.__completionBuffer.count), 1);
    assert.equal(await page.evaluate(() => window.__movePromises.length), oldIndex + 1);
    await page.locator('#logout').click(); await page.locator('#login').waitFor({ state: 'visible' }); await login(page, 'second@example.test');
    const message = await page.locator('#message').innerText();
    await within(page.evaluate(async index => { window.__completionBuffer.release(); await window.__movePromises[index]; }, oldIndex), 'old-account move handler ended');
    assert.equal(await page.locator('#workspace-project').inputValue(), '*');
    assert.equal(await page.locator('#workspace-project option').filter({ hasText: /^Studium$/ }).count(), 0);
    assert.equal(await page.locator('#list li[data-task-id="' + root.id + '"]').count(), 0);
    assert.equal(await page.locator('#message').innerText(), message);
    assert.deepEqual(await accountTasks('second@example.test'), beforeB);
    assert.deepEqual(await page.evaluate(() => window.__moveErrors), []);
  } catch (error) { failure = error; }
  finally {
    try {
      await within(page.evaluate(async () => {
        window.__releaseRecoveryGET?.(); window.__completionBuffer?.release(); window.__completionBuffer?.restore(); window.__restoreBoardFetch?.(); window.__restoreLostMove?.();
        const settled = await Promise.allSettled(window.__movePromises || []);
        const errors = settled.filter(r => r.status === 'rejected').map(r => r.reason);
        if (errors.length) throw new AggregateError(errors, 'Board move handlers failed');
      }), 'board cleanup');
    } catch (error) { if (failure) console.error('Additional board cleanup failure:', error); else failure = error; }
    try { await context.close(); }
    catch (error) { if (failure) console.error('Additional board context failure:', error); else failure = error; }
  }
  if (failure) throw failure;
}

async function testCompletionAccountSwitch(browser) {
  const context = await browser.newContext(), first = await context.newPage();
  let failure;
  try {
    await first.goto(base); await login(first, 'first@example.test');
    const task = (await workspaceTasks(first)).find(t => t.title === 'K08 neue Hauptaufgabe');
    await first.evaluate(() => {
      const original = window.setCompleted;
      window.__pendingCompletions = [];
      window.__completionErrors = [];
      window.setCompleted = (...args) => {
        const pending = original(...args);
        // Observe rejection immediately; retain the original Promise so the
        // exact later await still fails and cleanup cannot mask the cause.
        pending.catch(error => { window.__completionErrors.push(String(error)); });
        window.__pendingCompletions.push(pending); return pending;
      };
    });
    const beforeB = await accountTasks('second@example.test');
    const second = await context.newPage(); await second.goto(base); await second.locator('#workspace').waitFor({ state: 'visible' });
    await second.locator('#logout').click(); await second.locator('#login').waitFor({ state: 'visible' }); await login(second, 'second@example.test');
    const [response] = await Promise.all([
      first.waitForResponse(r => r.request().method() === 'PATCH'),
      first.locator('#list li[data-task-id="' + task.id + '"] .task-complete').click(),
    ]);
    assert.equal(response.status(), 409);
    await first.locator('#account-conflict').waitFor({ state: 'visible' });
    assert.deepEqual(await accountTasks('second@example.test'), beforeB);
    await second.locator('#logout').click(); await second.locator('#login').waitFor({ state: 'visible' }); await login(second, 'first@example.test');
    await first.locator('#retry-account').click(); await first.locator('#workspace').waitFor({ state: 'visible' });

    // Same-account recovery while a PATCH response is pending must not leave
    // its button disabled after the old epoch finishes.
    await first.evaluate(installCompletionBuffer, { taskPath: '/api/v1/workspace/tasks/' + task.id });
    const recoveryIndex = await first.evaluate(() => window.__pendingCompletions.length);
    await first.locator('#list li[data-task-id="' + task.id + '"] .task-complete').click();
    await first.waitForFunction(() => window.__completionBuffer.ready);
    assert.deepEqual(await first.evaluate(() => {
      const b = window.__completionBuffer;
      return { count: b.count, status: b.status, error: b.error, pending: window.__pendingCompletions.length };
    }), { count: 1, status: 204, error: '', pending: recoveryIndex + 1 });
    await first.evaluate(() => { window.__completionBuffer.failNextList = true; });
    await first.locator('#reload-list').click(); await first.locator('#identity-recovery').waitFor({ state: 'visible' });
    await first.locator('#retry-identity').click(); await first.locator('#workspace').waitFor({ state: 'visible' });
    assert.equal(await first.evaluate(() => window.__completionBuffer.injected401s), 1);
    assert.equal(await first.locator('#list li[data-task-id="' + task.id + '"] .task-complete').isDisabled(), true);
    await within(first.evaluate(async index => {
      window.__completionBuffer.release(); await window.__pendingCompletions[index];
    }, recoveryIndex), 'same-account completion handler ended');
    await first.locator('#list li[data-task-id="' + task.id + '"] .task-complete:enabled').waitFor();
    assert.equal(await first.evaluate(() => window.__completionBuffer.count), 1);
    await first.evaluate(() => window.__completionBuffer.restore());

    // Delay a successful old PATCH across logout/login. Its result must not
    // replace B's list or disclose an A task message in B's workspace.
    await first.evaluate(installCompletionBuffer, { taskPath: '/api/v1/workspace/tasks/' + task.id });
    const pendingIndex = await first.evaluate(() => window.__pendingCompletions.length);
    await first.locator('#list li[data-task-id="' + task.id + '"] .task-complete').click();
    await first.waitForFunction(() => window.__completionBuffer.ready);
    assert.deepEqual(await first.evaluate(() => {
      const b = window.__completionBuffer;
      return { count: b.count, status: b.status, error: b.error, pending: window.__pendingCompletions.length };
    }), { count: 1, status: 204, error: '', pending: pendingIndex + 1 });
    await first.locator('#logout').click(); await first.locator('#login').waitFor({ state: 'visible' }); await login(first, 'second@example.test');
    const beforeMessage = await first.locator('#message').innerText();
    await within(first.evaluate(async index => {
      window.__completionBuffer.release(); await window.__pendingCompletions[index];
    }, pendingIndex), 'old completion handler ended');
    assert.equal(await first.evaluate(() => window.__completionBuffer.count), 1);
    assert.equal(await first.locator('#list li[data-task-id="' + task.id + '"]').count(), 0);
    assert.doesNotMatch(await first.locator('#list').innerText(), /K08|Speichern/);
    assert.equal(await first.locator('#message').innerText(), beforeMessage);
    assert.deepEqual(await first.evaluate(() => window.__completionErrors), []);
    assert.deepEqual(await accountTasks('second@example.test'), beforeB);
  } catch (error) { failure = error; }
  finally {
    try {
      await within(first.evaluate(async () => {
        window.__completionBuffer?.release(); window.__completionBuffer?.restore();
        const settled = await Promise.allSettled(window.__pendingCompletions || []);
        const failures = settled.filter(result => result.status === 'rejected').map(result => result.reason);
        if (failures.length === 1) throw failures[0];
        if (failures.length > 1) throw new AggregateError(failures, 'Completion handlers failed during cleanup');
      }), 'completion cleanup');
    } catch (error) {
      if (failure) console.error('Additional completion cleanup failure:', error);
      else failure = error;
    }
    try { await context.close(); }
    catch (error) { if (failure) console.error('Additional context cleanup failure:', error); else failure = error; }
  }
  if (failure) throw failure;
}

async function testCrossTabAccountBinding(browser) {
  const beforeA = await accountTasks('first@example.test'), beforeB = await accountTasks('second@example.test');
  const context = await browser.newContext(), first = await context.newPage();
  await first.goto(base);
  await login(first, 'first@example.test');
  await openTaskForm(first);
  await first.locator('#task [name=title]').fill('Alter Eingangsentwurf');
  assert.equal(await first.locator('#task [name=project_id]').inputValue(), '');
  assert.equal(await first.locator('#task [name=label_ids]').evaluate(select => select.selectedOptions.length), 0);
  await first.locator('#close-create').click();

  const second = await context.newPage();
  await second.goto(base);
  await second.locator('#workspace').waitFor({ state: 'visible' });
  await second.locator('#logout').click();
  await second.locator('#login').waitFor({ state: 'visible' });
  await login(second, 'second@example.test');

  // A stale tab may neither log out B nor destroy A's hidden draft.
  const logoutConflict = first.waitForResponse(response => response.url().endsWith('/session') && response.request().method() === 'DELETE');
  await first.locator('#logout').click();
  assert.equal((await logoutConflict).status(), 409);
  await first.locator('#account-conflict').waitFor({ state: 'visible' });
  assert.equal(await first.locator('#workspace').isVisible(), false);
  assert.equal(await first.locator('#task [name=title]').inputValue(), 'Alter Eingangsentwurf');
  assert.equal(await second.evaluate(async () => (await (await fetch('/api/v1/me')).json()).email), 'second@example.test');
  await first.locator('#retry-account').click();
  await first.locator('#message').filter({ hasText: 'Weiterhin ein anderes Konto angemeldet.' }).waitFor();

  // Explicitly restore A in the other tab; the old draft becomes accessible again.
  await second.locator('#logout').click();
  await second.locator('#login').waitFor({ state: 'visible' });
  await login(second, 'first@example.test');
  await first.locator('#retry-account').click();
  await first.locator('#workspace').waitFor({ state: 'visible' });
  assert.equal(await first.locator('#task [name=title]').inputValue(), 'Alter Eingangsentwurf');

  await second.locator('#logout').click();
  await second.locator('#login').waitFor({ state: 'visible' });
  await login(second, 'second@example.test');
  const postConflict = first.waitForResponse(response => response.url().endsWith('/api/v1/workspace/tasks') && response.request().method() === 'POST');
  await openTaskForm(first);
  await first.locator('#task button').click();
  assert.equal((await postConflict).status(), 409);
  await first.locator('#account-conflict').waitFor({ state: 'visible' });
  assert.equal(await first.locator('#workspace').isVisible(), false);
  assert.equal(await first.locator('#task [name=title]').inputValue(), 'Alter Eingangsentwurf');
  assert.equal(await second.evaluate(async () => (await (await fetch('/api/v1/me')).json()).email), 'second@example.test');
  assert.deepEqual(await accountTasks('first@example.test'), beforeA);
  assert.deepEqual(await accountTasks('second@example.test'), beforeB);
  await context.close();
}

async function testMixedRefreshFailure(browser) {
  for (const late of ['account', 'unauthorized']) {
  const context = await browser.newContext(), first = await context.newPage();
  let release = () => {};
  try {
    await first.goto(base);
    await login(first, 'first@example.test');
    await openTaskForm(first);
    await first.locator('#task [name=title]').fill('Entwurf bei gemischtem Fehler');
    await first.locator('#close-create').click();
    const second = await context.newPage();
    await second.goto(base);
    await second.locator('#workspace').waitFor({ state: 'visible' });
    await second.locator('#logout').click();
    await second.locator('#login').waitFor({ state: 'visible' });
    await login(second, 'second@example.test');

    let reportBuffered, reportDone, reportError;
    const buffered = new Promise(resolve => { reportBuffered = resolve; });
    const done = new Promise((resolve, reject) => { reportDone = resolve; reportError = reject; });
    const gate = new Promise(resolve => { release = resolve; });
    await first.route('**/api/v1/workspace/*', async route => {
      try {
        const path = new URL(route.request().url()).pathname;
        if (path.endsWith('/projects')) {
          await route.fulfill({ status: 503, contentType: 'application/json', body: '{"error":"test failure"}' });
        } else if (path.endsWith('/tasks')) {
          const response = late === 'account' ? await route.fetch() : null;
          reportBuffered(response ? response.status() : 401);
          await gate;
          if (response) await route.fulfill({ response });
          else await route.fulfill({ status: 401, contentType: 'application/json', body: '{"error":"authentication required"}' });
          reportDone();
        } else {
          await route.fulfill({ status: 200, contentType: 'application/json', body: '[]' });
        }
      } catch (error) { reportError(error); }
    });
    await first.locator('#reload-list').click();
    await first.locator('#message').filter({ hasText: 'Liste konnte nicht aktualisiert werden.' }).waitFor();
    assert.equal(await first.locator('#workspace').isVisible(), true);
    assert.equal(await buffered, late === 'account' ? 409 : 401);
    release();
    await done;
    await first.locator(late === 'account' ? '#account-conflict' : '#identity-recovery').waitFor({ state: 'visible' });
    assert.equal(await first.locator('#workspace').isVisible(), false);
    assert.equal(await first.locator('#task [name=title]').inputValue(), 'Entwurf bei gemischtem Fehler');
    assert.equal(await second.evaluate(async () => (await (await fetch('/api/v1/me')).json()).email), 'second@example.test');
  } finally {
    release();
    await context.close();
  }
  }
}

async function testPendingResultAcrossConflict(browser) {
  for (const failResponse of [true, false]) {
  const title = failResponse ? 'Alter ausstehender Entwurf' : 'Alter bestätigter Entwurf';
  const beforeB = await accountTasks('second@example.test');
  const context = await browser.newContext(), first = await context.newPage();
  await first.goto(base);
  await login(first, 'first@example.test');
  await first.evaluate(fail => {
    const original = window.fetch.bind(window), form = document.querySelector('#task'), handler = form.onsubmit;
    form.onsubmit = function (event) { window.__pendingSubmit = handler.call(this, event); return window.__pendingSubmit; };
    let armed = true;
    const gate = new Promise(resolve => { window.__releaseUnclear = resolve; });
    window.fetch = async (...args) => {
      if (armed && String(args[0]) === '/api/v1/workspace/tasks' && args[1]?.method === 'POST') {
        armed = false;
        const response = await original(...args);
        if (!response.ok) throw new Error('POST not accepted');
        const bytes = await response.arrayBuffer(); window.__unclearBuffered = true;
        await gate;
        if (fail) throw new Error('test lost old account POST response');
        return new Response(bytes, { status: response.status, headers: response.headers });
      }
      return original(...args);
    };
  }, failResponse);
  await openTaskForm(first);
  await first.locator('#task [name=title]').fill(title);
  await first.locator('#task button').click();
  await first.waitForFunction(() => window.__unclearBuffered === true);
  const second = await context.newPage();
  await second.goto(base);
  await second.locator('#workspace').waitFor({ state: 'visible' });
  await second.locator('#logout').click();
  await second.locator('#login').waitFor({ state: 'visible' });
  await login(second, 'second@example.test');
  await first.locator('#close-create').click();
  await first.locator('#reload-list').click();
  await first.locator('#account-conflict').waitFor({ state: 'visible' });
  await first.evaluate(async () => { window.__releaseUnclear(); await window.__pendingSubmit; });
  const status = failResponse ? /Speicherstatus unklar/ : /Gespeichert; Kontoansicht prüfen/;
  assert.match(await first.locator('#task .form-status').innerText(), status);
  await second.locator('#logout').click();
  await second.locator('#login').waitFor({ state: 'visible' });
  await login(second, 'first@example.test');
  await first.locator('#retry-account').click();
  await first.locator('#workspace').waitFor({ state: 'visible' });
  assert.equal(await first.locator('#task [name=title]').inputValue(), title);
  assert.match(await first.locator('#task .form-status').innerText(), status);
  assert.equal((await accountTasks('first@example.test')).filter(task => task.title === title).length, 1);
  assert.deepEqual(await accountTasks('second@example.test'), beforeB);
  await context.close();
  }
}

async function testDelayedSessionHeaders(browser) {
  for (const kind of ['logout', 'unauthorized']) {
    const context = await browser.newContext(), first = await context.newPage();
    let release = () => {};
    try {
      await first.goto(base);
      await login(first, 'first@example.test');
      const identity = await first.evaluate(async () => (await (await fetch('/api/v1/me')).json()).id);
      if (kind === 'unauthorized') {
        const token = (await context.cookies(base)).find(cookie => cookie.name === 'app_session').value;
        const revoke = await fetch(base + '/session', { method: 'DELETE', headers: { Cookie: 'app_session=' + token, 'X-Workspace-Account': identity } });
        assert.equal(revoke.status, 204);
      }
      let reportBuffered, reportDone, reportError;
      const buffered = new Promise(resolve => { reportBuffered = resolve; });
      const done = new Promise((resolve, reject) => { reportDone = resolve; reportError = reject; });
      const gate = new Promise(resolve => { release = resolve; });
      let armed = true;
      const pattern = kind === 'logout' ? '**/session' : '**/api/v1/me';
      await first.route(pattern, async route => {
        const matches = kind === 'logout' ? route.request().method() === 'DELETE' : route.request().method() === 'GET';
        if (!armed || !matches) { await route.continue(); return; }
        armed = false;
        try {
          const response = await route.fetch();
          reportBuffered({ status: response.status(), setCookie: response.headers()['set-cookie'] || '' });
          await gate;
          await route.fulfill({ response });
          reportDone();
        } catch (error) { reportError(error); }
      });
      if (kind === 'logout') {
        await first.locator('#logout').click();
      } else {
        await first.evaluate(() => {
          window.__late401Done = false;
          fetch('/api/v1/me').then(response => { window.__late401Status = response.status; window.__late401Done = true; });
        });
      }
      const old = await buffered;
      assert.equal(old.status, kind === 'logout' ? 204 : 401);
      assert.equal(old.setCookie, '');
      const second = await context.newPage();
      await second.goto(base);
      await login(second, 'second@example.test');
      release();
      await done;
      if (kind === 'logout') await first.locator('#login').waitFor({ state: 'visible' });
      else { await first.waitForFunction(() => window.__late401Done === true); assert.equal(await first.evaluate(() => window.__late401Status), 401); }
      assert.equal(await second.evaluate(async () => (await (await fetch('/api/v1/me')).json()).email), 'second@example.test');
    } finally {
      release();
      await context.close();
    }
  }
}

async function testUncertainLogin(browser) {
  for (const failure of ['body', 'network']) {
    const context = await browser.newContext(), first = await context.newPage();
    let loginPosts = 0;
    first.on('request', request => { if (request.url().endsWith('/session') && request.method() === 'POST') loginPosts++; });
    const firstMe = first.waitForResponse(response => response.url().endsWith('/api/v1/me'));
    await first.goto(base);
    assert.equal((await firstMe).status(), 401);
    if (failure === 'body') {
      await first.route('**/session', async route => {
        if (route.request().method() !== 'POST') { await route.continue(); return; }
        // Node fetch has no browser cookie jar; deliver the real Set-Cookie with a corrupt body.
        const response = await fetch(base + '/session', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: route.request().postData() });
        assert.equal(response.status, 200);
        assert.ok(response.headers.get('set-cookie'));
        await route.fulfill({ status: response.status, headers: Object.fromEntries(response.headers), body: '{' });
      });
    } else {
      await first.evaluate(() => {
        const original = window.fetch.bind(window);
        window.fetch = async (...args) => {
          const response = await original(...args);
          if (String(args[0]) === '/session' && args[1]?.method === 'POST') {
            await response.arrayBuffer(); throw new Error('test lost response');
          }
          return response;
        };
      });
    }
    await first.locator('#login [name=email]').fill('first@example.test');
    await first.locator('#login [name=password]').fill(password);
    await first.locator('#login button[type=submit]').click();
    await first.locator('#uncertain-login').waitFor({ state: 'visible' });
    assert.equal(await first.locator('#login [name=password]').inputValue(), '');
    assert.equal(await first.locator('#workspace').isVisible(), false);
    assert.equal(await first.evaluate(async () => (await (await fetch('/api/v1/me')).json()).email), 'first@example.test');

    const second = await context.newPage();
    await second.goto(base);
    await second.locator('#workspace').waitFor({ state: 'visible' });
    await second.locator('#logout').click();
    await second.locator('#login').waitFor({ state: 'visible' });
    await login(second, 'second@example.test');
    await first.locator('#check-uncertain').click();
    await first.locator('#message').filter({ hasText: 'Keine Sitzung für das angegebene Konto.' }).waitFor();
    assert.equal(await first.locator('#workspace').isVisible(), false);
    assert.equal(loginPosts, 1);

    await second.locator('#logout').click();
    await second.locator('#login').waitFor({ state: 'visible' });
    await login(second, 'first@example.test');
    await first.locator('#check-uncertain').click();
    await first.locator('#workspace').waitFor({ state: 'visible' });
    assert.equal(loginPosts, 1);
    await context.close();
  }
}

async function testDelayedLoginHeaders(browser) {
  const beforeA = await accountTasks('first@example.test'), beforeB = await accountTasks('second@example.test');
  const context = await browser.newContext(), first = await context.newPage(), second = await context.newPage();
  let release = () => {};
  try {
    await first.goto(base);
    await second.goto(base);
    let reportBuffered, reportDone, reportError;
    const buffered = new Promise(resolve => { reportBuffered = resolve; });
    const done = new Promise((resolve, reject) => { reportDone = resolve; reportError = reject; });
    const gate = new Promise(resolve => { release = resolve; });
    await first.route('**/session', async route => {
      if (route.request().method() !== 'POST') { await route.continue(); return; }
      try {
        // Keep the successful upstream response outside the browser until the gate opens.
        const response = await fetch(base + '/session', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: route.request().postData() });
        const headers = Object.fromEntries(response.headers), body = await response.text();
        reportBuffered({ status: response.status, cookie: !!headers['set-cookie'] });
        await gate;
        await route.fulfill({ status: response.status, headers, body });
        reportDone();
      } catch (error) { reportError(error); }
    });
    await first.locator('#login [name=email]').fill('first@example.test');
    await first.locator('#login [name=password]').fill(password);
    await first.locator('#login button[type=submit]').click();
    assert.deepEqual(await buffered, { status: 200, cookie: true });
    assert.equal((await context.cookies(base)).filter(cookie => cookie.name === 'app_session').length, 0);
    await login(second, 'second@example.test');
    await openTaskForm(second);
    await second.locator('#task [name=title]').fill('B Entwurf bei spätem A-Login');
    assert.equal(await second.evaluate(async () => (await (await fetch('/api/v1/me')).json()).email), 'second@example.test');
    release();
    await done;
    await first.locator('#workspace').waitFor({ state: 'visible' });
    assert.equal(await second.evaluate(async () => (await (await fetch('/api/v1/me')).json()).email), 'first@example.test');
    const conflict = second.waitForResponse(response => response.url().endsWith('/api/v1/workspace/tasks') && response.request().method() === 'POST');
    await second.locator('#task button').click();
    assert.equal((await conflict).status(), 409);
    await second.locator('#account-conflict').waitFor({ state: 'visible' });
    assert.equal(await second.locator('#task [name=title]').inputValue(), 'B Entwurf bei spätem A-Login');
    assert.deepEqual(await accountTasks('first@example.test'), beforeA);
    assert.deepEqual(await accountTasks('second@example.test'), beforeB);
  } finally {
    release();
    await context.close();
  }
}

async function testLoginRecovery(browser) {
  for (const failedEndpoint of ['identity', 'workspace']) {
    for (const action of ['retry', 'logout']) {
      const context = await browser.newContext(), page = await context.newPage();
      let loginPosts = 0;
      page.on('request', request => { if (request.url().endsWith('/session') && request.method() === 'POST') loginPosts++; });
      const firstMe = page.waitForResponse(response => response.url().endsWith('/api/v1/me'));
      await page.goto(base);
      assert.equal((await firstMe).status(), 401);
      const endpoint = failedEndpoint === 'identity' ? '**/api/v1/me' : '**/api/v1/workspace/tasks';
      await page.route(endpoint, route => route.fulfill({ status: 503, contentType: 'application/json', body: '{"error":"test failure"}' }), { times: 1 });
      await page.locator('#login [name=email]').fill('first@example.test');
      await page.locator('#login [name=password]').fill(password);
      await page.locator('#login button[type=submit]').click();
      await page.locator('#identity-recovery').waitFor({ state: 'visible' });
      const expectedMessage = failedEndpoint === 'identity' ? 'Sitzung möglicherweise aktiv' : 'Angemeldet; Liste konnte nicht geladen werden';
      await page.locator('#message').filter({ hasText: expectedMessage }).waitFor();
      assert.equal(await page.locator('#login').isVisible(), false);
      assert.equal(await page.locator('#workspace').isVisible(), false);
      assert.equal(loginPosts, 1);
      if (action === 'retry') {
        await page.locator('#retry-identity').click();
        await page.locator('#workspace').waitFor({ state: 'visible' });
        assert.equal(loginPosts, 1);
        await page.locator('#logout').click();
      } else {
        await page.locator('#logout-recovery').click();
      }
      await page.locator('#login').waitFor({ state: 'visible' });
      assert.equal(loginPosts, 1);
      await context.close();
    }
  }
}

(async () => {
  // Reserve an ephemeral loopback port, also reused after the server restart.
  const probe = net.createServer();
  await new Promise((resolve, reject) => probe.once('error', reject).listen(0, '127.0.0.1', resolve));
  port = probe.address().port;
  base = 'http://127.0.0.1:' + port;
  await new Promise(resolve => probe.close(resolve));
  await start();

  let r = await fetch(base + '/setup', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-Setup-Token': token },
    body: JSON.stringify({ email: 'first@example.test', password }),
  });
  assert.equal(r.status, 201);
  const cookie = r.headers.get('set-cookie').split(';')[0];
  r = await fetch(base + '/api/v1/accounts', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Cookie: cookie },
    body: JSON.stringify({ email: 'second@example.test', password }),
  });
  assert.equal(r.status, 201);

  browser = await chromium.launch({ executablePath: process.env.CHROME_BIN, headless: true, args: ['--no-sandbox'] });
  console.log('Browser:', browser.version());
  if(process.argv.includes('--reminders')) return await testReminders(browser);
  if(process.argv.includes('--registration')) return await testRegistration(browser);
  if(process.argv.includes('--editor')) return await testTaskEditor(browser);
  if(process.argv.includes('--board')) return await testBoardNavigation(browser);
  if(process.argv.includes('--planning')) {
    await testPlanningWeek(browser);
    await testReservations(browser);
    console.log('PASS: K11 reservations');
    return;
  }
  await testLoginRecovery(browser);

  // Hold the actual automatic identity check from page startup for account A.
  const initialContext = await browser.newContext();
  await initialContext.addCookies([{ name: 'app_session', value: cookie.slice('app_session='.length), domain: '127.0.0.1', path: '/' }]);
  const initialPage = await initialContext.newPage();
  await initialPage.addInitScript(() => {
    const original = window.fetch.bind(window);
    let armed = true;
    const gate = new Promise(resolve => { window.__releaseInitialMe = resolve; });
    window.fetch = async (...args) => {
      if (armed && String(args[0]) === '/api/v1/me') {
        armed = false;
        const response = await original(...args), bytes = await response.arrayBuffer();
        window.__initialEmail = JSON.parse(new TextDecoder().decode(bytes)).email;
        window.__initialMeBuffered = true;
        await gate;
        const buffered = new Response(bytes, { status: response.status, headers: response.headers });
        const json = buffered.json.bind(buffered);
        buffered.json = async () => {
          const result = await json();
          // The app's promise continuations run before this event-loop fence.
          setTimeout(() => { window.__initialMeHandled = true; }, 0);
          return result;
        };
        return buffered;
      }
      return original(...args);
    };
  });
  await initialPage.goto(base);
  await initialPage.waitForFunction(() => window.__initialMeBuffered === true);
  assert.equal(await initialPage.evaluate(() => window.__initialEmail), 'first@example.test');
  await login(initialPage, 'second@example.test');
  await initialPage.evaluate(() => {
    const original = window.refresh;
    window.__lateRefreshes = 0;
    window.refresh = (...args) => { window.__lateRefreshes++; return original(...args); };
    window.__releaseInitialMe();
  });
  await initialPage.waitForFunction(() => window.__initialMeHandled === true);
  assert.equal(await initialPage.evaluate(() => window.__lateRefreshes), 0);
  assert.equal(await initialPage.evaluate(async () => (await (await fetch('/api/v1/me')).json()).email), 'second@example.test');
  await initialContext.close();

  const context = await browser.newContext();
  const page = await context.newPage();
  const initialMe = page.waitForResponse(response => response.url().endsWith('/api/v1/me'));
  await page.goto(base);
  assert.equal((await initialMe).status(), 401);

  // A stale identity check for A is buffered while B logs in. A second submit
  // must not issue another session request, even if dispatched programmatically.
  await context.addCookies([{ name: 'app_session', value: cookie.slice('app_session='.length), domain: '127.0.0.1', path: '/' }]);
  await page.evaluate(() => {
    const original = window.fetch.bind(window);
    let holdMe = true, holdLogin = true;
    const meGate = new Promise(resolve => { window.__releaseStaleMe = resolve; });
    const loginGate = new Promise(resolve => { window.__releaseLogin = resolve; });
    window.__loginPosts = 0;
    window.fetch = async (...args) => {
      const path = String(args[0]), method = args[1]?.method || 'GET';
      if (path === '/api/v1/me' && holdMe) {
        holdMe = false;
        const response = await original(...args), bytes = await response.arrayBuffer();
        window.__staleEmail = JSON.parse(new TextDecoder().decode(bytes)).email;
        window.__staleMeBuffered = true;
        await meGate;
        return new Response(bytes, { status: response.status, headers: response.headers });
      }
      if (path === '/session' && method === 'POST') {
        window.__loginPosts++;
        if (holdLogin) {
          holdLogin = false;
          const response = await original(...args), bytes = await response.arrayBuffer();
          window.__loginBuffered = true;
          await loginGate;
          return new Response(bytes, { status: response.status, headers: response.headers });
        }
      }
      return original(...args);
    };
    window.__staleLoginDone = false;
    window.loggedIn().then(
      () => { window.__staleLoginDone = true; },
      error => { window.__staleLoginError = String(error); window.__staleLoginDone = true; },
    );
  });
  await page.waitForFunction(() => window.__staleMeBuffered === true);
  assert.equal(await page.evaluate(() => window.__staleEmail), 'first@example.test');
  await page.locator('#login [name=email]').fill('second@example.test');
  await page.locator('#login [name=password]').fill(password);
  await page.locator('#login button[type=submit]').click();
  await page.waitForFunction(() => window.__loginBuffered === true);
  assert.equal(await page.locator('#login button[type=submit]').isDisabled(), true);
  await page.locator('#login [name=email]').fill('first@example.test');
  await page.locator('#login').evaluate(form => form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true })));
  assert.equal(await page.evaluate(() => window.__loginPosts), 1);
  await page.evaluate(() => window.__releaseLogin());
  await page.locator('#workspace').waitFor({ state: 'visible' });
  await page.evaluate(() => window.__releaseStaleMe());
  await page.waitForFunction(() => window.__staleLoginDone === true);
  assert.equal(await page.evaluate(() => window.__staleLoginError || ''), '');
  assert.equal(await page.evaluate(async () => (await (await fetch('/api/v1/me')).json()).email), 'second@example.test');
  assert.equal(await page.locator('#list li[data-task-id]').count(), 0);
  await page.locator('#logout').click();
  await page.locator('#login').waitFor({ state: 'visible' });
  await login(page, 'first@example.test');

  await page.locator('#project [name=name]').fill('Studium');
  await page.locator('#project button').click();
  await page.locator('#section [name=project_id] option').getByText('Studium').waitFor({ state: 'attached' });
  await page.locator('#section [name=project_id]').selectOption({ label: 'Studium' });
  await page.locator('#section [name=name]').fill('GNSS');
  await page.locator('#section button').click();
  await openTaskForm(page);
  await page.locator('#task [name=project_id]').selectOption({ label: 'Studium' });
  await page.locator('#task [name=section_id] option').getByText('GNSS').waitFor({ state: 'attached' });
  await page.locator('#task [name=section_id]').selectOption({ label: 'GNSS' });
  await page.locator('#close-create').click();
  await page.locator('#label [name=name]').fill('Lernen');
  await page.locator('#label button').click();
  await page.locator('#task [name=label_ids] option').getByText('Lernen').waitFor({ state: 'attached' });
  await page.locator('#label [name=name]').fill('Prüfung');
  await page.locator('#label button').click();
  await page.locator('#task [name=label_ids] option').getByText('Prüfung').waitFor({ state: 'attached' });
  await openTaskForm(page);
  await page.locator('#task [name=label_ids]').selectOption([{ label: 'Lernen' }, { label: 'Prüfung' }]);
  await page.locator('#close-create').click();
  await page.locator('#label [name=name]').fill('Zusätzlich');
  await page.locator('#label button').click();
  await page.locator('#task [name=label_ids] option').getByText('Zusätzlich').waitFor({ state: 'attached' });
  assert.deepEqual(await page.locator('#task [name=label_ids]').evaluate(select => Array.from(select.selectedOptions, o => o.textContent).sort()), ['Lernen', 'Prüfung']);
  await page.locator('#label [name=name]').fill('Lernen');
  await page.locator('#label button').click();
  await page.locator('#label .form-status').filter({ hasText: 'Nicht gespeichert (HTTP 409).' }).waitFor();
  assert.equal(await page.locator('#workspace').isVisible(), true);
  assert.equal(await page.locator('#account-conflict').isVisible(), false);
  await openTaskForm(page);
  await page.locator('#task [name=title]').fill('Ex2');
  await page.locator('#task [name=note]').fill('Notiz A');
  await page.locator('#task [name=link]').fill('https://example.test/a');
  await page.locator('#task [name=priority]').selectOption('2');
  await page.locator('#task button').click();
  await page.locator('#list').getByText('Studium / GNSS: Ex2', { exact: false }).waitFor();
  const createdTask = (await workspaceTasks(page)).find(t => t.title === 'Ex2');
  assert.equal(createdTask.label_ids.length, 2);
  await page.waitForFunction(() => !document.querySelector('#task button').disabled);

  // A processed POST is held before its response reaches the form handler.
  await page.evaluate(() => {
    const original = window.fetch.bind(window);
    let armed = true;
    const gate = new Promise(resolve => { window.__releaseTaskPost = resolve; });
    window.__taskPosts = 0;
    window.fetch = async (...args) => {
      if (String(args[0]) === '/api/v1/workspace/tasks' && args[1]?.method === 'POST') {
        window.__taskPosts++;
        if (armed) {
          armed = false;
          const response = await original(...args), bytes = await response.arrayBuffer();
          window.__taskPostBuffered = true;
          await gate;
          return new Response(bytes, { status: response.status, headers: response.headers });
        }
      }
      return original(...args);
    };
  });
  await openTaskForm(page);
  await page.locator('#task [name=title]').fill('Erste Aufgabe');
  await page.locator('#task [name=note]').fill('Gespeicherte Notiz');
  await page.locator('#task [name=link]').fill('https://example.test/erste');
  await page.locator('#task button').click();
  await page.waitForFunction(() => window.__taskPostBuffered === true);
  assert.equal(await page.locator('#task button').isDisabled(), true);
  await page.locator('#task').evaluate(form => form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true })));
  assert.equal(await page.evaluate(() => window.__taskPosts), 1);
  await page.locator('#task [name=title]').fill('Nächster Entwurf');
  await page.locator('#task [name=note]').fill('Neue Notiz');
  await page.locator('#task [name=link]').fill('https://example.test/neu');
  await page.locator('#task').evaluate(form => form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true })));
  assert.equal(await page.evaluate(() => window.__taskPosts), 1);
  await page.evaluate(() => window.__releaseTaskPost());
  // Task titles also occur in the parent selector; require the rendered list,
  // not an option or an arbitrary first match elsewhere on the page.
  await page.locator('#list').getByText('Erste Aufgabe', { exact: false }).waitFor();
  assert.equal(await page.locator('#task [name=parent_id] option').filter({ hasText: /^Erste Aufgabe$/ }).count(), 1);
  await page.waitForFunction(() => !document.querySelector('#task button').disabled);
  assert.equal(await page.locator('#task [name=title]').inputValue(), 'Nächster Entwurf');
  assert.equal(await page.locator('#task [name=note]').inputValue(), 'Neue Notiz');
  assert.equal(await page.locator('#task [name=link]').inputValue(), 'https://example.test/neu');
  const savedCount = (await workspaceTasks(page)).filter(t => t.title === 'Erste Aufgabe').length;
  assert.equal(savedCount, 1);

  await page.reload();
  await openListForms(page);
  await page.locator('#list').getByText('Notiz A', { exact: false }).waitFor();
  assert.match(await page.locator('#list').innerText(), /Lernen/);
  assert.match(await page.locator('#list').innerText(), /https:\/\/example\.test\/a/);
  assert.match(await page.locator('#list').innerText(), /Priorität: 2/);

  // Older refreshes, whether successful or failed, cannot overwrite newer UI.
  for (const failOld of [false, true]) {
    await bufferOldRefresh(page, failOld);
    const title = failOld ? 'Neu trotz altem Fehler' : 'Neu trotz alter Liste';
    await openTaskForm(page);
    await page.locator('#task [name=title]').fill(title);
    await page.locator('#task button').click();
    await page.locator('#list').getByText(title, { exact: false }).waitFor();
    await page.waitForFunction(() => !document.querySelector('#task button').disabled);
    await page.evaluate(() => window.__releaseSameAccountRefresh());
    await page.waitForFunction(() => window.__sameAccountDone === true);
    assert.equal(await page.evaluate(() => window.__sameAccountError), '');
    assert.equal(await page.evaluate(() => window.__sameAccountResult), false);
    assert.match(await page.locator('#list').innerText(), new RegExp(title));
    assert.equal(await page.locator('#message').innerText(), 'Gespeichert.');
  }

  // A confirmed POST with a failed refresh is still reported as saved.
  await page.evaluate(() => {
    const original = window.fetch.bind(window);
    let failNext = false;
    window.__restoreRefreshFailure = () => { window.fetch = original; };
    window.fetch = async (...args) => {
      if (String(args[0]) === '/api/v1/workspace/tasks' && args[1]?.method === 'POST') {
        const response = await original(...args);
        failNext = response.ok;
        return response;
      }
      if (String(args[0]) === '/api/v1/workspace/tasks' && args[1]?.method === 'GET' && failNext) {
        failNext = false;
        throw new Error('test refresh failure');
      }
      return original(...args);
    };
  });
  await openTaskForm(page);
  await page.locator('#task [name=title]').fill('Erfolgreich trotz Fehler');
  await page.locator('#task button').click();
  await page.locator('#message').filter({ hasText: 'Gespeichert; Liste konnte nicht aktualisiert werden.' }).waitFor();
  const confirmed = (await workspaceTasks(page)).filter(t => t.title === 'Erfolgreich trotz Fehler').length;
  assert.equal(confirmed, 1);
  await page.waitForFunction(() => !document.querySelector('#task button').disabled);
  await page.evaluate(() => window.__restoreRefreshFailure());

  // Losing the POST response must not cause an automatic retry or false success.
  await page.evaluate(() => {
    const original = window.fetch.bind(window);
    let armed = true;
    const gate = new Promise(resolve => { window.__releaseAmbiguous = resolve; });
    window.__ambiguousPosts = 0;
    window.fetch = async (...args) => {
      if (String(args[0]) === '/api/v1/workspace/tasks' && args[1]?.method === 'POST') {
        window.__ambiguousPosts++;
        if (armed) {
          armed = false;
          const response = await original(...args);
          if (!response.ok) throw new Error('POST was not accepted');
          await response.arrayBuffer(); window.__ambiguousBuffered = true;
          await gate;
          throw new Error('test lost POST response');
        }
      }
      return original(...args);
    };
  });
  await openTaskForm(page);
  await page.locator('#task [name=title]').fill('Unklare Antwort');
  await page.locator('#task button').click();
  await page.waitForFunction(() => window.__ambiguousBuffered === true);
  await page.locator('#close-create').click();
  await page.locator('#label [name=name]').fill('Überlappend');
  await page.locator('#label button').click();
  await page.locator('#label .form-status').filter({ hasText: 'Gespeichert.' }).waitFor();
  await page.waitForFunction(() => !document.querySelector('#label button').disabled);
  await page.evaluate(() => window.__releaseAmbiguous());
  await openTaskForm(page);
  await page.locator('#task .form-status').filter({ hasText: 'Speicherstatus unklar. Bitte die Liste prüfen, bevor du erneut speicherst.' }).waitFor();
  assert.equal(await page.evaluate(() => window.__ambiguousPosts), 1);
  assert.equal(await page.locator('#task [name=title]').inputValue(), 'Unklare Antwort');
  const ambiguous = (await workspaceTasks(page)).filter(t => t.title === 'Unklare Antwort').length;
  assert.equal(ambiguous, 1);
  await page.locator('#close-create').click();
  await page.locator('#reload-list').click();
  await page.getByText('Liste aktualisiert.', { exact: true }).waitFor();
  assert.match(await page.locator('#task .form-status').innerText(), /Speicherstatus unklar/);
  assert.equal(await page.locator('#task [name=title]').inputValue(), 'Unklare Antwort');
  await stop();
  await start();
  await page.reload();
  await openListForms(page);
  await page.locator('#list').getByText('Studium / GNSS: Ex2', { exact: false }).waitFor();
  await openTaskForm(page);
  await page.locator('#task [name=project_id]').selectOption('');
  await page.locator('#task [name=title]').fill('Inbox A');
  await page.locator('#task button').click();
  await page.locator('#list').getByText('Eingang: Inbox A', { exact: false }).waitFor();

  // Buffer a real response from A until B has logged in and saved a task.
  await page.evaluate(() => {
    const original = window.fetch.bind(window);
    let armed = true;
    const gate = new Promise(resolve => { window.__releaseOld = resolve; });
    window.fetch = async (...args) => {
      if (armed && String(args[0]).endsWith('/api/v1/workspace/tasks') &&
          (!args[1] || args[1].method === 'GET')) {
        armed = false;
        const response = await original(...args);
        if (!response.ok) throw new Error('old fetch failed');
        const bytes = await response.arrayBuffer();
        window.__bufferedOld = true;
        await gate;
        return new Response(bytes, { status: response.status, headers: response.headers });
      }
      return original(...args);
    };
    window.__oldDone = false;
    window.refresh().then(
      () => { window.__oldDone = true; },
      error => { window.__oldError = String(error); window.__oldDone = true; },
    );
  });
  await page.waitForFunction(() => window.__bufferedOld === true);
  // Keep A's POST pending across logout and B's own pending POST.
  await page.evaluate(() => {
    const original = window.fetch.bind(window), form = document.querySelector('#task');
    const handler = form.onsubmit;
    window.__submissionPromises = [];
    form.onsubmit = function (event) {
      const pending = handler.call(this, event);
      window.__submissionPromises.push(pending);
      return pending;
    };
    let index = 0;
    const gates = [new Promise(resolve => { window.__releasePostA = resolve; }), new Promise(resolve => { window.__releasePostB = resolve; })];
    window.fetch = async (...args) => {
      if (String(args[0]) === '/api/v1/workspace/tasks' && args[1]?.method === 'POST' && index < 2) {
        const current = index++;
        const response = await original(...args), bytes = await response.arrayBuffer();
        window[current === 0 ? '__postABuffered' : '__postBBuffered'] = true;
        await gates[current];
        return new Response(bytes, { status: response.status, headers: response.headers });
      }
      return original(...args);
    };
  });
  await openTaskForm(page);
  await page.locator('#task [name=title]').fill('A während Logout');
  await page.locator('#task button').click();
  await page.waitForFunction(() => window.__postABuffered === true);
  await page.locator('#task [name=note]').fill('privater Entwurf');
  await page.locator('#close-create').click();

  // The server processes logout, but the response is lost in transit.
  await page.route('**/session', async route => {
    if (route.request().method() === 'DELETE') {
      await route.fetch();
      await route.abort('failed');
    } else {
      await route.continue();
    }
  }, { times: 1 });
  await page.locator('#logout').click();
  await page.locator('#retry-logout').waitFor({ state: 'visible' });
  assert.equal(await page.locator('#login').isVisible(), false);
  assert.equal(await page.locator('#workspace').isVisible(), false);
  assert.equal(await page.locator('#task [name=note]').inputValue(), 'privater Entwurf');
  await page.locator('#retry-logout').click();
  await page.locator('#login').waitFor({ state: 'visible' });
  assert.equal(await page.locator('#task [name=note]').inputValue(), '');
  assert.equal(await page.locator('#task [name=label_ids] option').count(), 0);
  await login(page, 'second@example.test');
  assert.equal(await page.locator('#task [name=note]').inputValue(), '');
  assert.equal(await page.locator('#task [name=priority] option').count(), 4);
  await openTaskForm(page);
  await page.locator('#task [name=title]').fill('Inbox B');
  await page.locator('#task button').click();
  await page.waitForFunction(() => window.__postBBuffered === true);
  await page.locator('#task [name=title]').fill('B neuer Entwurf');
  await page.locator('#task [name=note]').fill('B neue Notiz');
  await page.evaluate(async () => { window.__releasePostA(); await window.__submissionPromises[0]; });
  assert.equal(await page.locator('#task button').isDisabled(), true);
  assert.equal(await page.locator('#task [name=title]').inputValue(), 'B neuer Entwurf');
  await page.evaluate(async () => { window.__releasePostB(); await window.__submissionPromises[1]; });
  await page.locator('#list').getByText('Eingang: Inbox B', { exact: false }).waitFor();
  assert.equal(await page.locator('#task [name=title]').inputValue(), 'B neuer Entwurf');
  assert.equal(await page.locator('#task [name=note]').inputValue(), 'B neue Notiz');
  await page.evaluate(() => window.__releaseOld());
  await page.waitForFunction(() => window.__oldDone === true);
  assert.equal(await page.evaluate(() => window.__oldError || ''), '');
  assert.equal(await page.locator('#list li[data-task-id]').count(), 1);
  assert.equal(await page.locator('#task [name=label_ids] option').count(), 0);
  assert.doesNotMatch(await page.locator('#list').innerText(), /Ex2|Inbox A/);

  // This checks URL confidentiality, not whether the app works without JS.
  const nojs = await browser.newContext({ javaScriptEnabled: false });
  const nojsPage = await nojs.newPage();
  await nojsPage.goto(base);
  await nojsPage.locator('#login [name=email]').fill('first@example.test');
  await nojsPage.locator('#login [name=password]').fill(password);
  await nojsPage.locator('#login button[type=submit]').click();
  assert.equal(new URL(nojsPage.url()).pathname, '/session');
  assert.equal(new URL(nojsPage.url()).search, '');
  await nojs.close();
  await context.close();
  await testCrossTabAccountBinding(browser);
  await testMixedRefreshFailure(browser);
  await testPendingResultAcrossConflict(browser);
  await testUncertainLogin(browser);
  await testDelayedSessionHeaders(browser);
  await testDelayedLoginHeaders(browser);
  await testSubtasks(browser);
  await testCompletionAccountSwitch(browser);
  await testBoardAndGroupMoves(browser);
  await testPlanning(browser);
  await testReservations(browser);
  await testPlanningWeek(browser);
  await testBoardNavigation(browser);
  await testTaskEditor(browser);
  await testRegistration(browser);
  await testReminders(browser);
  console.log('PASS: K11 calendar reservations, Today, moving and cancellation; K10 planning fields, remaining effort and date views; K09 board/list, atomic group moves and move races; K08 hierarchy, independent completion/reopening, persistence, completion races and account binding; login guards and recovery, multi-label draft, single-flight writes, draft preservation, refresh ordering, ambiguous response, cross-tab account binding, delayed session/login headers, logout retry, reload/restart, JavaScript disabled');
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
}).finally(async () => {
  try {
    if (browser) await browser.close();
  } finally {
    await stop();
    fs.rmSync(dir, { recursive: true, force: true });
  }
});
