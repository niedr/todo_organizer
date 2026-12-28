package accounts

import "net/http"

// This is a local development UI, not the offline-capable production PWA.
func serveWorkspace(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	_, _ = w.Write([]byte(workspaceHTML))
}

const workspaceHTML = `<!doctype html>
<html lang="de"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Aufgaben – lokaler Entwicklungsstand</title>
<style>body{font:1rem system-ui;max-width:55rem;margin:2rem auto;padding:0 1rem}form{margin:1rem 0;padding:1rem;border:1px solid #aaa}label{display:block;margin:.5rem 0}input,select,textarea,button{font:inherit;max-width:100%}#message{color:#a21}li{white-space:pre-wrap;margin:.5rem 0}</style></head>
<body><h1>Aufgaben</h1><p>Lokaler Entwicklungsstand – noch nicht offlinefähig.</p><p id="message" role="status"></p><button id="retry-logout" hidden>Abmeldung erneut versuchen</button>
<section id="uncertain-login" hidden><p>Die Anmeldeantwort ist unklar. Prüfe ausdrücklich, ob eine Sitzung für das angegebene Konto besteht; es wird nicht erneut angemeldet oder abgemeldet.</p><button id="check-uncertain">Sitzung prüfen</button><button id="back-to-login">Zur Anmeldung</button></section>
<section id="identity-recovery" hidden><p>Die Sitzung konnte nicht bestätigt werden. Identität erneut prüfen oder abmelden.</p><button id="retry-identity">Identität erneut prüfen</button><button id="logout-recovery">Abmelden</button></section>
<section id="account-conflict" hidden><p>Das Konto hat sich in einem anderen Tab geändert. Der alte Entwurf bleibt in diesem Tab ausgeblendet und wird nicht gesendet. Bitte im anderen Tab wieder das ursprüngliche Konto anmelden und hier erneut prüfen; beim Neuladen geht der Entwurf verloren.</p><button id="retry-account">Ursprüngliches Konto erneut prüfen</button></section>
<form id="login" method="post" action="/session"><h2>Anmelden</h2><label>E-Mail <input name="email" type="email" required autocomplete="username"></label><label>Passwort <input name="password" type="password" required autocomplete="current-password"></label><button>Anmelden</button></form>
<main id="workspace" hidden><button id="logout">Abmelden</button> <button id="reload-list">Liste aktualisieren</button>
<form id="project"><h2>Projekt anlegen</h2><label>Name <input name="name" required maxlength="500"></label><button>Projekt speichern</button><p class="form-status" role="status"></p></form>
<form id="section"><h2>Abschnitt anlegen</h2><label>Projekt <select name="project_id" required></select></label><label>Name <input name="name" required maxlength="500"></label><button>Abschnitt speichern</button><p class="form-status" role="status"></p></form>
<form id="label"><h2>Label anlegen</h2><label>Name <input name="name" required maxlength="500"></label><button>Label speichern</button><p class="form-status" role="status"></p></form>
<form id="task"><h2>Aufgabe anlegen</h2><label>Übergeordnete Aufgabe <select name="parent_id"></select></label><p>Unteraufgaben übernehmen Projekt und Abschnitt. Jede Aufgabe wird unabhängig manuell erledigt.</p><label>Projekt oder Eingang <select name="project_id"></select></label><label>Abschnitt <select name="section_id"></select></label><label>Titel <input name="title" required maxlength="500"></label><label>Notiz <textarea name="note" maxlength="8000"></textarea></label><label>Link (http/https) <input name="link" type="url" maxlength="2000"></label><label>Priorität <select name="priority"><option value="0">Keine</option><option value="1">Niedrig</option><option value="2">Mittel</option><option value="3">Hoch</option></select></label><label>Labels <select name="label_ids" multiple></select></label><button>Aufgabe speichern</button><p class="form-status" role="status"></p></form>
<h2>Aufgaben</h2><ul id="list"></ul></main><script>
const el = id => document.getElementById(id), message = el('message');
const kinds = ['project','section','label','task'];
const activeForms = new WeakMap(), revisions = new WeakMap();
const taskWrites = new Map(), taskMessages = new Map();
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
function freezeAccount(generation) {
  if(generation!==epoch) return;
  ++epoch; ++refreshSequence; ++noticeSequence;
  el('workspace').hidden=true; el('login').hidden=true; el('uncertain-login').hidden=true; el('identity-recovery').hidden=true; el('retry-logout').hidden=true;
  el('account-conflict').hidden=false;
  message.textContent='Das ursprüngliche Konto muss erneut bestätigt werden.';
}
function sessionRecovery(generation) {
  if(generation!==epoch) return;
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
function renderTasks() {
  const focused=document.activeElement.closest('#list li')?.dataset.taskId;
  el('list').replaceChildren();
  for(const {t,depth} of orderedTasks()) {
    const li=document.createElement('li'), info=document.createElement('span'), status=document.createElement('strong'), button=document.createElement('button'), feedback=document.createElement('p');
    li.dataset.taskId=t.id; li.dataset.depth=depth; li.style.marginLeft=Math.min(depth,8)+'rem';
    const p=projects.find(x=>x.id===t.project_id), s=sections.find(x=>x.id===t.section_id), parent=tasks.find(x=>x.id===t.parent_id);
    const names=t.label_ids.map(id=>labels.find(x=>x.id===id)?.name||'?').join(', ');
    info.textContent=(p?p.name:'Eingang')+(s?' / '+s.name:'')+': '+t.title+(t.parent_id?'\nUnteraufgabe von: '+(parent?parent.title:'Zuordnung prüfen'):'')+'\nPriorität: '+t.priority+(t.note?'\nNotiz: '+t.note:'')+(t.link?'\nLink: '+t.link:'')+(names?'\nLabels: '+names:'');
    status.className='task-state'; status.textContent=t.completed?'Erledigt':'Offen';
    button.type='button'; button.textContent=t.completed?'Wieder öffnen':'Erledigen'; button.disabled=taskWrites.has(t.id);
    button.onclick=()=>setCompleted(t.id,!t.completed);
    feedback.className='task-status'; feedback.setAttribute('role','status'); feedback.textContent=taskMessages.get(t.id)||'';
    li.append(info,document.createElement('br'),status,document.createTextNode(' '),button,feedback); el('list').append(li);
    if(focused===t.id) {
      if(button.disabled) { li.tabIndex=-1; li.focus({preventScroll:true}); }
      else button.focus({preventScroll:true});
    }
  }
}
async function setCompleted(id,completed) {
  if(taskWrites.has(id)) return;
  const token={}, generation=epoch, ticket=++noticeSequence, account=workspaceAccount;
  taskWrites.set(id,token); taskMessages.set(id,'Speichern …'); renderTasks();
  function notify(text) {
    if(taskWrites.get(id)!==token) return;
    taskMessages.set(id,text); report(ticket,generation,text);
    if(generation===epoch) renderTasks();
  }
  try {
    try { await api('/api/v1/workspace/tasks/'+encodeURIComponent(id),'PATCH',{completed}); }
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
    const current=tasks.find(t=>t.id===id); if(current) current.completed=completed;
    notify('Gespeichert.');
    try { await refresh(generation); }
    catch(error) { notify('Gespeichert; Liste konnte nicht aktualisiert werden.'); }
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
    result=await Promise.all([observedWorkspaceGet('/api/v1/workspace/projects',generation),observedWorkspaceGet('/api/v1/workspace/sections',generation),observedWorkspaceGet('/api/v1/workspace/labels',generation),observedWorkspaceGet('/api/v1/workspace/tasks',generation)]);
  } catch(error) {
    if(generation!==epoch) return false;
    if(isAccountConflict(error)) { freezeAccount(generation); return false; }
    if(error.status===401) { sessionRecovery(generation); return false; }
    if(sequence!==refreshSequence) return false;
    throw error;
  }
  if(generation!==epoch || sequence!==refreshSequence) return false;
  const [ps,ss,ls,ts]=result;
  projects=ps; sections=ss; labels=ls; tasks=ts;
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
  projects=[]; sections=[]; labels=[]; tasks=[]; taskWrites.clear(); taskMessages.clear(); el('list').replaceChildren();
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
    if(kind==='task') { body.priority=Number(body.priority); body.label_ids=data.getAll('label_ids'); }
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
        if(kind==='task') { form.elements.note.value=''; form.elements.link.value=''; }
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
