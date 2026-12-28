const taskDialog=el('task-dialog'), confirmDialog=el('confirm-action');
const fields=planEditor.elements, editorStatus=planEditor.querySelector('.form-status');
const taskPath=id=>'/api/v1/workspace/tasks/'+encodeURIComponent(id);
const editorChildren=()=>tasks.filter(t=>t.parent_id===editSession.base.id);
const editorBlocks=()=>blocks.filter(b=>b.task_id===editSession.base.id);

function editorSections() {
  options(fields.section_id,sections.filter(s=>s.project_id===fields.project_id.value),'Ohne Abschnitt');
}
fields.project_id.onchange=()=>{
  editorSections();
  fields.section_id.value='';
  editorPath();
};
fields.section_id.onchange=editorPath;
function editorPath() {
  el('editor-heading').textContent=fields.project_id.selectedOptions[0].textContent+
    (fields.section_id.value?'  /  '+fields.section_id.selectedOptions[0].textContent:'');
}
function selectedLabels() {
  return Array.from(el('editor-labels').querySelectorAll('input:checked'),input=>input.value).sort();
}
function updateLabels() {
  el('label-count').textContent=selectedLabels().length;
}
el('editor-labels').onchange=updateLabels;
function editorValues() {
  const values=planningValues(planEditor);
  for(const name of ['title','note','link','project_id','section_id']) values[name]=fields[name].value;
  values.priority=Number(fields.priority.value);
  values.parent_id=editSession.base.parent_id;
  values.label_ids=selectedLabels();
  return values;
}
function hasChanges() {
  return JSON.stringify(editorValues())!==editSession.initial || !!el('child-title').value || !el('reserve').hidden;
}
function showZone() {
  const time=fields.deadline_time.value, zone=fields.deadline_zone.value;
  el('due-zone').hidden=!time;
  el('due-zone-name').textContent=time.slice(0,5)+' Uhr · '+zone;
  if(time && (!zone || !fields.deadline_offset.value)) el('due-zone').open=true;
}
fields.deadline_zone.oninput=showZone;
function updateEditorTime() {
  updateDeadlineFields(planEditor);
  const day=fields.deadline_day.value,time=fields.deadline_time.value;
  if(day && time && fields.deadline_zone.value===blockZone) {
    const local=new Date(day+'T'+time);
    const later=new Date(local.getTime()+3600000);
    // Keep an explicit choice for a repeated local time.
    if(wallTime(local).slice(0,16)!==day+'T'+time.slice(0,5) ||
       wallTime(later)===wallTime(local)) fields.deadline_offset.value='';
    else fields.deadline_offset.value=offsetLabel(local.getTimezoneOffset());
  }
  showZone();
}
fields.deadline_day.oninput=fields.deadline_time.oninput=updateEditorTime;
function updateEditorGap() {
  if(!editSession) return;
  const t=editSession.base;
  const ordered=orderedTasks().map(item=>item.t.id===t.id?{...item,t:{...t,...planningValues(planEditor)}}:item);
  const gap=planningGaps(ordered,remainingEffort(ordered),blocks,Date.now()).get(t.id);
  el('editor-gap').textContent=gap?'Bis zur Frist fehlen '+gap+' min im Plan.':'';
}
planEditor.oninput=updateEditorGap;

