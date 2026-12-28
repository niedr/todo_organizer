package accounts

import (
	_ "embed"
	"net/http"
)

//go:embed planning.js
var planningRules string

// This is a local development UI, not the offline-capable production PWA.
func serveWorkspace(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	_, _ = w.Write([]byte(workspaceHTML))
}

var workspaceHTML = `<!doctype html>
<html lang="de"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Aufgaben – lokaler Entwicklungsstand</title>
<style>
:root{font-family:"Inter",system-ui,sans-serif;color:#20263a;background:#f5f6fa;font-size:15px}*{box-sizing:border-box}body{margin:0}body>h1{margin:0;padding:23px 5%;background:#fff;border-bottom:1px solid #e8eaf1;color:#343b8c;font-size:1.35rem;letter-spacing:-.04em}body>p:not(#message){display:none}#message{position:relative;max-width:1100px;margin:0 auto;color:#a33945}#message:empty{display:none}[hidden]{display:none!important}button,input,select,textarea{font:inherit}button{cursor:pointer;border:1px solid #e0e3ef;background:#fff;color:#39415e;border-radius:10px;padding:.65rem .9rem;font-weight:600;min-height:42px}button:hover{border-color:#9b9ee0;color:#4b4db2}button:disabled{opacity:.5;cursor:default}button:focus-visible,input:focus-visible,select:focus-visible,textarea:focus-visible,summary:focus-visible{outline:3px solid #b4b6f2;outline-offset:2px}input,select,textarea{border:1px solid #dfe3ed;background:#fff;border-radius:9px;padding:.7rem;max-width:100%;color:#293048}label{display:block;font-size:.85rem;font-weight:600;color:#646e85;margin:.85rem 0}label input,label select,label textarea{display:block;width:100%;margin-top:.4rem}fieldset{border:0;padding:0;margin:0}form h2{margin:0 0 1rem;font-size:1.08rem;color:#242a44}form{background:#fff;border:1px solid #e7e9f1;border-radius:16px;padding:1.2rem;margin:1rem 0}form button[type=submit],#task>button,#new-block{background:#585bd1;border-color:#585bd1;color:white}#login{max-width:410px;margin:12vh auto;padding:2rem;box-shadow:0 18px 55px #30365b10}#workspace{max-width:1200px;margin:0 auto;padding:28px 24px 80px;display:flex;flex-direction:column}#logout,#reload-list{align-self:flex-end}#logout{position:absolute;top:14px;right:5%}#reload-list{margin-bottom:12px}#workspace>h2{order:-5;margin:0;font-size:2rem;letter-spacing:-.04em}#workspace>.view-controls{order:-4;display:flex;flex-wrap:wrap;align-items:end;gap:8px;border-bottom:1px solid #e3e6ef;padding:18px 0;margin-bottom:12px}.view-controls label{margin:0 auto 0 0;min-width:170px}.view-controls button{border-color:transparent;background:transparent}.view-controls button[aria-pressed=true]{background:#e7e7fc;color:#494bb2}.creation{order:4;margin-top:10px}.creation>summary{cursor:pointer;list-style:none;background:#fff;border:1px solid #e6e9f2;border-radius:13px;padding:15px 18px;font-weight:650;color:#434a6c}.creation>summary::before{content:"＋";color:#5c5fd3;margin-right:10px}.creation form{margin:8px 0}#task .advanced{border-top:1px solid #eceef4;margin:1rem 0;padding-top:1rem}#task .advanced summary{cursor:pointer;color:#5b60b6;font-weight:600}#plan-editor{order:1}#calendar{order:-2;background:#fff;border:1px solid #e9ebf2;border-radius:18px;padding:20px 24px;margin:12px 0}#calendar h2{margin:0;font-size:1.2rem}#calendar-zone{color:#8b92a3;font-size:.8rem}#day-blocks{list-style:none;padding:0}#day-blocks>li{border-left:3px solid #777ae0;background:#f7f7ff;border-radius:8px;padding:12px;margin:10px 0}#day-blocks summary{cursor:pointer;font-weight:650}#day-blocks button{margin:8px 6px 0 0;min-height:36px;padding:.4rem .7rem}#list-view,#board{order:0}#list{padding:0;list-style:none}#list>li,.board-card{white-space:pre-wrap;background:#fff;border:1px solid #e9ebf2;border-radius:14px;padding:18px;margin:10px 0;box-shadow:0 3px 12px #23284708}.task-info{line-height:1.65;color:#333a52}.task-state{display:inline-block;background:#eef8f2;color:#34885c;border-radius:30px;padding:3px 9px;font-size:.75rem;margin:8px 4px 8px 0}.task-plan{color:#788197;font-size:.83rem;line-height:1.7}.task-status,.form-status{font-size:.85rem;color:#626c86;margin:.4rem 0}.task-status:empty,.form-status:empty{display:none}.task-complete,.task-edit-plan{min-height:34px;padding:.35rem .65rem;font-size:.8rem}.task-complete{color:#5357bc}#board{display:flex;gap:16px;overflow-x:auto;padding:12px 0}.board-column{min-width:260px;max-width:320px;flex:1;background:#eef0f7;border-radius:16px;padding:14px}.board-column h3{font-size:.9rem;margin:4px}.board-column ul{padding-left:0;list-style:none}.board-card{box-shadow:none}.move-form{padding:.6rem;margin:.5rem 0}.board-column .board-card li{margin:8px 0}#workspace>p{display:none}@media(max-width:650px){#workspace{padding:22px 16px 70px}.view-controls{gap:4px!important}.view-controls label{width:100%;margin-bottom:8px}.view-controls button{font-size:.82rem;padding:.55rem}#list>li{margin-left:0!important}#calendar{padding:18px}#logout{top:13px;right:16px}#login{margin:8vh 16px}}

.task-creation{order:-3;margin:0 0 12px}.task-creation>summary{background:#585bd1;color:#fff;border-color:#585bd1;width:max-content;padding:12px 18px}.task-creation>summary::before{color:#fff}.creation:not(.task-creation){margin-top:8px}.empty-state{color:#788197;text-align:center;padding:2rem!important}.task-info{font-weight:550}.task-plan{display:inline-block;margin-top:8px}#reload-list{font-size:.8rem;border:0;background:transparent;margin-bottom:-36px;z-index:1}#list>li{overflow-wrap:anywhere}@media(max-width:650px){#reload-list{margin:0 0 6px} .task-creation>summary{width:100%} #list>li[data-depth="1"]{margin-left:12px!important}#list>li[data-depth]:not([data-depth="0"]){border-left:3px solid #c3c6ef}}
.planning-gap{display:block;color:#95560a;font-size:.86rem;font-weight:600;margin-top:.4rem}.planning-gap:empty{display:none}
#replan{border-top:1px solid #e3e6ef;margin:1rem 0}#unresolved article{padding:.8rem;background:#fff7e8;border-radius:10px;margin-bottom:.6rem}#unresolved button,#week-list button{font-size:.84rem;margin:.25rem;padding:.4rem .65rem}
#week-total{font-weight:650;color:#4144a0;background:#f0f1ff;padding:1rem;border-radius:12px}
#week-list{padding:0;list-style:none}#week-list li{display:flex;align-items:center;justify-content:space-between;gap:.5rem;flex-wrap:wrap;border-bottom:1px solid #e8eaf1;padding:.75rem 0;overflow-wrap:anywhere}
</style></head>
<body><h1>Aufgaben</h1><p>Lokaler Entwicklungsstand – noch nicht offlinefähig.</p><p id="message" role="status"></p><button id="retry-logout" hidden>Abmeldung erneut versuchen</button>
<section id="uncertain-login" hidden><p>Die Anmeldeantwort ist unklar. Prüfe ausdrücklich, ob eine Sitzung für das angegebene Konto besteht; es wird nicht erneut angemeldet oder abgemeldet.</p><button id="check-uncertain">Sitzung prüfen</button><button id="back-to-login">Zur Anmeldung</button></section>
<section id="identity-recovery" hidden><p>Die Sitzung konnte nicht bestätigt werden. Identität erneut prüfen oder abmelden.</p><button id="retry-identity">Identität erneut prüfen</button><button id="logout-recovery">Abmelden</button></section>
<section id="account-conflict" hidden><p>Das Konto hat sich in einem anderen Tab geändert. Der alte Entwurf bleibt in diesem Tab ausgeblendet und wird nicht gesendet. Bitte im anderen Tab wieder das ursprüngliche Konto anmelden und hier erneut prüfen; beim Neuladen geht der Entwurf verloren.</p><button id="retry-account">Ursprüngliches Konto erneut prüfen</button></section>
<form id="login" method="post" action="/session"><h2>Anmelden</h2><label>E-Mail <input name="email" type="email" required autocomplete="username"></label><label>Passwort <input name="password" type="password" required autocomplete="current-password"></label><button>Anmelden</button></form>
<main id="workspace" hidden><button id="logout">Abmelden</button> <button id="reload-list">Liste aktualisieren</button>
<details class="creation"><summary>Projekt anlegen</summary><form id="project"><h2>Projekt anlegen</h2><label>Name <input name="name" required maxlength="500"></label><button>Projekt speichern</button><p class="form-status" role="status"></p></form></details>
<details class="creation"><summary>Abschnitt anlegen</summary><form id="section"><h2>Abschnitt anlegen</h2><label>Projekt <select name="project_id" required></select></label><label>Name <input name="name" required maxlength="500"></label><button>Abschnitt speichern</button><p class="form-status" role="status"></p></form></details>
<details class="creation"><summary>Label anlegen</summary><form id="label"><h2>Label anlegen</h2><label>Name <input name="name" required maxlength="500"></label><button>Label speichern</button><p class="form-status" role="status"></p></form></details>
<details class="creation task-creation"><summary>Aufgabe hinzufügen</summary><form id="task"><h2>Aufgabe anlegen</h2><label>Titel <input name="title" required maxlength="500" placeholder="Was steht an?"></label><details class="advanced"><summary>Weitere Details</summary><label>Übergeordnete Aufgabe <select name="parent_id"></select></label><p>Unteraufgaben übernehmen Projekt und Abschnitt. Jede Aufgabe wird unabhängig manuell erledigt.</p><label>Projekt oder Eingang <select name="project_id"></select></label><label>Abschnitt <select name="section_id"></select></label><label>Notiz <textarea name="note" maxlength="8000"></textarea></label><label>Link (http/https) <input name="link" type="url" maxlength="2000"></label><label>Priorität <select name="priority"><option value="0">Keine</option><option value="1">Niedrig</option><option value="2">Mittel</option><option value="3">Hoch</option></select></label><label>Labels <select name="label_ids" multiple></select></label>` + planningFields + `</details><button>Aufgabe speichern</button><p class="form-status" role="status"></p></form></details>
<form id="plan-editor" method="post" hidden><h2 id="plan-heading">Planung bearbeiten</h2><fieldset>` + planningFields + `<button type="submit">Planung speichern</button> <button id="cancel-plan" type="button">Schließen</button></fieldset><p class="form-status" role="status"></p></form><h2>Aufgaben</h2><nav class="view-controls" aria-label="Aufgabenansicht"><label>Projektansicht <select id="workspace-project"><option value="*">Alle Aufgaben</option></select></label><button id="view-list" type="button" aria-pressed="false">Liste</button> <button id="view-board" type="button" aria-pressed="false">Board</button> <button id="view-today" type="button" aria-pressed="true">Heute</button> <button id="view-upcoming" type="button" aria-pressed="false">Kommende Tage</button> <button id="view-calendar" type="button" aria-pressed="false">Kalender</button> <button type="button" id="view-week" aria-pressed="false">Woche</button></nav>` + calendarHTML + `<p>Im Projektboard verschiebt das Abschnittsmenü eine Hauptaufgabe mit allen Kindern gemeinsam. Einzelne Kinder bleiben unabhängig erledigbar.</p><section id="list-view" aria-label="Aufgabenliste"><ul id="list"></ul></section><section id="board" aria-label="Projektboard" hidden></section></main><script>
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
  holdPendingMove();
  ++epoch; ++refreshSequence; ++noticeSequence;
  el('workspace').hidden=true; el('login').hidden=true; el('uncertain-login').hidden=true; el('identity-recovery').hidden=true; el('retry-logout').hidden=true;
  el('account-conflict').hidden=false;
  message.textContent='Das ursprüngliche Konto muss erneut bestätigt werden.';
}
function sessionRecovery(generation) {
  if(generation!==epoch) return;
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
  edit.type='button'; edit.className='task-edit-plan'; edit.textContent='Planung bearbeiten';
  edit.disabled=!!moveState || taskWrites.has(t.id);
  edit.onclick=()=>openPlanEditor(t);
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
  viewMode=mode; renderTasks();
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
    if(dated ? matchesDayView(t,today,viewMode) : selection==='*' || t.project_id===selection) {
      el('list').append(taskRow(t,dated?0:depth,effort.get(t.id)));
    }
  }
  if(!el('list').childElementCount) {
    const empty=document.createElement('li');
    empty.className='empty-state';
    empty.textContent=viewMode==='today'?'Für heute sind keine Aufgaben vorgemerkt.':viewMode==='upcoming'?'Für kommende Tage sind keine Aufgaben vorgemerkt.':'Hier gibt es noch keine Aufgaben.';
    el('list').append(empty);
  }
  const roots=[]; let group=null;
  for(const item of ordered) {
    if(item.depth===0) { group={root:item.t,children:[]}; roots.push(group); }
    else group.children.push(item);
  }
  if(selection!=='*') {
    const columns=[{id:'',name:selection===''?'Eingang':'Ohne Abschnitt'},...sections.filter(s=>s.project_id===selection)];
    for(const column of columns) {
      const section=document.createElement('section'), heading=document.createElement('h3'), cards=document.createElement('ul');
      section.className='board-column'; section.dataset.sectionId=column.id; heading.textContent=column.name;
      for(const {root,children} of roots) {
        if(root.project_id!==selection || root.section_id!==column.id) continue;
        const card=taskRow(root,0,effort.get(root.id)); card.className='board-card';
        if(!root.parent_id && root.project_id) card.append(moveForm(root));
        const sublist=document.createElement('ul');
        for(const {t,depth} of children) sublist.append(taskRow(t,depth-1,effort.get(t.id)));
        if(children.length) card.append(sublist);
        cards.append(card);
      }
      section.append(heading,cards); el('board').append(section);
    }
  }
  updateGaps(ordered,effort);
  renderCalendar(ordered);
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
  updateParent(); options(el('task').elements.label_ids,labels); renderTasks();
  return true;
}
async function loggedIn(generation=epoch) {
  const identity=await api('/api/v1/me');
  if(generation!==epoch) return;
  if(workspaceAccount && workspaceAccount!==identity.id) { freezeAccount(generation); return; }
  workspaceAccount=identity.id;
  el('login').hidden=true; el('identity-recovery').hidden=false;
  try {
    const applied=await refresh(generation);
    if(generation!==epoch || !applied) return;
    el('identity-recovery').hidden=true; el('account-conflict').hidden=true; el('workspace').hidden=false;
  } catch(error) {
    if(generation===epoch) message.textContent='Angemeldet; Liste konnte nicht geladen werden. Bitte Identität erneut prüfen oder abmelden.';
  }
}
function clearPrivate() {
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
  el('workspace').hidden=true;
}
el('login').onsubmit=async e=>{
  e.preventDefault();
  if(loginBusy || logoutBusy) return;
  loginBusy=true; const form=e.target, button=form.querySelector('button'); button.disabled=true;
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
  } finally { loginBusy=false; button.disabled=false; }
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
    if(generation===epoch && applied) { el('account-conflict').hidden=true; el('workspace').hidden=false; message.textContent='Ursprüngliches Konto bestätigt.'; }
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
  if((viewMode==='board' && el('workspace-project').value==='*') || viewMode==='today' || viewMode==='upcoming' || ['calendar','week'].includes(viewMode)) viewMode='list';
  renderTasks();
};
` + planningRules + planningScript + calendarScript + `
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
        form.elements[kind==='task'?'title':'name'].value='';
        if(kind==='task') { form.elements.note.value=''; form.elements.link.value=''; clearPlanningFields(form); }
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
