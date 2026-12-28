package accounts

const calendarHTML = `<section id="calendar" hidden>
<h2 id="calendar-heading">Kalender</h2>
<label id="calendar-picker">Kalendertag <input id="calendar-date" type="date"></label>
<p id="calendar-zone"></p>
<section id="week" hidden>
<button type="button" id="prev-week">← Vorige Woche</button>
<button type="button" id="this-week">Diese Woche</button>
<button type="button" id="next-week">Nächste Woche →</button>
<p id="week-total" aria-live="polite"></p>
<ul id="week-list"></ul>
</section><ol id="day-blocks"></ol>
<section id="replan" hidden><h3>Neu einzuplanen</h3><p>Für diese früheren Blöcke fehlt eine Bestätigung.</p><div id="unresolved"></div></section>
<button id="new-block" type="button">Arbeitsblock planen</button>
<form id="block-editor" method="post" hidden><fieldset><legend id="block-legend">Arbeitsblock planen</legend>
<label>Aufgabe <select name="task_id" required></select></label>
<label>Beginn <input type="datetime-local" name="start" required step="1"></label>
<label>Ortszeit <select name="instant" required></select></label>
<label>Dauer in Minuten <input type="number" name="duration" min="1" max="2147483647" value="60" required></label>
<button type="submit">Block speichern</button> <button id="close-block" type="button">Schließen</button>
</fieldset></form><p id="block-status" role="status"></p></section>`

