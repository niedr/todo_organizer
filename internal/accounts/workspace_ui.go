package accounts

import (
	"embed"
	"net/http"
	"strings"
)

//go:embed reminders.html
var reminderHTML string

//go:embed reminders.js
var reminderScript string

//go:embed planning.js
var planningRules string

//go:embed fonts/*.woff2
var fonts embed.FS

//go:embed registration.html
var registrationHTML string

//go:embed registration.js
var registrationScript string

//go:embed editor.html
var editorHTML string

//go:embed editor.js
var editorScript string

//go:embed editor.css
var editorStyle string

//go:embed workspace.css
var workspaceStyle string

//go:embed icons.svg
var iconSprite string

//go:embed navigation.js
var navigation string

func serveFont(w http.ResponseWriter, r *http.Request) {
	data, err := fonts.ReadFile(strings.TrimPrefix(r.URL.Path, "/"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "font/woff2")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(data)
}

// This is a local development UI, not the offline-capable production PWA.
func serveWorkspace(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; font-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	_, _ = w.Write([]byte(workspaceHTML))
}

var workspaceHTML = `<!doctype html>
<html lang="de"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Aufgaben – lokaler Entwicklungsstand</title>
<style>` + workspaceStyle + editorStyle + `</style></head>
<body>` + iconSprite + `<p id="message" role="status"></p><button id="retry-logout" hidden>Abmeldung erneut versuchen</button>
<section id="uncertain-login" hidden><p>Die Anmeldeantwort ist unklar. Prüfe ausdrücklich, ob eine Sitzung für das angegebene Konto besteht; es wird nicht erneut angemeldet oder abgemeldet.</p><button id="check-uncertain">Sitzung prüfen</button><button id="back-to-login">Zur Anmeldung</button></section>
<section id="identity-recovery" hidden><p>Die Sitzung konnte nicht bestätigt werden. Identität erneut prüfen oder abmelden.</p><button id="retry-identity">Identität erneut prüfen</button><button id="logout-recovery">Abmelden</button></section>
<section id="account-conflict" hidden><p>Das Konto hat sich in einem anderen Tab geändert. Der alte Entwurf bleibt in diesem Tab ausgeblendet und wird nicht gesendet. Bitte im anderen Tab wieder das ursprüngliche Konto anmelden und hier erneut prüfen; beim Neuladen geht der Entwurf verloren.</p><button id="retry-account">Ursprüngliches Konto erneut prüfen</button></section>
<form id="login" method="post" action="/session">
  <h2>Anmelden</h2>
  <p id="registration-success" role="status"></p>
  <label>E-Mail <input name="email" type="email" required autocomplete="username"></label>
  <label>Passwort <input name="password" type="password" required autocomplete="current-password"></label>
  <button type="submit">Anmelden</button>
  <button type="button" id="open-registration" aria-haspopup="dialog">Konto erstellen</button>
</form>
` + registrationHTML + `
<div id="workspace" hidden>
<aside id="sidebar" aria-label="Seitenleiste">
  <div class="user"><span id="avatar"></span><strong id="user-name"></strong>
    <button id="hide-sidebar" data-icon="panel-left" aria-label="Seitenleiste schließen"></button>
  </div>
  <button class="primary" data-create="task" data-icon="plus">Aufgabe hinzufügen</button>
  <nav aria-label="Hauptnavigation">
    <button id="find" data-icon="search">Suchen</button>
    <button id="inbox" data-icon="inbox">Eingang <small id="inbox-count"></small></button>
    <button id="view-today" data-icon="calendar-check">Heute <small id="today-count"></small></button>
    <button id="view-upcoming" data-icon="calendar-days">Demnächst</button>
    <button id="open-reminders" data-icon="bell" aria-haspopup="dialog">Fristen <small id="reminder-count"></small></button>
    <button id="view-calendar" data-icon="calendar-range">Kalender</button>
    <button id="view-week" data-icon="chart-no-axes-column">Woche</button>
  </nav>
  <div class="caption">Meine Projekte<button data-create="project" aria-label="Projekt anlegen" data-icon="plus"></button></div>
  <nav id="projects" aria-label="Meine Projekte"></nav>
  <div class="caption">Organisation</div>
  <button data-create="section" data-icon="layers">Abschnitt anlegen</button>
  <button data-create="label" data-icon="tag">Label anlegen</button>
  <button id="logout" data-icon="log-out">Abmelden</button>
</aside>
<button id="shade" aria-label="Menü schließen"></button>
<main id="content">
  <header id="page-header">
    <div class="toolbar">
      <button id="show-sidebar" data-icon="menu" aria-label="Navigation öffnen"></button>
      <label class="picker">Meine Projekte <span>/</span>
      <select aria-label="Projektansicht" id="workspace-project"><option value="*">Alle Aufgaben</option></select></label>
      <div class="view-controls">
        <button id="view-list" data-icon="list" aria-label="Liste">Liste</button>
        <button id="view-board" data-icon="columns-3" aria-label="Board">Board</button>
        <button id="reload-list" data-icon="refresh-cw" aria-label="Liste aktualisieren"></button>
        <button id="mobile-add" data-icon="plus" data-create="task" aria-label="Aufgabe hinzufügen"></button>
      </div>
    </div>
    <div class="headline">
      <div><h1><span id="hash">#</span><span id="page-name"></span></h1><p id="summary"></p></div>
      <div id="filters" aria-label="Board filtern">
        <button data-filter="all">Alle Module</button>
        <button data-filter="overdue">Überfällig</button>
        <button data-filter="subtasks">Mit Unteraufgaben</button>
      </div>
    </div>
    <div id="searchbar" hidden><input id="query" type="search" aria-label="Aufgaben suchen" placeholder="Titel, Notiz oder Label suchen">
      <button id="end-search" aria-label="Suche schließen" data-icon="x"></button></div>
  </header>
` + reminderHTML + `
<details class="creation"><summary>Projekt anlegen</summary><form id="project"><h2>Projekt anlegen</h2><label>Name <input name="name" required maxlength="500"></label><button>Projekt speichern</button><p class="form-status" role="status"></p></form></details>
<details class="creation"><summary>Abschnitt anlegen</summary><form id="section"><h2>Abschnitt anlegen</h2><label>Projekt <select name="project_id" required></select></label><label>Name <input name="name" required maxlength="500"></label><button>Abschnitt speichern</button><p class="form-status" role="status"></p></form></details>
<details class="creation"><summary>Label anlegen</summary><form id="label"><h2>Label anlegen</h2><label>Name <input name="name" required maxlength="500"></label><button>Label speichern</button><p class="form-status" role="status"></p></form></details>
<dialog id="create-task" aria-labelledby="create-heading">
  <header>
    <h2 class="editor-path" id="create-heading">Aufgabe hinzufügen</h2>
    <button type="button" id="close-create" aria-label="Schließen" data-icon="x"></button>
  </header>
  <form id="task" method="post">
    <div class="create-scroll">
      <input name="title" required maxlength="500" aria-label="Titel" placeholder="Was steht an?" autofocus>
      <details class="advanced">
        <summary>Weitere Details</summary>
        <div class="create-fields">
          <label class="wide">Übergeordnete Aufgabe <select name="parent_id"></select></label>
          <p class="wide">Unteraufgaben übernehmen Projekt und Abschnitt. Jede Aufgabe wird unabhängig manuell erledigt.</p>
          <label>Projekt oder Eingang <select name="project_id"></select></label>
          <label>Abschnitt <select name="section_id"></select></label>
          <label class="wide">Notiz <textarea name="note" maxlength="8000"></textarea></label>
          <label class="wide">Link (http/https) <input name="link" type="url" maxlength="2000"></label>
          <label>Priorität <select name="priority"><option value="0">Keine</option><option value="1">Niedrig</option><option value="2">Mittel</option><option value="3">Hoch</option></select></label>
          <label>Labels <select name="label_ids" multiple></select></label>
          ` + planningFields + `
        </div>
      </details>
    </div>
    <footer>
      <p class="form-status" role="status"></p>
      <button type="submit" class="primary" data-icon="plus">Aufgabe speichern</button>
    </footer>
  </form>
</dialog>
` + calendarHTML + `
<section id="list-view" aria-label="Aufgabenliste"><ul id="list"></ul></section>
<section id="board" aria-label="Projektboard" hidden></section>
</main>` + editorHTML + `</div><script>
const el = id => document.getElementById(id), message = el('message');
const kinds = ['project','section','label','task'];
const activeForms = new WeakMap(), revisions = new WeakMap();
const taskWrites = new Map(), taskMessages = new Map();
const moveTargets = new Map(), moveMessages = new Map(), unlockAfterRefresh = new Map(); // Task ID -> last refresh started before its move answer (Infinity while pending).
let moveState = null, viewMode = 'today', appliedSnapshots = 0;
let tasks = [];
let projects = [], sections = [], labels = [], epoch = 0, refreshSequence = 0, noticeSequence = 0;
let workspaceAccount = '', loginBusy = false, logoutBusy = false, identityBusy = false, uncertainBusy = false;
let uncertainAccount = '', uncertainEmail = '';

async function api(path,method='GET',body) {
  const headers=body?{'Content-Type':'application/json'}:{};
  if(path.startsWith('/api/v1/workspace/') || (path==='/session' && method==='DELETE')) headers['X-Workspace-Account']=workspaceAccount;
  const r = await fetch(path,{method,headers,body:body?JSON.stringify(body):undefined,credentials:'same-origin'});
  if(!r.ok) {
    const error=new Error('Anfrage fehlgeschlagen ('+r.status+').'); error.status=r.status;
    try { error.code=(await r.json()).error; } catch(_) {}
    throw error;
  }
  if(r.status===204) return null;
  if(path==='/session' && method==='POST') {
    const expectedAccount=r.headers.get('X-Workspace-Account')||'';
    try {
      const identity=await r.json();
      if(!expectedAccount || identity.id!==expectedAccount) throw new Error('Anmeldung ohne eindeutige Konto-ID.');
      return identity;
    } catch(error) { error.expectedAccount=expectedAccount; throw error; }
  }
  return r.json();
}
function isAccountConflict(error) { return error.status===409 && error.code==='workspace account changed'; }
function holdPendingMove() {
  if(moveState && !moveState.answered) {
    unlockAfterRefresh.set(moveState.id,Infinity);
    moveMessages.set(moveState.id,'Zuordnung nicht abgeglichen; nach der Antwort Liste neu laden.');
  }
}
function freezeAccount(generation) {
  if(generation!==epoch) return;
  clearReminders();
  createDialog.close();
  suspendEditor();
  holdPendingMove();
  ++epoch; ++refreshSequence; ++noticeSequence;
  el('workspace').hidden=true; el('login').hidden=true; el('uncertain-login').hidden=true; el('identity-recovery').hidden=true; el('retry-logout').hidden=true;
  el('account-conflict').hidden=false;
  message.textContent='Das ursprüngliche Konto muss erneut bestätigt werden.';
}
function sessionRecovery(generation) {
  if(generation!==epoch) return;
  clearReminders();
  createDialog.close();
  suspendEditor();
  holdPendingMove();
  ++epoch; ++refreshSequence; ++noticeSequence;
  el('workspace').hidden=true; el('login').hidden=true; el('uncertain-login').hidden=true; el('account-conflict').hidden=true; el('retry-logout').hidden=true;
  el('identity-recovery').hidden=false;
  message.textContent='Sitzung nicht verfügbar. Identität erneut prüfen oder abmelden.';
}
function report(ticket,generation,text) {
  if(ticket===noticeSequence && generation===epoch) message.textContent=text;
}
function reportForm(form,token,ticket,generation,text) {
  if(activeForms.get(form)===token) {
    // A conflict or failed logout can hide, but must not erase, this draft's result.
    form.querySelector('.form-status').textContent=text;
    report(ticket,generation,text);
  }
}
function options(select,items,empty) {
  const selected = new Set(Array.from(select.selectedOptions, option=>option.value));
  const previous = select.value;
  select.replaceChildren();
  if(empty!==undefined) { const option=document.createElement('option'); option.value=''; option.textContent=empty; select.append(option); }
  for(const item of items) { const option=document.createElement('option'); option.value=item.id; option.textContent=item.name; select.append(option); }
  if(select.multiple) {
    for(const option of select.options) option.selected=selected.has(option.value);
  } else if(items.some(item=>item.id===previous) || (empty!==undefined && previous==='')) {
    select.value=previous;
  }
}
function updateSections() {
  options(el('task').elements.section_id,sections.filter(s=>s.project_id===el('task').elements.project_id.value),'Ohne Abschnitt');
}
function updateParent() {
  const form=el('task'), parent=tasks.find(t=>t.id===form.elements.parent_id.value);
  if(parent) form.elements.project_id.value=parent.project_id;
  updateSections();
  if(parent) form.elements.section_id.value=parent.section_id;
  form.elements.project_id.disabled=!!parent; form.elements.section_id.disabled=!!parent;
}
// Iterative traversal avoids a call-stack limit for otherwise unrestricted depth.
function orderedTasks() {
  const ids=new Set(tasks.map(t=>t.id)), children=new Map(), roots=[];
  for(const t of tasks) {
    if(!t.parent_id || !ids.has(t.parent_id)) roots.push(t);
    else { if(!children.has(t.parent_id)) children.set(t.parent_id,[]); children.get(t.parent_id).push(t); }
  }
  const result=[], seen=new Set();
  function walk(root) {
    const stack=[[root,0]];
    while(stack.length) {
      const [t,depth]=stack.pop(); if(seen.has(t.id)) continue; seen.add(t.id); result.push({t,depth});
      const cs=children.get(t.id)||[]; for(let i=cs.length-1;i>=0;i--) stack.push([cs[i],depth+1]);
    }
  }
  for(const t of roots) walk(t);
  for(const t of tasks) if(!seen.has(t.id)) walk(t); // Show corrupted external SQL data rather than loop or hide it.
  return result;
}
function taskRow(t,depth,effort) {
  const li=document.createElement('li'), info=document.createElement('span'), status=document.createElement('strong'), button=document.createElement('button'), feedback=document.createElement('p');
  li.dataset.taskId=t.id; li.dataset.depth=depth; li.style.marginLeft=Math.min(depth,8)+'rem';
  const p=projects.find(x=>x.id===t.project_id), s=sections.find(x=>x.id===t.section_id), parent=tasks.find(x=>x.id===t.parent_id);
  const names=t.label_ids.map(id=>labels.find(x=>x.id===id)?.name||'?').join(', ');
  info.className='task-info';
  info.textContent=(p?p.name:'Eingang')+(s?' / '+s.name:'')+': '+t.title+(t.parent_id?'\nUnteraufgabe von: '+(parent?parent.title:'Zuordnung prüfen'):'')+'\nPriorität: '+t.priority+(t.note?'\nNotiz: '+t.note:'')+(t.link?'\nLink: '+t.link:'')+(names?'\nLabels: '+names:'');
  const plan=document.createElement('span'), edit=document.createElement('button');
  plan.className='task-plan';
  plan.textContent=planningSummary(t,effort);
  edit.type='button'; edit.className='task-edit-plan'; edit.textContent='Bearbeiten';
  edit.disabled=!!moveState || taskWrites.has(t.id);
  edit.onclick=()=>openPlanEditor(t);
  info.onclick=edit.onclick;
  status.className='task-state'; status.textContent=t.completed?'Erledigt':'Offen';
  button.type='button'; button.className='task-complete'; button.textContent=t.completed?'Wieder öffnen':'Erledigen'; button.disabled=!!moveState || taskWrites.has(t.id);
  button.onclick=()=>setCompleted(t.id,!t.completed);
  feedback.className='task-status'; feedback.setAttribute('role','status'); feedback.textContent=taskMessages.get(t.id)||'';
  li.append(info,document.createElement('br'),status,document.createTextNode(' '),button,document.createTextNode(' '),edit,document.createElement('br'),plan,feedback);
  if(t.deadline && !t.completed) {
    const gap=document.createElement('span');
    gap.className='planning-gap'; gap.dataset.forTask=t.id; li.append(gap);
  }
  return li;
}
function moveForm(t) {
  const form=document.createElement('form'), label=document.createElement('label'), select=document.createElement('select'), button=document.createElement('button'), feedback=document.createElement('p');
  form.className='move-form'; select.name='section_id';
  options(select,sections.filter(s=>s.project_id===t.project_id),'Ohne Abschnitt');
  select.value=moveTargets.has(t.id)?moveTargets.get(t.id):t.section_id;
  if(select.selectedIndex<0) select.value=t.section_id;
  label.append(document.createTextNode('Zielabschnitt für '+t.title+' und alle Kinder '),select);
  const blocked=()=>!!moveState || taskWrites.size>0 || unlockAfterRefresh.has(t.id);
  select.disabled=blocked(); button.type='submit'; button.textContent='Gruppe verschieben';
  button.disabled=blocked() || select.value===t.section_id;
  select.onchange=()=>{ moveTargets.set(t.id,select.value); button.disabled=blocked() || select.value===t.section_id; };
  feedback.className='move-status'; feedback.setAttribute('role','status'); feedback.textContent=moveMessages.get(t.id)||'';
  form.append(label,button,feedback);
  form.onsubmit=e=>{ e.preventDefault(); if(!blocked()) moveGroup(t.id,select.value); };
  return form;
}
function switchView(mode) {
  if(mode==='board' && el('workspace-project').value==='*') {
    message.textContent='Für das Board bitte ein Projekt oder den Eingang wählen.'; return;
  }
  closeMobileNav();
  el('query').value=''; el('searchbar').hidden=true;
  if(mode!=='board') boardFilter='all';
  viewMode=mode; renderTasks();
  window.scrollTo(0,0);
}
function renderTasks() {
  const focused=document.activeElement.closest('[data-task-id]')?.dataset.taskId;
  const focusBoard=!!document.activeElement.closest('#board');
  const focusControl=document.activeElement.closest('.move-form')?'.move-form select':
    document.activeElement.closest('.task-edit-plan')?'.task-edit-plan':'.task-complete';
  const selection=el('workspace-project').value, ordered=orderedTasks();
  const effort=remainingEffort(ordered), dated=viewMode==='today' || viewMode==='upcoming';
  const today=localDay(new Date());
  el('list').replaceChildren(); el('board').replaceChildren();
  for(const {t,depth} of ordered) {
    if(dated ? matchesDayView(t,today,viewMode) : (selection==='*' || t.project_id===selection) && matchesQuery(t)) {
      el('list').append(taskRow(t,dated?0:depth,effort.get(t.id)));
    }
  }
  if(!el('list').childElementCount) {
    const empty=document.createElement('li');
    empty.className='empty-state';
    empty.textContent=el('query').value.trim()?'Keine passenden Aufgaben.':viewMode==='today'?'Für heute sind keine Aufgaben vorgemerkt.':viewMode==='upcoming'?'Für kommende Tage sind keine Aufgaben vorgemerkt.':'Hier gibt es noch keine Aufgaben.';
    el('list').append(empty);
  }
  const roots=[]; let group=null;
  for(const item of ordered) {
    if(item.depth===0) { group={root:item.t,children:[]}; roots.push(group); }
    else group.children.push(item);
  }
  const columns=[{id:'',name:selection===''?'Eingang':'Ohne Abschnitt'},...sections.filter(s=>s.project_id===selection)];
  if(viewMode==='board' && selection!=='*') {
    for(const [index,column] of columns.entries()) {
      const section=document.createElement('section'), cards=document.createElement('ul');
      section.className='board-column'; section.dataset.sectionId=column.id;
      section.style.setProperty('--dot',index?['var(--green)','var(--amber)','var(--rose)'][(index-1)%3]:'#879488');
      for(const {root,children} of roots) {
        if(root.project_id!==selection || root.section_id!==column.id) continue;
        if(boardFilter==='subtasks' && !children.length) continue;
        if(boardFilter==='overdue' && !overdue(root) && !children.some(item=>overdue(item.t))) continue;
        const card=taskRow(root,0,effort.get(root.id)); card.className='board-card';
        if(!root.parent_id && root.project_id) card.append(moveForm(root));
        compactCard(card,root,children);
        const sublist=document.createElement('ul');
        for(const {t,depth} of children) sublist.append(compactCard(taskRow(t,depth-1,effort.get(t.id)),t,[]));
        if(children.length) card.append(sublist);
        cards.append(card);
      }
      if(!cards.childElementCount && boardFilter!=='all') continue;
      section.append(columnHeader(column,cards.childElementCount),cards); el('board').append(section);
    }
  }
  renderNavigation(selection,roots,columns);
  dueCount=tasks.filter(overdue).length;
  updateGaps(ordered,effort);
  renderCalendar(ordered);
  renderReminders();
  el('list-view').hidden=viewMode==='board' || ['calendar','week'].includes(viewMode); el('board').hidden=viewMode!=='board';
  for(const mode of ['list','board','today','upcoming','calendar','week']) el('view-'+mode).setAttribute('aria-pressed',String(viewMode===mode));
  if(focused) {
    const container=focusBoard?el('board'):el('list');
    const row=Array.from(container.querySelectorAll('[data-task-id]')).find(li=>li.dataset.taskId===focused);
    if(row && !container.hidden) {
      const control=row.querySelector(focusControl);
      if(control && !control.disabled) control.focus({preventScroll:true});
      else { row.tabIndex=-1; row.focus({preventScroll:true}); }
    }
  }
}
async function moveGroup(id,target) {
  if(moveState || taskWrites.size || unlockAfterRefresh.has(id)) return;
  const root=tasks.find(t=>t.id===id);
  if(!root || root.parent_id || !root.project_id) return;
  const source={project_id:root.project_id,from_section_id:root.section_id,section_id:target};
  const token={id,answered:false}, generation=epoch, ticket=++noticeSequence, account=workspaceAccount, snapshot=appliedSnapshots;
  moveState=token; moveMessages.set(id,'Gruppe wird verschoben …'); renderTasks();
  function notify(text) {
    if(moveState!==token || generation!==epoch) return;
    moveMessages.set(id,text); report(ticket,generation,text);
    if(generation===epoch) renderTasks();
  }
  function acceptAnswer() {
    if(moveState!==token) return false;
    token.answered=true;
    if(generation===epoch) return true;
    // A recovery GET may already be restoring this same account. Let it
    // finish, but only a GET started after this answer can unlock the group.
    unlockAfterRefresh.set(id,refreshSequence);
    return false;
  }
  try {
    let result;
    try {
      result=await api('/api/v1/workspace/tasks/'+encodeURIComponent(id)+'/move','POST',source);
      if(!result || result.project_id!==source.project_id || result.section_id!==target || !Array.isArray(result.task_ids) || !result.task_ids.includes(id) || !result.task_ids.every(x=>typeof x==='string') || new Set(result.task_ids).size!==result.task_ids.length) throw new Error('Unklare Verschiebeantwort.');
    } catch(error) {
      if(!acceptAnswer()) return;
      if(isAccountConflict(error)) { notify('Nicht verschoben; Konto hat sich geändert.'); freezeAccount(generation); }
      else if(error.status===401) { notify('Nicht verschoben; Sitzung nicht verfügbar.'); sessionRecovery(generation); }
      else if([400,403,404,409,415].includes(error.status)) notify('Nicht verschoben (HTTP '+error.status+'). Liste und Zielzuordnung prüfen.');
      else {
        // No older in-flight snapshot may unlock an ambiguous move.
        unlockAfterRefresh.set(id,refreshSequence);
        notify('Verschiebestatus unklar. Erst die Liste aktualisieren; keine automatische Wiederholung.');
      }
      return;
    }
    if(!acceptAnswer()) return;
    ++refreshSequence;
    // A successful response may describe an older move than a snapshot already
    // applied while it was buffered. Never overwrite that newer local snapshot.
    if(snapshot===appliedSnapshots) {
      const ids=new Set(result.task_ids);
      for(const t of tasks) if(ids.has(t.id)) t.section_id=target;
      updateParent();
    } else unlockAfterRefresh.set(id,refreshSequence); // Applied later does not necessarily mean read later.
    moveTargets.delete(id); notify('Verschieben bestätigt.');
    try { await refresh(generation); }
    catch(error) {
      notify(unlockAfterRefresh.has(id)?'Verschieben bestätigt; Zuordnung nicht abgeglichen. Bitte Liste aktualisieren.':'Verschieben bestätigt; Liste konnte nicht aktualisiert werden.');
    }
  } finally {
    if(moveState===token) { moveState=null; if(workspaceAccount===account) renderTasks(); }
  }
}
function setCompleted(id,completed) {
  return patchTask(id,{completed});
}
async function patchTask(id,changes,form=null) {
  if(taskWrites.has(id) || moveState) return;
  const token={}, generation=epoch, ticket=++noticeSequence, account=workspaceAccount;
  taskWrites.set(id,token); taskMessages.set(id,'Speichern …'); renderTasks();
  function notify(text) {
    if(taskWrites.get(id)!==token) return;
    taskMessages.set(id,text); report(ticket,generation,text);
    if(form && generation===epoch) form.querySelector('.form-status').textContent=text;
    if(generation===epoch) renderTasks();
  }
  try {
    try { await api('/api/v1/workspace/tasks/'+encodeURIComponent(id),'PATCH',changes); }
    catch(error) {
      if(isAccountConflict(error)) { notify('Nicht gespeichert; Konto hat sich geändert.'); freezeAccount(generation); }
      else if(error.status===401) { notify('Nicht gespeichert; Sitzung nicht verfügbar.'); sessionRecovery(generation); }
      else if([400,403,404,409,415].includes(error.status)) notify('Nicht gespeichert (HTTP '+error.status+').');
      else notify('Speicherstatus unklar. Bitte die Liste aktualisieren; es wird nicht automatisch erneut gesendet.');
      return;
    }
    if(generation!==epoch) { notify('Gespeichert; Kontoansicht prüfen.'); return; }
    // Only a confirmed PATCH changes local state. Invalidate every snapshot
    // started before this acknowledgement so it cannot undo this known result.
    ++refreshSequence;
    const current=tasks.find(t=>t.id===id); if(current) Object.assign(current,changes);
    notify('Gespeichert.');
    try { await refresh(generation); }
    catch(error) { notify('Gespeichert; Liste konnte nicht aktualisiert werden.'); }
    return generation===epoch;
  } finally {
    if(taskWrites.get(id)===token) { taskWrites.delete(id); if(workspaceAccount===account) renderTasks(); }
  }
}
async function observedWorkspaceGet(path,generation) {
  try { return await api(path); }
  catch(error) {
    // Identity failures must be observed even if a different request has
    // already rejected the surrounding Promise.all.
    if(generation===epoch) {
      if(isAccountConflict(error)) freezeAccount(generation);
      else if(error.status===401) sessionRecovery(generation);
    }
    throw error;
  }
}
async function refresh(generation=epoch) {
  if(generation!==epoch) return false;
  const sequence=++refreshSequence;
  let result;
  try {
    result=await Promise.all([observedWorkspaceGet('/api/v1/workspace/projects',generation),observedWorkspaceGet('/api/v1/workspace/sections',generation),observedWorkspaceGet('/api/v1/workspace/labels',generation),observedWorkspaceGet('/api/v1/workspace/tasks',generation),observedWorkspaceGet('/api/v1/workspace/blocks',generation)]);
  } catch(error) {
    if(generation!==epoch) return false;
    if(isAccountConflict(error)) { freezeAccount(generation); return false; }
    if(error.status===401) { sessionRecovery(generation); return false; }
    if(sequence!==refreshSequence) return false;
    throw error;
  }
  if(generation!==epoch || sequence!==refreshSequence) return false;
  const [ps,ss,ls,ts,bs]=result; blocks=bs;
  projects=ps; sections=ss; labels=ls; tasks=ts; ++appliedSnapshots;
  for(const [id,lastBeforeAnswer] of unlockAfterRefresh) {
    if(sequence<=lastBeforeAnswer) continue;
    moveMessages.set(id,'Liste neu geladen. Zielzuordnung prüfen, bevor du erneut verschiebst.');
    unlockAfterRefresh.delete(id);
  }
  options(el('workspace-project'),[{id:'*',name:'Alle Aufgaben'},{id:'',name:'Eingang'},...projects]);
  options(el('section').elements.project_id,projects);
  options(el('task').elements.project_id,projects,'Eingang');
  options(el('task').elements.parent_id,orderedTasks().map(({t,depth})=>({id:t.id,name:'— '.repeat(Math.min(depth,8))+t.title+(t.completed?' (erledigt)':'')})),'Keine – Hauptaufgabe');
  updateParent(); updateCreationTitle(); options(el('task').elements.label_ids,labels); renderTasks();
  return true;
}
async function loggedIn(generation=epoch) {
  const identity=await api('/api/v1/me');
  if(generation!==epoch) return;
  if(workspaceAccount && workspaceAccount!==identity.id) { freezeAccount(generation); return; }
  registration.close();
  el('registration-success').textContent='';
  workspaceAccount=identity.id;
  loadReminderSettings();
  el('user-name').textContent=identity.email.split('@')[0];
  el('avatar').textContent=identity.email.charAt(0).toUpperCase();
  el('login').hidden=true; el('identity-recovery').hidden=false;
  try {
    const applied=await refresh(generation);
    if(generation!==epoch || !applied) return;
    el('identity-recovery').hidden=true; el('account-conflict').hidden=true; el('workspace').hidden=false; renderReminders(); resumeEditor();
  } catch(error) {
    if(generation===epoch) message.textContent='Angemeldet; Liste konnte nicht geladen werden. Bitte Identität erneut prüfen oder abmelden.';
  }
}
function clearPrivate() {
  expandedCards.clear(); boardFilter='all';
  el('projects').replaceChildren(); el('query').value=''; el('searchbar').hidden=true;
  for(const id of ['user-name','avatar','page-name','summary']) el(id).textContent='';
  for(const details of document.querySelectorAll('details.creation,details.advanced')) details.open=false;
  clearReminders();
  createDialog.close();
  creationDraft=false;
  el('create-heading').textContent='Aufgabe hinzufügen';
  closeMobileNav();
  clearCalendar();
  closePlanEditor();
  projects=[]; sections=[]; labels=[]; tasks=[]; taskWrites.clear(); taskMessages.clear(); moveState=null;
  moveTargets.clear(); moveMessages.clear(); unlockAfterRefresh.clear(); viewMode='today';
  el('list').replaceChildren(); el('board').replaceChildren();
  options(el('workspace-project'),[{id:'*',name:'Alle Aufgaben'}]); el('workspace-project').value='*';
  el('list-view').hidden=false; el('board').hidden=true;
  for(const mode of ['list','board','today','upcoming','calendar','week']) el('view-'+mode).setAttribute('aria-pressed',String(mode==='today'));
  el('task').elements.project_id.disabled=false; el('task').elements.section_id.disabled=false;
  for(const kind of kinds) {
    const form=el(kind); activeForms.delete(form); revisions.set(form,(revisions.get(form)||0)+1);
    form.querySelector('button').disabled=false; form.querySelector('.form-status').textContent=''; form.reset();
    for(const select of form.querySelectorAll('select')) if(select.name!=='priority') select.replaceChildren();
  }
  updateDeadlineFields(el('task'));
  el('workspace').hidden=true;
}
el('login').onsubmit=async e=>{
  e.preventDefault();
  if(loginBusy || logoutBusy) return;
  loginBusy=true;
  el('registration-success').textContent='';
  const form=e.target, button=form.querySelector('[type=submit]');
  button.disabled=el('open-registration').disabled=true;
  const generation=++epoch, ticket=++noticeSequence, credentials=Object.fromEntries(new FormData(form));
  let confirmed=false;
  try {
    const identity=await api('/session','POST',credentials);
    if(generation!==epoch) return;
    workspaceAccount=identity.id; confirmed=true; form.reset();
    el('login').hidden=true; el('identity-recovery').hidden=false; report(ticket,generation,'');
  } catch(error) {
    if(generation!==epoch) return;
    if([400,401,415].includes(error.status)) report(ticket,generation,error.message);
    else {
      uncertainAccount=error.expectedAccount||''; uncertainEmail=credentials.email.trim().toLowerCase();
      form.elements.password.value=''; el('login').hidden=true; el('uncertain-login').hidden=false;
      report(ticket,generation,'Anmeldeantwort unklar. Sitzung für das angegebene Konto prüfen.');
    }
  } finally { loginBusy=false; button.disabled=el('open-registration').disabled=false; }
  if(!confirmed || generation!==epoch) return;
  try { await loggedIn(generation); }
  catch(error) { report(ticket,generation,'Sitzung möglicherweise aktiv; Identität erneut prüfen oder abmelden.'); }
};
async function checkUncertainLogin() {
  if(uncertainBusy || loginBusy || logoutBusy) return;
  uncertainBusy=true; const generation=epoch;
  try {
    const identity=await api('/api/v1/me');
    if(generation!==epoch) return;
    if((uncertainAccount && identity.id!==uncertainAccount) || identity.email!==uncertainEmail) {
      message.textContent='Keine Sitzung für das angegebene Konto. Bitte erneut prüfen oder zur Anmeldung zurückkehren.'; return;
    }
    workspaceAccount=identity.id; uncertainAccount=''; uncertainEmail='';
    el('uncertain-login').hidden=true; el('identity-recovery').hidden=false; message.textContent='';
    try { await loggedIn(generation); }
    catch(error) { if(generation===epoch) message.textContent='Sitzung möglicherweise aktiv; Identität erneut prüfen oder abmelden.'; }
  } catch(error) { if(generation===epoch) message.textContent='Keine passende Sitzung verfügbar. Bitte erneut prüfen oder zur Anmeldung zurückkehren.'; }
  finally { uncertainBusy=false; }
}
function backToLogin() {
  ++epoch; ++noticeSequence; uncertainAccount=''; uncertainEmail='';
  el('uncertain-login').hidden=true; el('login').hidden=false; message.textContent='';
}
async function logout() {
  if(logoutBusy || loginBusy) return;
  clearReminders();
  logoutBusy=true; const generation=++epoch, ticket=++noticeSequence;
  el('workspace').hidden=true; el('identity-recovery').hidden=true; el('login').hidden=true; el('retry-logout').hidden=true; message.textContent='';
  try {
    await api('/session','DELETE');
    if(generation===epoch) { clearPrivate(); workspaceAccount=''; el('login').hidden=false; }
  } catch(error) {
    if(isAccountConflict(error)) freezeAccount(generation);
    else { report(ticket,generation,'Abmeldung fehlgeschlagen; die Sitzung kann noch aktiv sein. Bitte erneut versuchen.'); if(generation===epoch) el('retry-logout').hidden=false; }
  } finally { logoutBusy=false; }
}
async function retryIdentity() {
  if(identityBusy || logoutBusy || loginBusy) return;
  identityBusy=true; const generation=epoch;
  try { await loggedIn(generation); }
  catch(error) { if(generation===epoch) message.textContent='Identität nicht verfügbar. Bitte erneut prüfen oder abmelden.'; }
  finally { identityBusy=false; }
}
async function retryAccount() {
  if(identityBusy || logoutBusy || loginBusy) return;
  identityBusy=true; const generation=epoch;
  try {
    const identity=await api('/api/v1/me');
    if(generation!==epoch) return;
    if(identity.id!==workspaceAccount) { message.textContent='Weiterhin ein anderes Konto angemeldet.'; return; }
    const applied=await refresh(generation);
    if(generation===epoch && applied) { el('account-conflict').hidden=true; el('workspace').hidden=false; renderReminders(); resumeEditor(); message.textContent='Ursprüngliches Konto bestätigt.'; }
  } catch(error) { if(generation===epoch) message.textContent='Ursprüngliches Konto nicht verfügbar. Bitte im anderen Tab anmelden und erneut prüfen.'; }
  finally { identityBusy=false; }
}
async function reloadList() {
  const generation=epoch, ticket=++noticeSequence;
  try { if(await refresh(generation)) report(ticket,generation,'Liste aktualisiert.'); }
  catch(error) { report(ticket,generation,'Liste konnte nicht aktualisiert werden.'); }
}
el('logout').onclick=logout; el('logout-recovery').onclick=logout; el('retry-logout').onclick=logout;
el('retry-identity').onclick=retryIdentity; el('retry-account').onclick=retryAccount; el('reload-list').onclick=reloadList;
el('check-uncertain').onclick=checkUncertainLogin; el('back-to-login').onclick=backToLogin;
el('task').elements.project_id.onchange=updateSections;
el('task').elements.parent_id.onchange=updateParent;
el('view-list').onclick=()=>switchView('list'); el('view-board').onclick=()=>switchView('board');
el('view-today').onclick=()=>switchView('today');
el('view-upcoming').onclick=()=>switchView('upcoming');
el('workspace-project').onchange=()=>{
  boardFilter='all';
  switchView(viewMode==='board' && projectPicker.value!=='*'?'board':'list');
};
` + planningRules + planningScript + calendarScript + navigation + editorScript + reminderScript + registrationScript + `
for(const kind of kinds) {
  const form=el(kind);
  const changed=()=>revisions.set(form,(revisions.get(form)||0)+1);
  form.addEventListener('input',changed); form.addEventListener('change',changed);
  form.onsubmit=async e=>{
    e.preventDefault();
    if(activeForms.has(form)) return;
    const token={}, generation=epoch, ticket=++noticeSequence, revision=revisions.get(form)||0;
    activeForms.set(form,token); const button=form.querySelector('button'); button.disabled=true;
    const data=new FormData(form), body=Object.fromEntries(data);
    if(kind==='task') {
      body.priority=Number(body.priority); body.label_ids=data.getAll('label_ids');
      for(const name of planningControls) delete body[name];
      Object.assign(body,planningValues(form));
    }
    try {
      try { await api('/api/v1/workspace/'+kind+'s','POST',body); }
      catch(error) {
        if(isAccountConflict(error)) { reportForm(form,token,ticket,generation,'Nicht gespeichert; Konto hat sich geändert.'); freezeAccount(generation); }
        else if(error.status===401) { reportForm(form,token,ticket,generation,'Nicht gespeichert; Sitzung nicht verfügbar.'); sessionRecovery(generation); }
        else if([400,403,404,409,415].includes(error.status)) reportForm(form,token,ticket,generation,'Nicht gespeichert (HTTP '+error.status+').');
        else reportForm(form,token,ticket,generation,'Speicherstatus unklar. Bitte die Liste prüfen, bevor du erneut speicherst.');
        return;
      }
      if(generation!==epoch || activeForms.get(form)!==token) {
        reportForm(form,token,ticket,generation,'Gespeichert; Kontoansicht prüfen, bevor du erneut speicherst.');
        return;
      }
      if((revisions.get(form)||0)===revision) {
        if(kind==='task') finishCreation();
        else form.elements.name.value='';
      }
      reportForm(form,token,ticket,generation,'Gespeichert.');
      try { await refresh(generation); }
      catch(error) { reportForm(form,token,ticket,generation,'Gespeichert; Liste konnte nicht aktualisiert werden.'); }
    } finally {
      if(activeForms.get(form)===token) { activeForms.delete(form); button.disabled=false; }
    }
  };
}
loggedIn().catch(()=>{});
</script></body></html>`