function openPlanEditor(t) {
  if(editSession || taskWrites.size || moveState || blockWrite) return;
  planEditor.reset();
  editSession={base:structuredClone(t),busy:false,account:workspaceAccount};
  fields.title.value=t.title;
  fields.note.value=t.note;
  fields.link.value=t.link;
  fields.priority.value=t.priority;
  options(fields.project_id,projects,'Eingang');
  fields.project_id.value=t.project_id;
  editorSections();
  fields.section_id.value=t.section_id;
  fields.section_id.disabled=fields.project_id.disabled=!!t.parent_id;
  editorPath();
  loadPlanFields(t);
  fields.deadline_time.step=fields.deadline_time.value.length>5?'1':'60';
  el('due-zone').open=false;
  showZone();
  el('choose-labels').open=false;
  el('editor-labels').replaceChildren();
  for(const l of labels) {
    const label=document.createElement('label'), box=document.createElement('input');
    box.type='checkbox'; box.checked=t.label_ids.includes(l.id); box.value=l.id;
    label.append(box,l.name);
    el('editor-labels').append(label);
  }
  if(!labels.length) el('editor-labels').textContent='Noch keine Labels angelegt.';
  updateLabels();
  editSession.initial=JSON.stringify(editorValues());
  resetReservation();
  renderRelations();
  editorStatus.textContent='';
  taskDialog.showModal();
  el('editor-scroll').scrollTop=0;
  el('cancel-plan').focus({preventScroll:true});
}
function suspendEditor() {
  confirmDialog.close();
  taskDialog.close();
}
function resumeEditor() {
  if(editSession && editSession.account===workspaceAccount && !taskDialog.open) taskDialog.showModal();
}
function closePlanEditor() {
  suspendEditor();
  editSession=null;
  planEditor.reset();
  for(const id of ['editor-fields','discard','cancel-plan','editor-delete']) el(id).disabled=false;
  planEditor.querySelector('[type=submit]').disabled=false;
  el('proceed').onclick=null;
  for(const id of ['confirm-description','due-zone-name','editor-heading','editor-inheritance','editor-labels','editor-children','editor-blocks','editor-gap','editor-progress','label-count']) el(id).replaceChildren();
  fields.project_id.replaceChildren(); fields.section_id.replaceChildren();
  editorStatus.textContent='';
}
function ask(title,description,action,accept) {
  el('confirm-title').textContent=title;
  el('confirm-description').textContent=description;
  el('proceed').textContent=action;
  el('proceed').onclick=()=>{confirmDialog.close();accept();};
  confirmDialog.showModal();
  el('keep').focus();
}
el('keep').onclick=()=>confirmDialog.close();
function cancelEditor() {
  if(!editSession || editSession.busy) return;
  if(!hasChanges()) return closePlanEditor();
  ask('Änderungen verwerfen?','Bereits gespeicherte Abschlüsse, Unteraufgaben und Arbeitsblöcke bleiben erhalten.','Verwerfen',closePlanEditor);
}
taskDialog.oncancel=e=>{e.preventDefault(); cancelEditor();};
el('cancel-plan').onclick=el('discard').onclick=cancelEditor;