const calendarScript = `
const blockEditor=el('block-editor'), blockZone=Intl.DateTimeFormat().resolvedOptions().timeZone;
let blocks=[], editingBlock=null, blockWrite=null;
let weekAnchor=null;
el('view-week').onclick=()=>switchView('week');
el('this-week').onclick=()=>{ weekAnchor=null; renderTasks(); };
for(const [id,delta] of [['prev-week',-7],['next-week',7]]) {
  el(id).onclick=()=>{
    weekAnchor=new Date(weekAnchor??Date.now());
    weekAnchor.setDate(weekAnchor.getDate()+delta);
    renderTasks();
  };
}
function renderWeek() {
  const {start,end,items,minutes}=confirmedWeek(blocks,weekAnchor??Date.now());
  const day=new Intl.DateTimeFormat('de-DE',{dateStyle:'medium'});
  const time=new Intl.DateTimeFormat('de-DE',{weekday:'short',hour:'2-digit',minute:'2-digit'});
  el('calendar-heading').textContent=day.format(start)+' – '+day.format(end.getTime()-1);
  el('week-total').textContent='Geplante Dauer bestätigter Blöcke: '+Math.floor(minutes/60)+' Std. '+minutes%60+' Min.';
  const list=el('week-list'), byId=new Map(tasks.map(t=>[t.id,t]));
  list.replaceChildren();
  for(const b of items) {
    const item=document.createElement('li');
    item.append(time.format(b.start_at*1000)+' · '+(byId.get(b.task_id)?.title??'Aufgabe')+' · '+b.duration_minutes+' min',blockActions(b));
    list.append(item);
  }
  if(!items.length) {
    const empty=document.createElement('li');
    empty.textContent='In dieser Woche sind keine Blöcke bestätigt.';
    list.append(empty);
  }
}
el('view-calendar').onclick=()=>switchView('calendar');
el('calendar-date').onchange=()=>renderTasks();
el('new-block').onclick=()=>openBlockEditor(null);
el('close-block').onclick=closeBlockEditor;

function offsetLabel(minutes) {
  const pad=n=>String(n).padStart(2,'0'), absolute=Math.abs(minutes);
  return (minutes<=0?'+':'-')+pad(Math.floor(absolute/60))+':'+pad(absolute%60);
}
function wallTime(date) {
  const pad=n=>String(n).padStart(2,'0');
  return localDay(date)+'T'+pad(date.getHours())+':'+pad(date.getMinutes())+':'+pad(date.getSeconds());
}
function updateBlockInstants(preferred,form=blockEditor) {
  const value=form.elements.start.value;
  const wall=value.length===16?value+':00':value;
  const nominal=Date.parse(wall+'Z'), choices=[];
  if(Number.isFinite(nominal)) {
    // Sample offsets on both sides of a transition and round-trip each candidate.
    const offsets=new Set([-86400000,0,86400000].map(d=>new Date(nominal+d).getTimezoneOffset()));
    for(const offset of offsets) {
      const candidate=new Date(nominal+offset*60000);
      if(wallTime(candidate)===wall) choices.push({id:wall+offsetLabel(offset),name:'UTC'+offsetLabel(offset)});
    }
  }
  const select=form.elements.instant;
  options(select,choices,choices.length===1?undefined:choices.length?'Uhrzeit wählen':'Keine gültige Ortszeit');
  if(preferred && choices.some(c=>c.id===preferred)) select.value=preferred;
}
blockEditor.elements.start.oninput=()=>updateBlockInstants();
function closeBlockEditor() {
  editingBlock=null; delete blockEditor.dataset.open; blockEditor.reset(); blockEditor.hidden=true;
  blockEditor.elements.instant.replaceChildren();
}
function clearCalendar() {
  weekAnchor=null; el('week-list').replaceChildren(); el('week-total').textContent='';
  blockWrite=null; blocks=[]; closeBlockEditor();
  blockEditor.querySelector('fieldset').disabled=false; blockEditor.elements.task_id.replaceChildren();
  el('unresolved').replaceChildren();
  el('day-blocks').replaceChildren(); el('calendar-date').value=''; el('block-status').textContent='';
  el('calendar').hidden=true;
}
function openBlockEditor(b,resize=false) {
  if(blockWrite) return;
  editingBlock=b;
  const fields=blockEditor.elements;
  options(fields.task_id,tasks.filter(t=>!t.completed).map(t=>({id:t.id,name:t.title})));
  fields.task_id.disabled=!!b; fields.duration.readOnly=!!b && !resize;
  fields.start.disabled=fields.instant.disabled=resize;
  const date=b?new Date(b.start_at*1000):null;
  if(b) fields.task_id.value=b.task_id;
  fields.start.value=date?wallTime(date):(viewMode==='today'?localDay(new Date()):el('calendar-date').value)+'T09:00';
  fields.duration.value=b?b.duration_minutes:60;
  updateBlockInstants(date?wallTime(date)+offsetLabel(date.getTimezoneOffset()):null);
  el('block-legend').textContent=resize?'Dauer ändern':b?'Arbeitsblock verschieben':'Arbeitsblock planen';
  el('block-status').textContent=''; blockEditor.dataset.open='yes'; blockEditor.hidden=false;
  (resize?fields.duration:fields.start).focus();
}
function blockActions(b,closed=false) {
  const actions=document.createElement('span');
  function add(label,callback) {
    const button=document.createElement('button');
    button.type='button'; button.textContent=label; button.disabled=!!blockWrite;
    button.onclick=callback; actions.append(button);
  }
  const confirmed=b.confirmed_at!=null;
  add(confirmed?'Bestätigung zurücknehmen':'Block bestätigen',
    ()=>saveBlock(b,{version:b.version,confirmed:!confirmed}));
  if(!confirmed && !closed) {
    add('Verschieben',()=>openBlockEditor(b));
    add('Dauer ändern',()=>openBlockEditor(b,true));
    add('Absagen',()=>saveBlock(b,{version:b.version,cancel:true}));
  }
  return actions;
}
function renderUnresolved(format) {
  const list=el('unresolved');
  list.replaceChildren();
  if(viewMode==='today') {
    for(const [id,group] of unresolvedBlocks(blocks,tasks,Date.now())) {
      const row=document.createElement('article'), title=document.createElement('strong');
      title.textContent=tasks.find(t=>t.id===id).title;
      row.append(title);
      for(const b of group) {
        const line=document.createElement('div');
        line.append(format.format(b.start_at*1000)+' · '+b.duration_minutes+' min ',blockActions(b));
        row.append(line);
      }
      list.append(row);
    }
  }
  el('replan').hidden=!list.childElementCount;
}
let renderedDay;
function renderCalendar(ordered) {
  renderedDay=localDay(new Date());
  const today=viewMode==='today', calendar=viewMode==='calendar';
  const week=viewMode==='week';
  el('calendar').hidden=!today && !calendar && !week;
  el('week').hidden=!week;
  el('calendar-picker').hidden=!calendar;
  el('day-blocks').hidden=el('new-block').hidden=week;
  el('calendar-zone').textContent='Ortszeit · '+blockZone;
  blockEditor.hidden=week || !blockEditor.dataset.open;
  if(week) {
    el('replan').hidden=true;
    renderWeek();
    return;
  }
  if(!today && !calendar) return;
  const picker=el('calendar-date');
  if(!picker.value) picker.value=localDay(new Date());
  const day=today?localDay(new Date()):picker.value;
  const start=new Date(day+'T00:00'), end=new Date(start);
  end.setHours(24,0,0,0);
  el('calendar-heading').textContent=today?'Heutige Arbeitsblöcke':'Tageskalender';

  const list=el('day-blocks'); list.replaceChildren();
  const taskIndex=new Map(ordered.map(({t},i)=>[t.id,i]));
  const format=new Intl.DateTimeFormat('de-DE',{day:'2-digit',month:'2-digit',hour:'2-digit',minute:'2-digit',timeZoneName:'short'});
  renderUnresolved(format);
  for(const b of blocks) {
    const from=b.start_at*1000, until=from+b.duration_minutes*60000, index=taskIndex.get(b.task_id);
    if(b.cancelled || from>=end || until<=start || index===undefined || (ordered[index].t.completed && (today || from>Date.now()) && b.confirmed_at==null)) continue;
    const {t,depth}=ordered[index];
    const li=document.createElement('li'), details=document.createElement('details'), summary=document.createElement('summary');
    li.dataset.blockId=b.id;
    summary.textContent=(b.confirmed_at!=null?'✓ Bestätigt · ':'')+format.format(from)+' – '+format.format(until)+' · '+t.title;
    details.append(summary);
    const note=document.createElement('p'); note.textContent=t.note; if(t.note) details.append(note);
    const children=document.createElement('ul');
    for(let i=index+1;i<ordered.length && ordered[i].depth>depth;i++) {
      const child=ordered[i].t,item=document.createElement('li');
      item.textContent=child.title+(child.completed?' (erledigt)':''); children.append(item);
    }
    if(children.childElementCount) details.append(children);
    const edit=document.createElement('button');
    edit.type='button'; edit.textContent='Aufgabe bearbeiten'; edit.onclick=()=>openPlanEditor(t);
    details.append(edit);
    li.append(details);
    li.append(blockActions(b,t.completed)); list.append(li);
  }
  if(!list.childElementCount) {
    const item=document.createElement('li'); item.textContent='Keine Arbeitsblöcke an diesem Tag.'; list.append(item);
  }
  el('new-block').disabled=!!blockWrite || !tasks.some(t=>!t.completed);
}
async function saveBlock(b,body) {
  if(blockWrite) return;
  const token={}, generation=epoch;
  blockWrite=token; blockEditor.querySelector('fieldset').disabled=true;
  const status=el('block-status'); status.textContent='Speichern …'; renderTasks();
  try {
    try { await api('/api/v1/workspace/blocks'+(b?'/'+encodeURIComponent(b.id):''),b?'PATCH':'POST',body); }
    catch(error) {
      if(generation!==epoch) return;
      if(isAccountConflict(error)) freezeAccount(generation);
      else if(error.status===401) sessionRecovery(generation);
      else status.textContent=error.status===409?'Block inzwischen geändert. Kalender aktualisieren und Block neu öffnen.':
        error.status && error.status<500?'Änderung abgelehnt ('+error.status+').':'Speicherstatus unklar. Bitte Liste aktualisieren und Block prüfen.';
      return;
    }
    if(generation!==epoch) return;
    if(body.start || editingBlock?.id===b?.id) closeBlockEditor();
    status.textContent='Gespeichert.';
    try { await refresh(generation); }
    catch(error) { if(generation===epoch) status.textContent='Gespeichert. Bitte Liste aktualisieren.'; }
  } finally {
    if(blockWrite===token) {
      blockWrite=null; blockEditor.querySelector('fieldset').disabled=false; renderTasks();
    }
  }
}
blockEditor.onsubmit=event=>{
  event.preventDefault();
  const f=blockEditor.elements, start={value:f.instant.value,zone:blockZone};
  if(editingBlock && f.start.disabled) {
    saveBlock(editingBlock,{version:editingBlock.version,duration_minutes:Number(f.duration.value)});
    return;
  }
  saveBlock(editingBlock,editingBlock?{version:editingBlock.version,start}:
    {task_id:f.task_id.value,start,duration_minutes:Number(f.duration.value)});
};
`