// The task draft is local. Actions on children and reservations are independent
// writes. Never replace the draft with a refreshed list while it is open.
function renderRelations() {
  const t=editSession.base, children=editorChildren(), reservations=editorBlocks().filter(b=>!b.cancelled);
  const inherit=el('editor-inheritance');
  inherit.textContent=t.parent_id?'Zuordnung über die Hauptaufgabe.':children.length?'Unteraufgaben wechseln gemeinsam mit dieser Aufgabe.':'';
  const complete=el('editor-complete');
  complete.setAttribute('aria-pressed',String(t.completed));
  complete.title=t.completed?'Wieder öffnen':'Aufgabe erledigen';
  complete.setAttribute('aria-label',complete.title);
  complete.replaceChildren(icon(t.completed?'circle-check':'check'));
  el('editor-progress').textContent=children.filter(c=>c.completed).length+' / '+children.length;
  const list=el('editor-children');
  list.replaceChildren();
  for(const child of children) {
    const item=document.createElement('li'), label=document.createElement('label'), box=document.createElement('input');
    box.type='checkbox'; box.checked=child.completed;
    box.onchange=()=>{
      box.checked=child.completed;
      editorWrite(taskPath(child.id),'PATCH',{completed:!child.completed});
    };
    label.append(box,child.title); item.append(label); list.append(item);
  }
  const slots=el('editor-blocks');
  slots.replaceChildren();
  const format=new Intl.DateTimeFormat('de-DE',{weekday:'short',day:'2-digit',month:'short',hour:'2-digit',minute:'2-digit'});
  for(const b of reservations) {
    const item=document.createElement('li'), duration=document.createElement('small');
    duration.textContent=b.duration_minutes+' min';
    item.append(icon(b.confirmed_at!=null?'circle-check':'clock-3'),format.format(b.start_at*1000),duration);
    slots.append(item);
  }
  el('plan-new').hidden=t.completed || !el('reserve').hidden;
  updateEditorGap();
}
async function editorWrite(path,method,body,after,finish=false) {
  const session=editSession,generation=epoch;
  if(!session || session.busy || session.account!==workspaceAccount) return;
  const controls=[el('editor-fields'),...planEditor.querySelectorAll('header button,footer button')];
  session.busy=true;
  for(const control of controls) control.disabled=true;
  editorStatus.textContent='Speichern …';
  try {
    try { await api(path,method,body); }
    catch(error) {
      if(generation!==epoch || session!==editSession) return;
      if(isAccountConflict(error)) {freezeAccount(generation);return;}
      if(error.status===401) {sessionRecovery(generation);return;}
      editorStatus.textContent=error.status===409?'Daten geändert. Bitte den Entwurf prüfen und die Liste neu laden.':
        error.status===404?'Eintrag nicht mehr verfügbar. Bitte Liste aktualisieren.':
        error.status===400?'Eingaben prüfen, insbesondere Link, Datum und Zeitzone.':
        'Speicherstatus unklar. Vor dem Wiederholen die Liste prüfen.';
      return;
    }
    if(generation!==epoch || session!==editSession) return;
    if(after) after();
    let applied=false;
    try { applied=await refresh(generation); } catch { /* write was acknowledged */ }
    if(generation!==epoch || session!==editSession) return;
    const result=applied?(method==='DELETE'?'Aufgabe gelöscht.':'Gespeichert.'):'Gespeichert. Bitte Liste aktualisieren.';
    if(finish) {
      closePlanEditor();
      message.textContent=result;
    } else {
      renderRelations();
      editorStatus.textContent=result;
    }
  } finally {
    if(session===editSession) {
      session.busy=false;
      for(const control of controls) control.disabled=false;
    }
  }
}
el('editor-complete').onclick=()=>{
  const t=editSession.base;
  if(!el('reserve').hidden) {
    editorStatus.textContent='Bitte zuerst den Arbeitsblock einplanen oder abbrechen.';
    return;
  }
  const change=()=>editorWrite(taskPath(t.id),'PATCH',{completed:!t.completed},()=>{
    t.completed=!t.completed;
    resetReservation();
  });
  if(!t.completed && editorBlocks().some(b=>!b.cancelled && b.confirmed_at==null && b.start_at*1000>=Date.now()))
    ask('Aufgabe abschließen?','Künftige offene Arbeitsblöcke werden freigegeben.','Abschließen',change);
  else change();
};
el('add-child').onclick=()=>{
  const input=el('child-title'),title=input.value.trim();
  if(!title) {input.focus();return;}
  editorWrite('/api/v1/workspace/tasks','POST',{title,parent_id:editSession.base.id},()=>{input.value='';});
};
el('child-title').onkeydown=e=>{
  if(e.key==='Enter' && !e.isComposing){e.preventDefault();el('add-child').click();}
};
fields.start.oninput=()=>updateBlockInstants(null,planEditor);
el('plan-new').onclick=()=>{
  const day=fields.wished_day.value || localDay(new Date());
  fields.start.value=day+'T09:00';
  fields.duration.value=60;
  el('reserve').hidden=false;
  el('plan-new').hidden=true;
  updateBlockInstants(null,planEditor);
  fields.start.focus();
};
function resetReservation() {
  el('reserve').hidden=true;
  fields.start.value=fields.duration.value='';
  fields.instant.replaceChildren();
  el('plan-new').hidden=editSession.base.completed;
}
el('reserve-close').onclick=resetReservation;
el('reserve-save').onclick=()=>{
  if(!fields.instant.value || !fields.duration.value || !fields.duration.checkValidity()) {
    editorStatus.textContent='Bitte gültigen Beginn, Ortszeit und Dauer wählen.';
    return;
  }
  editorWrite('/api/v1/workspace/blocks','POST',{task_id:editSession.base.id,
    start:{value:fields.instant.value,zone:blockZone},duration_minutes:Number(fields.duration.value)},
    resetReservation);
};
el('editor-delete').onclick=()=>{
  const t=editSession.base, related=editorBlocks();
  if(editorChildren().length || related.some(b=>b.confirmed_at!=null)) {
    editorStatus.textContent='Aufgaben mit Unteraufgaben oder bestätigten Blöcken sind vor dem Löschen geschützt.';
    return;
  }
  const versions=Object.fromEntries(related.map(b=>[b.id,b.version]));
  ask('Aufgabe endgültig löschen?', '„'+t.title+'“ und alle zugehörigen Arbeitsblöcke ('+related.length+') werden gelöscht.','Löschen',
    ()=>editorWrite(taskPath(t.id),'DELETE',{base:t,blocks:versions},null,true));
};
planEditor.onsubmit=e=>{
  e.preventDefault();
  if(!editSession || editSession.busy) return;
  if(el('child-title').value.trim() || !el('reserve').hidden) {
    editorStatus.textContent='Bitte zuerst die Unteraufgabe hinzufügen oder den Arbeitsblock fertig planen.';
    return;
  }
  if(!hasChanges()) return closePlanEditor();
  const t=editSession.base;
  editorWrite(taskPath(t.id),'PUT',{base:t,values:editorValues()},null,true);
};
